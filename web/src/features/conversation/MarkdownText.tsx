import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";

const COMPONENTS: Components = {
  a: ({ children, href }) => (
    <a href={href} target="_blank" rel="noreferrer" className="underline underline-offset-2">
      {children}
    </a>
  ),
  // O texto vem de um modelo: uma imagem poderia avisar outro site de que a conversa foi aberta.
  img: ({ alt }) => <span className="text-ink-muted">[imagem: {alt}]</span>,
};

/** HTML dentro do texto aparece como texto, porque react-markdown não o interpreta. */
export function MarkdownText({ text }: { text: string }) {
  return (
    <div className="markdown">
      <Markdown remarkPlugins={[remarkGfm]} components={COMPONENTS}>
        {text}
      </Markdown>
    </div>
  );
}
