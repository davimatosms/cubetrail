import { useQuery } from "@tanstack/react-query";
import { useEffect, useMemo } from "react";
import { isImage } from "../domain/attachment";
import { buildAttachmentUrl } from "./attachments";
import { ApiError } from "./client";
import { isRelayed, requestFromComputer } from "./relay";

/** Um arquivo por vez, para não encher a fila do servidor de passagem. */
let loading: Promise<unknown> = Promise.resolve();

function loadFile(id: string): Promise<Blob> {
  const file = loading.then(async () => {
    const answer = await requestFromComputer("GET", buildAttachmentUrl(id));
    if (!answer.ok) throw new ApiError("Open this file on the computer.", "computer_only");
    // Um HTML aberto daqui rodaria com acesso à chave deste celular, então só estes tipos passam.
    const type = answer.type.split(";")[0] ?? "";
    return new Blob([answer.body], { type: isImage(type) || type === "application/pdf" ? type : "application/octet-stream" });
  });
  loading = file.catch(() => undefined);
  return file;
}

/** No computador é o endereço do arquivo. No celular, o arquivo chega cifrado e vira um endereço só desta página. */
export function useAttachmentUrl(id: string): string | undefined {
  const isRemote = isRelayed();
  const { data: file } = useQuery({ queryKey: ["attachment-file", id], queryFn: () => loadFile(id), enabled: isRemote, staleTime: Infinity });
  const url = useMemo(() => (file ? URL.createObjectURL(file) : undefined), [file]);
  useEffect(() => () => void (url && URL.revokeObjectURL(url)), [url]);
  return isRemote ? url : buildAttachmentUrl(id);
}
