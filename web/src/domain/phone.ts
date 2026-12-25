export interface Phone {
  id: string;
  name: string;
  created_at: string;
  connected: boolean;
}

export interface PhoneAccess {
  /** Endereço na rede privada. Vazio quando o acesso está desligado. */
  host: string;
  /** Servidor de passagem dos celulares pareados por QR code. Endereço vazio é desligado. */
  relay: { address: string; connected: boolean };
  phones: Phone[];
}

export interface PairingQR {
  /** Uma linha de "0" e "1" para cada linha do código. */
  rows: string[];
  expires_at: string;
}

export interface PairingCode {
  code: string;
  url: string;
  expires_at: string;
}

/** O servidor recusa no celular o que só o computador faz. Aqui é só para não mostrar botões sem uso. */
export function isPhone(hostname = window.location.hostname): boolean {
  return document.documentElement.hasAttribute("data-relay") || (hostname !== "127.0.0.1" && hostname !== "localhost");
}
