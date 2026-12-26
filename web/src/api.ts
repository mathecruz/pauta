export type Stage = "ideias" | "a-fazer" | "fazendo" | "feito";

export interface Project {
  key: string;
  name: string;
}

export interface Idea {
  id: number;
  title: string;
  notes: string;
  project: string;
  stage: Stage;
  discarded: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface Board {
  rev: number;
  projects: Project[];
  ideas: Idea[];
}

export interface Changed {
  board: Board;
  idea?: Idea;
}

export interface NewIdea {
  title: string;
  project: string;
  notes: string;
}

export type Patch = Partial<Pick<Idea, "title" | "notes" | "project" | "discarded">>;

export interface Move {
  stage: Stage;
  before?: number;
  last?: boolean;
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new Error("O Pauta não respondeu. Confira se o servidor está rodando e tente de novo.");
  }
  const data = await res.json().catch(() => null);
  if (!res.ok) throw new Error(data?.error ?? `O servidor respondeu com erro ${res.status}.`);
  return data as T;
}

export const api = {
  board: () => request<Board>("GET", "/board"),
  add: (idea: NewIdea) => request<Changed>("POST", "/ideas", idea),
  update: (id: number, patch: Patch) => request<Changed>("PATCH", `/ideas/${id}`, patch),
  move: (id: number, move: Move) => request<Changed>("POST", `/ideas/${id}/move`, move),
  addProject: (name: string) => request<Changed>("POST", "/projects", { name }),
  removeProject: (key: string) => request<Changed>("DELETE", `/projects/${encodeURIComponent(key)}`),
};
