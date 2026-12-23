export function ComingSoonPage({ title }: { title: string }) {
  return (
    <main className="flex-1 rounded-2xl bg-panel p-12">
      <h1 className="text-[26px] font-semibold">{title}</h1>
      <p className="mt-2 text-ink-muted">Esta tela já está desenhada e ainda será construída.</p>
    </main>
  );
}
