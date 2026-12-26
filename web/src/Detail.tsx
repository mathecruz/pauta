import { useEffect, useRef, useState } from "preact/hooks";
import type { Board, Changed, Idea, Patch, Stage } from "./api";
import { formatDay, projectColor, STAGES } from "./model";

interface Props {
  idea: Idea;
  board: Board;
  onPatch: (patch: Patch) => Promise<Changed | null>;
  onMove: (stage: Stage) => void;
  onClose: () => void;
}

export function Detail({ idea, board, onPatch, onMove, onClose }: Props) {
  const panel = useRef<HTMLElement>(null);
  const title = useDraft(idea.title, (v) => onPatch({ title: v }), true);
  const notes = useDraft(idea.notes, (v) => onPatch({ notes: v }), false);

  useEffect(() => panel.current?.focus(), []);

  async function close() {
    const ok = await Promise.all([title.save(), notes.save()]);
    if (ok.every(Boolean)) onClose();
  }

  return (
    <aside
      ref={panel}
      class="detail"
      tabIndex={-1}
      aria-label={`Ideia ${idea.id}`}
      onKeyDown={(e) => { if (e.key === "Escape") void close(); }}
    >
      <div class="detail-inner">
        <div class="detail-head">
          <span class="idea-id">#{idea.id}</span>
          <button type="button" class="quiet" onClick={() => void close()}>Fechar</button>
        </div>

        <div class="field">
          <label for="idea-title">Ideia</label>
          <textarea
            id="idea-title"
            class="title-field"
            rows={2}
            maxLength={200}
            value={title.value}
            onInput={(e) => title.set(e.currentTarget.value)}
            onBlur={() => void title.save()}
            onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); void title.save(); } }}
          />
        </div>

        <fieldset disabled={idea.discarded}>
          <legend>Etapa</legend>
          <div class="segments">
            {STAGES.map((s) => (
              <label key={s.key}>
                <input type="radio" name="stage" value={s.key} checked={idea.stage === s.key} onChange={() => onMove(s.key)} />
                <span>{s.name}</span>
              </label>
            ))}
          </div>
        </fieldset>

        <div class="field">
          <label for="idea-project">Projeto</label>
          <select id="idea-project" value={idea.project} style={{ color: projectColor(board, idea.project) }} onChange={(e) => void onPatch({ project: e.currentTarget.value })}>
            {board.projects.map((p) => <option key={p.key} value={p.key}>{p.name}</option>)}
          </select>
        </div>

        <div class="field">
          <label for="idea-notes">Notas</label>
          <textarea id="idea-notes" rows={10} value={notes.value} onInput={(e) => notes.set(e.currentTarget.value)} onBlur={() => void notes.save()} />
        </div>

        <p class="dates">
          Anotada em {formatDay(idea.createdAt)}. Última mudança em {formatDay(idea.updatedAt)}.
        </p>

        <div class="danger-zone">
          {idea.discarded ? (
            <button type="button" onClick={() => void onPatch({ discarded: false })}>Recuperar ideia</button>
          ) : (
            <button type="button" class="danger" onClick={async () => { if (await onPatch({ discarded: true })) onClose(); }}>
              Descartar ideia
            </button>
          )}
        </div>
      </div>
    </aside>
  );
}

// Keeps what the person is typing when the same idea changes elsewhere, and
// follows the saved value while the field is untouched.
function useDraft(saved: string, onSave: (value: string) => Promise<Changed | null>, required: boolean) {
  const [draft, setDraft] = useState<string | null>(null);
  const saving = useRef<Promise<boolean> | null>(null);

  async function store(): Promise<boolean> {
    if (draft === null) return true;
    if (draft.trim() === saved || (required && !draft.trim())) {
      setDraft(null);
      return true;
    }
    if (!(await onSave(draft))) return false;
    setDraft((cur) => (cur === draft ? null : cur));
    return true;
  }

  return {
    value: draft ?? saved,
    set: setDraft,
    save: () => (saving.current ??= store().finally(() => { saving.current = null; })),
  };
}
