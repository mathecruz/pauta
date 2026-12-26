import type { Board, Idea, Move, Stage } from "./api";

export const STAGES: { key: Stage; name: string; empty: string }[] = [
  { key: "ideias", name: "Ideias", empty: "Anote a primeira ideia com a tecla N, ou peça ao Claude." },
  { key: "a-fazer", name: "A fazer", empty: "Arraste para cá o que você decidiu fazer." },
  { key: "fazendo", name: "Fazendo", empty: "Nada em andamento." },
  { key: "feito", name: "Feito", empty: "O que você terminar fica aqui." },
];

const COLORS = 8;

export function projectColor(board: Board, key: string): string {
  const i = board.projects.findIndex((p) => p.key === key);
  return `var(--project-${(Math.max(i, 0) % COLORS) + 1})`;
}

export function column(board: Board, stage: Stage, discarded = false): Idea[] {
  return board.ideas.filter((it) => it.stage === stage && it.discarded === discarded);
}

/** The move an Alt+arrow makes, or null at the edge of the board. */
export function keyboardMove(board: Board, idea: Idea, key: string): Move | null {
  const stage = STAGES.findIndex((s) => s.key === idea.stage);
  const next = STAGES[stage + (key === "ArrowRight" ? 1 : -1)];
  if (key === "ArrowLeft" || key === "ArrowRight") return next ? { stage: next.key } : null;

  const ideas = column(board, idea.stage);
  const at = ideas.findIndex((it) => it.id === idea.id);
  if (key === "ArrowUp") return at > 0 ? { stage: idea.stage, before: ideas[at - 1].id } : null;
  if (key !== "ArrowDown" || at === ideas.length - 1) return null;
  const after = ideas[at + 2];
  return after ? { stage: idea.stage, before: after.id } : { stage: idea.stage, last: true };
}

/** Where a drop lands, given the idea right below the pointer (null = end). */
export function dropMove(ideas: Idea[], dragged: Idea, stage: Stage, before: number | null): Move | null {
  const rest = ideas.filter((it) => it.id !== dragged.id);
  const at = ideas.findIndex((it) => it.id === dragged.id);
  if (before === dragged.id) return null;
  if (at >= 0 && (ideas[at + 1]?.id ?? null) === before) return null;
  if (before === null) return rest.length ? { stage, last: true } : { stage };
  return { stage, before };
}

const day = new Intl.DateTimeFormat("pt-BR", { day: "numeric", month: "short", year: "numeric" });

export function formatDay(iso: string): string {
  return day.format(new Date(iso));
}
