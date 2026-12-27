const FREED = ["Reading and changing project files", "Terminal commands in the project, on a Mac", "Connected apps, including sending and changing things", "Web pages and searches"];

const STILL_ASKS = [
  "Common delete commands, such as rm, and administrator commands",
  "Pushing to GitHub",
  "Changes outside the project",
  "Files with passwords or keys, when the agent names them",
  "Clicking and typing in the browser",
  "New schedules",
];

/** O que muda com a permissão total. A confirmação e o formulário mostram o mesmo. */
export function FullAccessLists() {
  return (
    <div className="grid gap-6 text-detail sm:grid-cols-2">
      <List title="No longer asks" items={FREED} />
      <List title="Still asks you" items={STILL_ASKS} />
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
  return <p className="text-detail text-attention">A page or a file can try to trick the agent, and you only find out afterwards. A script can still delete or overwrite project files, or read passwords and files outside the project, without asking. Turn it on only for work you can undo.</p>;
}
