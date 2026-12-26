import { flushSync } from "preact/compat";
import { useEffect, useRef, useState } from "preact/hooks";
import { api, type Board, type Changed, type Idea, type Move, type Stage } from "./api";
import { column, dropMove, keyboardMove, projectColor, STAGES } from "./model";
import { Composer } from "./Composer";
import { Detail } from "./Detail";
import { ProjectBar } from "./ProjectBar";

function ideaInHash(): number | null {
  const id = Number(location.hash.slice(1));
  return id > 0 ? id : null;
}

export function App() {
  const [board, setBoard] = useState<Board | null>(null);
  const [offline, setOffline] = useState(false);
  const [error, setError] = useState("");
  const [focus, setFocus] = useState<string | null>(null);
  const [openId, setOpenId] = useState(ideaInHash);
  const [composing, setComposing] = useState(false);
  const [showDiscarded, setShowDiscarded] = useState(false);
  const [stageShown, setStageShown] = useState<Stage | null>(null);
  const [arrived, setArrived] = useState<Set<number>>(new Set());
  const known = useRef<Set<number> | null>(null);
  const [dragged, setDragged] = useState<Idea | null>(null);
  const [drop, setDrop] = useState<{ stage: Stage; before: number | null } | null>(null);
  const newButton = useRef<HTMLButtonElement>(null);
  const openStage = board?.ideas.find((it) => it.id === openId)?.stage;

  const accept = (next: Board) => setBoard((cur) => (cur && cur.rev > next.rev ? cur : next));

  async function run(action: Promise<Changed>): Promise<Changed | null> {
    try {
      const res = await action;
      accept(res.board);
      setError("");
      return res;
    } catch (e) {
      setError((e as Error).message);
      return null;
    }
  }

  useEffect(() => {
    const events = new EventSource("/api/events");
    const load = (apply: (b: Board) => void) =>
      api.board().then((b) => { apply(b); setOffline(false); }, () => setOffline(true));
    // A reconnect may reach a server with other data, so its board always wins.
    events.onopen = () => void load(setBoard);
    events.onerror = () => setOffline(true);
    events.addEventListener("board", () => void load(accept));
    return () => events.close();
  }, []);

  useEffect(() => {
    const onHash = () => setOpenId(ideaInHash());
    const onKey = (e: KeyboardEvent) => {
      const typing = (e.target as Element).closest?.("input, textarea, select");
      if (typing || e.metaKey || e.ctrlKey || e.altKey || e.key.toLowerCase() !== "n") return;
      e.preventDefault();
      openComposer();
    };
    addEventListener("hashchange", onHash);
    addEventListener("keydown", onKey);
    return () => {
      removeEventListener("hashchange", onHash);
      removeEventListener("keydown", onKey);
    };
  }, []);

  useEffect(() => {
    if (!board) return;
    const before = known.current;
    known.current = new Set(board.ideas.map((it) => it.id));
    if (before) setArrived(new Set(board.ideas.filter((it) => !before.has(it.id)).map((it) => it.id)));
    setStageShown((cur) => cur ?? (column(board, "fazendo").length ? "fazendo" : "ideias"));
  }, [board]);

  useEffect(() => { if (openStage) setStageShown(openStage); }, [openStage]);

  function openComposer() {
    flushSync(() => setComposing(true));
    document.getElementById("nova-titulo")?.focus();
  }

  function closeDetail() {
    const row = document.getElementById(`ideia-${openId}`);
    history.replaceState(null, "", location.pathname);
    setOpenId(null);
    row?.focus();
  }

  function closeComposer() {
    setComposing(false);
    newButton.current?.focus();
  }

  async function move(idea: Idea, to: Move | null) {
    if (!to) return;
    const res = await run(api.move(idea.id, to));
    if (res) setStageShown(to.stage);
    requestAnimationFrame(() => document.getElementById(`ideia-${idea.id}`)?.focus());
  }

  function onRowKey(e: KeyboardEvent, idea: Idea) {
    if (!board || !e.altKey || !e.key.startsWith("Arrow")) return;
    e.preventDefault();
    void move(idea, keyboardMove(board, idea, e.key));
  }

  function onDragOver(e: DragEvent, stage: Stage) {
    if (!dragged) return;
    e.preventDefault();
    const rows = (e.currentTarget as Element).querySelectorAll<HTMLElement>("[data-active-idea]");
    const below = [...rows].find((row) => {
      const box = row.getBoundingClientRect();
      return e.clientY < box.top + box.height / 2;
    });
    const before = below ? Number(below.dataset.activeIdea) : null;
    if (drop?.stage !== stage || drop.before !== before) setDrop({ stage, before });
  }

  function onDrop(e: DragEvent, stage: Stage) {
    e.preventDefault();
    if (board && dragged && drop) void move(dragged, dropMove(column(board, stage), dragged, stage, drop.before));
    setDragged(null);
    setDrop(null);
  }

  if (!board) {
    return (
      <main class="loading" aria-busy={!offline}>
        {offline ? (
          <p role="alert">O Pauta não respondeu. Rode <code>make run</code> na pasta do projeto; esta página volta sozinha.</p>
        ) : (
          <p class="visually-hidden">Carregando o quadro</p>
        )}
      </main>
    );
  }

  const focused = board.projects.find((p) => p.key === focus);
  const open = board.ideas.find((it) => it.id === openId);
  const discarded = board.ideas.filter((it) => it.discarded);

  const countOf = (stage: Stage, separator = " de ") => {
    const ideas = column(board, stage);
    return focused ? `${ideas.filter((it) => it.project === focused.key).length}${separator}${ideas.length}` : ideas.length;
  };

  const renderRow = (it: Idea) => {
    const project = board.projects.find((p) => p.key === it.project)!;
    const classes = ["idea", focused && (it.project === focused.key ? "lit" : "dimmed"), arrived.has(it.id) && "arrived", it.discarded && "discarded", dragged?.id === it.id && "dragging"];
    return (
      <li
        key={it.id}
        class={classes.filter(Boolean).join(" ")}
        data-active-idea={it.discarded ? undefined : it.id}
        data-drop={!it.discarded && drop?.stage === it.stage && drop.before === it.id ? "" : undefined}
        draggable={!it.discarded}
        onDragStart={(e) => {
          e.dataTransfer!.effectAllowed = "move";
          e.dataTransfer!.setData("text/plain", it.title);
          setDragged(it);
        }}
        onDragEnd={() => { setDragged(null); setDrop(null); }}
      >
        <a id={`ideia-${it.id}`} href={`#${it.id}`} draggable={false} aria-current={it.id === openId ? "true" : undefined} onKeyDown={(e) => onRowKey(e, it)}>
          <span class="idea-title">{it.title}</span>
          <span class="idea-meta">
            <span class="project-name" style={{ color: projectColor(board, it.project) }}>{project.name}</span>
            {it.notes && <NotesIcon />}
            <span class="idea-id">#{it.id}</span>
          </span>
        </a>
      </li>
    );
  };

  return (
    <div class="app">
      <header class="bar">
        <h1>Pauta</h1>
        <ProjectBar board={board} focus={focused?.key ?? null} onFocus={setFocus} onAdd={(name) => run(api.addProject(name))} />
        {discarded.length > 0 && (
          <button type="button" class="quiet" aria-pressed={showDiscarded} onClick={() => setShowDiscarded(!showDiscarded)}>
            Descartadas <span class="count">{discarded.length}</span>
          </button>
        )}
        <button ref={newButton} type="button" class="primary" aria-expanded={composing} onClick={openComposer}>
          Nova ideia <kbd>N</kbd>
        </button>
      </header>

      <div class="notices" aria-live="polite">
        {offline && <p class="notice">Sem conexão com o Pauta. O quadro pode estar desatualizado; ele volta sozinho.</p>}
        {error && (
          <p class="notice error">
            {error}
            <button type="button" class="quiet" onClick={() => setError("")}>Fechar aviso</button>
          </p>
        )}
      </div>

      {composing && (
        <Composer
          board={board}
          project={focused?.key}
          onAdd={async (idea) => {
            const res = await run(api.add(idea));
            if (res) setStageShown("ideias");
            return res;
          }}
          onClose={closeComposer}
        />
      )}

      {focused && !board.ideas.some((it) => it.project === focused.key) && (
        <p class="notice">
          {focused.name} ainda não tem ideias.
          <button
            type="button"
            class="quiet"
            onClick={async () => { if (await run(api.removeProject(focused.key))) setFocus(null); }}
          >
            Remover projeto
          </button>
        </p>
      )}

      <nav class={open ? "stage-tabs covered" : "stage-tabs"} aria-label="Etapa mostrada">
        {STAGES.map((s) => (
          <button key={s.key} type="button" aria-pressed={stageShown === s.key} onClick={() => setStageShown(s.key)}>
            {s.name} <span class="count">{countOf(s.key, "/")}</span>
          </button>
        ))}
      </nav>

      <div class={open ? "work with-detail" : "work"}>
        <main class="board">
          {STAGES.map((s) => {
            const ideas = column(board, s.key);
            const gone = showDiscarded ? column(board, s.key, true) : [];
            return (
              <section
                key={s.key}
                class={`stage ${s.key}`}
                data-shown={stageShown === s.key ? "" : undefined}
                aria-labelledby={`etapa-${s.key}`}
                onDragOver={(e) => onDragOver(e, s.key)}
                onDragLeave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node)) setDrop(null); }}
                onDrop={(e) => onDrop(e, s.key)}
              >
                <h2 id={`etapa-${s.key}`}>
                  {s.name} <span class="count">{countOf(s.key)}</span>
                </h2>
                <div class="stage-scroll" data-drop-last={drop?.stage === s.key && drop.before === null ? "" : undefined}>
                  <ul>{ideas.map(renderRow)}</ul>
                  {ideas.length === 0 && <p class="empty">{s.empty}</p>}
                  {gone.length > 0 && (
                    <>
                      <h3>Descartadas</h3>
                      <ul>{gone.map(renderRow)}</ul>
                    </>
                  )}
                </div>
              </section>
            );
          })}
        </main>
        {open && (
          <Detail
            key={open.id}
            idea={open}
            board={board}
            onPatch={(patch) => run(api.update(open.id, patch))}
            onMove={async (stage) => { if (await run(api.move(open.id, { stage }))) setStageShown(stage); }}
            onClose={closeDetail}
          />
        )}
      </div>
    </div>
  );
}

function NotesIcon() {
  return (
    <svg class="notes-icon" viewBox="0 0 16 16" role="img" aria-label="Tem notas">
      <path d="M2.5 4h11M2.5 8h11M2.5 12h6" />
    </svg>
  );
}
