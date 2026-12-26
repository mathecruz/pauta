import { useState } from "preact/hooks";
import type { Board, Changed } from "./api";
import { projectColor } from "./model";

interface Props {
  board: Board;
  focus: string | null;
  onFocus: (key: string | null) => void;
  onAdd: (name: string) => Promise<Changed | null>;
}

export function ProjectBar({ board, focus, onFocus, onAdd }: Props) {
  const [name, setName] = useState<string | null>(null);

  async function submit(e: Event) {
    e.preventDefault();
    if (name?.trim() && (await onAdd(name))) setName(null);
  }

  return (
    <div class="project-bar">
    <div class="projects" role="group" aria-label="Focar em um projeto">
      <button type="button" class="project all" aria-pressed={focus === null} onClick={() => onFocus(null)}>
        Todos
      </button>
      {board.projects.map((p) => (
        <button
          key={p.key}
          type="button"
          class="project"
          style={{ "--project": projectColor(board, p.key) }}
          aria-pressed={focus === p.key}
          onClick={() => onFocus(focus === p.key ? null : p.key)}
        >
          {p.name}
        </button>
      ))}
      </div>
      {name === null ? (
        <button type="button" class="quiet icon" aria-label="Novo projeto" title="Novo projeto" onClick={() => setName("")}>
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>
        </button>
      ) : (
        <form class="new-project" onSubmit={submit}>
          <input
            autoFocus
            ref={(el) => { if (el && name === "") el.focus(); }}
            aria-label="Nome do projeto"
            placeholder="Nome do projeto"
            maxLength={30}
            value={name}
            onInput={(e) => setName(e.currentTarget.value)}
            onKeyDown={(e) => { if (e.key === "Escape") setName(null); }}
          />
          <button type="submit">Criar</button>
        </form>
      )}
    </div>
  );
}
