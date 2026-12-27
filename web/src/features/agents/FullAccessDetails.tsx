const FREED = [
  "Any file on this computer, including deleting and files with passwords",
  "Any terminal command, and pushing to GitHub",
  "Clicking and typing in the browser",
  "Connected apps, web pages and schedules",
  "Questions: the agent decides by itself",
  "The limits of steps and tokens",
];

const STILL_STOPS = ["The Stop button", "Your rules that never allow something, and your hooks", "Plan mode", "Repeating the same action over and over", "The limit of your AI plan"];

/** O que muda com a permissão total. A confirmação e o formulário mostram o mesmo. */
export function FullAccessLists() {
  return (
    <div className="grid gap-6 text-detail sm:grid-cols-2">
      <List title="No longer stops for" items={FREED} />
      <List title="Still stops it" items={STILL_STOPS} />
    </div>
  );
}

function List({ title, items }: { title: string; items: string[] }) {
  return (
    <div>
      <h3 className="font-medium text-ink">{title}</h3>
      <ul className="mt-1.5 flex flex-col gap-1.5 text-ink-muted">
        {items.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </div>
  );
}

export function FullAccessWarning() {
  return <p className="text-detail text-attention">A page or a file can trick the agent into deleting your files, sending your passwords or buying something, and you only find out afterwards. It can also use up your AI plan. Turn it on only for an agent you would leave alone with your computer.</p>;
}
