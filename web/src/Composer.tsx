import { useEffect, useRef, useState } from "preact/hooks";
import type { Board, Changed, NewIdea } from "./api";
import { projectColor } from "./model";

const LAST_PROJECT = "pauta.project";

interface Props {
  board: Board;
  project?: string;
  onAdd: (idea: NewIdea) => Promise<Changed | null>;
  onClose: () => void;
}

export function Composer({ board, project, onAdd, onClose }: Props) {
  const [title, setTitle] = useState("");
  const [notes, setNotes] = useState("");
  const [chosen, setChosen] = useState(project ?? localStorage.getItem(LAST_PROJECT) ?? "");
  const [saved, setSaved] = useState("");
  const [saving, setSaving] = useState(false);
  const titleField = useRef<HTMLInputElement>(null);
  const { projects } = board;
  const target = projects.find((p) => p.key === chosen) ?? projects[0];

  useEffect(() => { if (project) setChosen(project); }, [project]);

  async function submit(e: Event) {
    e.preventDefault();
    if (!title.trim() || !target || saving) return;
    setSaving(true);
    const res = await onAdd({ title, notes, project: target.key });
    setSaving(false);
    titleField.current?.focus();
    if (!res) return;
    localStorage.setItem(LAST_PROJECT, target.key);
    setSaved(`#${res.idea!.id} anotada em ${target.name}. Pode escrever a próxima.`);
    setTitle("");
    setNotes("");
  }

  return (
    <form class="composer" aria-label="Nova ideia" onSubmit={submit} onKeyDown={(e) => { if (e.key === "Escape") onClose(); }}>
      <div class="field grow">
        <label for="new-title">Ideia</label>
        <input id="new-title" ref={titleField} value={title} maxLength={200} autocomplete="off" onInput={(e) => setTitle(e.currentTarget.value)} />
      </div>
      <div class="field">
        <label for="new-idea-project">Projeto</label>
        <select id="new-idea-project" value={target?.key} style={{ color: target && projectColor(board, target.key) }} onChange={(e) => setChosen(e.currentTarget.value)}>
          {projects.map((p) => <option key={p.key} value={p.key}>{p.name}</option>)}
        </select>
      </div>
      <div class="field grow">
        <label for="new-notes">Notas (opcional)</label>
        <textarea id="new-notes" rows={1} value={notes} onInput={(e) => setNotes(e.currentTarget.value)} />
      </div>
      <div class="actions">
        <button type="submit" class="primary" disabled={!title.trim() || !target || saving}>Anotar</button>
        <button type="button" class="quiet" onClick={onClose}>Fechar</button>
      </div>
      <p class="saved" role="status">{saved}</p>
    </form>
  );
}
