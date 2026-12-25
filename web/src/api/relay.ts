import { ApiError } from "./client";

const STORAGE_KEY = "cubetrail.phone";
const CHANNEL_INFO = "cubetrail phone v1";
const PUBLIC_KEY_SIZE = 65;
const SECRET_SIZE = 32;
const REFUSED = 4401;
const REQUEST_TIMEOUT_MS = 30_000;

/** A página que o servidor de passagem entrega vem marcada, e conversa com o computador por ele. */
export function isRelayed(): boolean {
  return document.documentElement.hasAttribute("data-relay");
}

/** O que o QR code leva: onde está o computador, quem é este celular e a chave que só os dois conhecem. */
export interface PhoneIdentity {
  room: string;
  id: string;
  secret: string;
}

export function readPairingLink(hash: string): PhoneIdentity | null {
  const [room, id, secret, ...rest] = hash.replace(/^#/, "").split(".");
  if (!room || !id || !secret || rest.length > 0) return null;
  try {
    return decodeBase64Url(secret).length === SECRET_SIZE ? { room, id, secret } : null;
  } catch {
    return null;
  }
}

function loadIdentity(): PhoneIdentity | null {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) ?? "null") as PhoneIdentity | null;
  } catch {
    return null;
  }
}

interface ComputerMessage {
  id?: number;
  status?: number;
  type?: string;
  body?: string;
  event?: unknown;
}

export interface RelayAnswer {
  ok: boolean;
  type: string;
  body: Bytes;
}

type Bytes = Uint8Array<ArrayBuffer>;

/** Cifra o que vai e abre o que vem. Cada lado conta os quadros, então nenhum pode faltar ou se repetir. */
export class PhoneChannel {
  private sent = 0;
  private received = 0;
  private partial: Bytes[] = [];

  private constructor(
    private readonly sealKey: CryptoKey,
    private readonly openKey: CryptoKey,
  ) {}

  static async start(identity: PhoneIdentity): Promise<{ hello: Bytes; finish: (reply: Bytes) => Promise<PhoneChannel> }> {
    const pair = await crypto.subtle.generateKey({ name: "ECDH", namedCurve: "P-256" }, false, ["deriveBits"]);
    const hello = join([encodeText(identity.id), new Uint8Array(await crypto.subtle.exportKey("raw", pair.publicKey))]);
    async function finish(reply: Bytes): Promise<PhoneChannel> {
      if (reply.length !== PUBLIC_KEY_SIZE) throw new Error("resposta inválida do computador");
      const other = await crypto.subtle.importKey("raw", reply, { name: "ECDH", namedCurve: "P-256" }, false, []);
      const shared = await crypto.subtle.deriveBits({ name: "ECDH", public: other }, pair.privateKey, 256);
      const material = await crypto.subtle.importKey("raw", shared, "HKDF", false, ["deriveBits"]);
      const info = join([encodeText(CHANNEL_INFO), hello, reply]);
      const keys = await crypto.subtle.deriveBits({ name: "HKDF", hash: "SHA-256", salt: decodeBase64Url(identity.secret), info }, material, 512);
      return new PhoneChannel(
        await crypto.subtle.importKey("raw", keys.slice(0, 32), "AES-GCM", false, ["encrypt"]),
        await crypto.subtle.importKey("raw", keys.slice(32), "AES-GCM", false, ["decrypt"]),
      );
    }
    return { hello, finish };
  }

  /** O que o celular envia sempre cabe em um quadro. */
  async seal(message: string): Promise<Bytes> {
    const iv = buildNonce(this.sent++);
    return new Uint8Array(await crypto.subtle.encrypt({ name: "AES-GCM", iv }, this.sealKey, join([new Uint8Array(1), encodeText(message)])));
  }

  /** Devolve null enquanto faltam quadros da mensagem. */
  async open(frame: Bytes): Promise<string | null> {
    const plain = new Uint8Array(await crypto.subtle.decrypt({ name: "AES-GCM", iv: buildNonce(this.received++) }, this.openKey, frame));
    this.partial.push(plain.subarray(1));
    if (plain[0] === 1) return null;
    const message = new TextDecoder().decode(join(this.partial));
    this.partial = [];
    return message;
  }
}

/** O caminho até o computador. Tem a mesma forma de um WebSocket, para o LiveProvider usar qualquer um dos dois. */
export class RelaySocket {
  onopen: (() => void) | null = null;
  onclose: (() => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  readyState: number = WebSocket.CONNECTING;

  private readonly socket: WebSocket | null = null;
  private channel: PhoneChannel | null = null;
  private lastRequest = 0;
  private readonly waiting = new Map<number, { resolve: (answer: RelayAnswer) => void; reject: (error: ApiError) => void }>();
  /** Um de cada vez, porque a ordem dos quadros importa e cifrar é assíncrono. */
  private sending: Promise<void> = Promise.resolve();
  private receiving: Promise<void> = Promise.resolve();
  private finish: ((reply: Bytes) => Promise<PhoneChannel>) | null = null;
  private failure = new ApiError("Your computer is offline.", "computer_offline");
  readonly opened: Promise<void>;
  private resolveOpened!: () => void;
  private rejectOpened!: (error: ApiError) => void;

  constructor(identity: PhoneIdentity | null) {
    this.opened = new Promise((resolve, reject) => {
      this.resolveOpened = resolve;
      this.rejectOpened = reject;
    });
    this.opened.catch(() => undefined); // Quem faz um pedido recebe o erro. Aqui só evita o aviso do navegador.
    if (!identity) {
      this.failure = new ApiError("Scan the QR code in the Settings of CubeTrail, on the computer.", "unpaired");
      queueMicrotask(() => this.end());
      return;
    }
    const socket = new WebSocket(`${window.location.origin.replace(/^http/, "ws")}/relay/phone/${encodeURIComponent(identity.room)}`);
    socket.binaryType = "arraybuffer";
    this.socket = socket;
    socket.onopen = () => {
      void PhoneChannel.start(identity).then(
        ({ hello, finish }) => {
          this.finish = finish;
          socket.send(hello);
        },
        () => this.close(),
      );
    };
    socket.onmessage = ({ data }) => {
      const frame = new Uint8Array(data as ArrayBuffer);
      this.receiving = this.receiving.then(() => this.receive(frame)).catch(() => this.close());
    };
    socket.onclose = ({ code }) => {
      if (code === REFUSED) this.failure = new ApiError("This phone is no longer paired. Scan a new QR code on the computer.", "unpaired");
      this.end();
    };
  }

  send(command: string): void {
    this.write(`{"command":${command}}`);
  }

  async request(method: string, path: string, body?: string): Promise<RelayAnswer> {
    await this.opened;
    if (this.readyState !== WebSocket.OPEN) throw this.failure;
    const id = ++this.lastRequest;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.waiting.delete(id);
        reject(new ApiError("Your computer took too long to answer.", "computer_offline"));
      }, REQUEST_TIMEOUT_MS);
      this.waiting.set(id, {
        resolve: (answer) => {
          clearTimeout(timer);
          resolve(answer);
        },
        reject: (error) => {
          clearTimeout(timer);
          reject(error);
        },
      });
      this.write(JSON.stringify({ id, method, path, body }));
    });
  }

  close(): void {
    this.socket?.close();
    this.end();
  }

  private write(message: string): void {
    this.sending = this.sending
      .then(async () => {
        const frame = await this.channel?.seal(message);
        if (frame) this.socket?.send(frame);
      })
      .catch(() => this.close());
  }

  private async receive(frame: Bytes): Promise<void> {
    if (!this.channel) {
      if (!this.finish) throw new Error("quadro antes da hora");
      this.channel = await this.finish(frame);
      if (this.readyState !== WebSocket.CONNECTING) return;
      this.readyState = WebSocket.OPEN;
      this.resolveOpened();
      this.onopen?.();
      return;
    }
    const content = await this.channel.open(frame);
    if (content === null) return;
    const message = JSON.parse(content) as ComputerMessage;
    if (message.event) {
      this.onmessage?.({ data: JSON.stringify(message.event) });
      return;
    }
    const id = message.id ?? 0;
    const status = message.status ?? 0;
    this.waiting.get(id)?.resolve({ ok: status >= 200 && status < 300, type: message.type ?? "", body: decodeBase64(message.body ?? "") });
    this.waiting.delete(id);
  }

  private end(): void {
    if (this.readyState === WebSocket.CLOSED) return;
    this.readyState = WebSocket.CLOSED;
    this.rejectOpened(this.failure);
    for (const { reject } of this.waiting.values()) reject(this.failure);
    this.waiting.clear();
    this.onclose?.();
  }
}

let current: RelaySocket | null = null;

/** Abre a conexão com o computador já pareado, ou devolve a que está aberta. O LiveProvider chama de novo quando ela cai. */
export function openRelaySocket(): RelaySocket {
  if (!current || current.readyState === WebSocket.CLOSED) current = new RelaySocket(loadIdentity());
  return current;
}

export function requestFromComputer(method: string, path: string, body?: string): Promise<RelayAnswer> {
  // O primeiro pedido pode chegar antes do LiveProvider. Depois disso, só ele reconecta.
  return (current ?? openRelaySocket()).request(method, path, body);
}

/** Usa a chave do QR code em uma conexão própria, e só a guarda depois que o computador aceita. */
export async function pairByLink(identity: PhoneIdentity, name: string): Promise<void> {
  const socket = new RelaySocket(identity);
  try {
    const answer = await socket.request("POST", "/api/pair", JSON.stringify({ name }));
    if (!answer.ok) {
      const { error } = JSON.parse(new TextDecoder().decode(answer.body)) as { error: { message: string; code: string } };
      throw new ApiError(error.message, error.code);
    }
    localStorage.setItem(STORAGE_KEY, JSON.stringify(identity));
  } finally {
    socket.close();
  }
}

function buildNonce(count: number): Bytes {
  const nonce = new Uint8Array(12);
  new DataView(nonce.buffer).setBigUint64(4, BigInt(count));
  return nonce;
}

function encodeText(text: string): Bytes {
  return new TextEncoder().encode(text) as Bytes;
}

function join(parts: Bytes[]): Bytes {
  const whole = new Uint8Array(parts.reduce((size, part) => size + part.length, 0));
  let offset = 0;
  for (const part of parts) {
    whole.set(part, offset);
    offset += part.length;
  }
  return whole;
}

function decodeBase64(text: string): Bytes {
  return Uint8Array.from(atob(text), (character) => character.charCodeAt(0));
}

function decodeBase64Url(text: string): Bytes {
  return decodeBase64(text.replaceAll("-", "+").replaceAll("_", "/"));
}
