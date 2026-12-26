import { describe, expect, it } from "vitest";
import type { Board, Idea, Stage } from "./api";
import { dropMove, keyboardMove } from "./model";

const idea = (id: number, stage: Stage = "ideias"): Idea => ({
  id, stage, title: `t${id}`, notes: "", project: "rente", discarded: false, createdAt: "", updatedAt: "",
});
const ideas = [idea(1), idea(2), idea(3)];
const board: Board = { rev: 1, projects: [{ key: "rente", name: "Rente" }], ideas };

describe("keyboardMove", () => {
  it("moves between columns and stops at the edges", () => {
    expect(keyboardMove(board, ideas[0], "ArrowRight")).toEqual({ stage: "a-fazer" });
    expect(keyboardMove(board, ideas[0], "ArrowLeft")).toBeNull();
    expect(keyboardMove(board, idea(9, "feito"), "ArrowRight")).toBeNull();
  });

  it("moves inside the column and stops at the edges", () => {
    expect(keyboardMove(board, ideas[0], "ArrowUp")).toBeNull();
    expect(keyboardMove(board, ideas[1], "ArrowUp")).toEqual({ stage: "ideias", before: 1 });
    expect(keyboardMove(board, ideas[0], "ArrowDown")).toEqual({ stage: "ideias", before: 3 });
    expect(keyboardMove(board, ideas[1], "ArrowDown")).toEqual({ stage: "ideias", last: true });
    expect(keyboardMove(board, ideas[2], "ArrowDown")).toBeNull();
  });
});

describe("dropMove", () => {
  it("ignores a drop on the same place", () => {
    expect(dropMove(ideas, ideas[0], "ideias", 1)).toBeNull();
    expect(dropMove(ideas, ideas[0], "ideias", 2)).toBeNull();
    expect(dropMove(ideas, ideas[2], "ideias", null)).toBeNull();
  });

  it("drops before an idea, at the end and in an empty column", () => {
    expect(dropMove(ideas, ideas[2], "ideias", 1)).toEqual({ stage: "ideias", before: 1 });
    expect(dropMove(ideas, ideas[0], "ideias", null)).toEqual({ stage: "ideias", last: true });
    expect(dropMove([], ideas[0], "feito", null)).toEqual({ stage: "feito" });
  });
});
