export interface Phone {
  id: string;
  name: string;
  created_at: string;
}

export interface PhoneAccess {
  /** Endereço na rede privada. Vazio quando o acesso está desligado. */
  host: string;
  phones: Phone[];
}

export interface PairingCode {
  code: string;
  url: string;
  expires_at: string;
}

/** O servidor recusa no celular o que só o computador faz. Aqui é só para não mostrar botões sem uso. */
export function isPhone(hostname = window.location.hostname): boolean {
  return hostname !== "127.0.0.1" && hostname !== "localhost";
}
