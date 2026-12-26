import { useEffect } from "react";
import { useNavigate } from "react-router";

/** A ilha é outra janela. O app do Mac traz para esta a conversa escolhida lá, sem recarregar a página. */
export function useOpenFromMac() {
  const navigate = useNavigate();
  useEffect(() => {
    const open = (event: Event) => void navigate((event as CustomEvent<string>).detail);
    window.addEventListener("cubetrail:open", open);
    return () => window.removeEventListener("cubetrail:open", open);
  }, [navigate]);
}
