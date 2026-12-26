/** O cabeçalho da conversa já anuncia o estado para leitores de tela, então os pontos são só visuais. */
export function ThinkingBubble() {
  return (
    <div aria-hidden="true" data-testid="thinking" className="flex h-[42px] items-center gap-2 self-start rounded-[20px] bg-bubble px-[17px]">
      {[0, 150, 300].map((delay) => (
        <span key={delay} className="thinking-dot size-2 rounded-full bg-ink" style={{ animationDelay: `${delay}ms` }} />
      ))}
    </div>
  );
}
