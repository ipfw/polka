import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";

vi.mock("../api/lists", () => ({ fetchReadIds: vi.fn(), setRead: vi.fn(), post: vi.fn() }));
import { fetchReadIds, setRead } from "../api/lists";
import { loadReadBooks, resetReadBooks } from "../readBooks";
import BookCard from "./BookCard";

const show = () => render(<MemoryRouter><BookCard book={{ BookID: 5, Title: "Книга" }} /></MemoryRouter>);
const badge = () => document.querySelector(".book-card__read-badge");
const click = () => act(async () => void fireEvent.click(screen.getByRole("button")));

beforeEach(() => {
  setRead.mockReset().mockImplementation((id, read) => Promise.resolve({ read }));
  fetchReadIds.mockReset().mockResolvedValue({ ids: [] });
});
afterEach(() => act(() => resetReadBooks()));

it("marks and unmarks a book from its card", async () => {
  await loadReadBooks();
  show();
  expect(screen.getByRole("button").closest("a")).toBeNull();
  await click();
  expect(setRead).toHaveBeenLastCalledWith(5, true);
  expect(badge()).not.toBeNull();
  expect(screen.getByRole("button")).toHaveAttribute("aria-pressed", "true");
  await click();
  expect(setRead).toHaveBeenLastCalledWith(5, false);
  expect(badge()).toBeNull();
});

it("offers no button to anonymous visitors", async () => {
  fetchReadIds.mockRejectedValue(new Error("401"));
  await loadReadBooks();
  show();
  expect(screen.queryByRole("button")).toBeNull();
});

it("signing out during a load keeps the button away", async () => {
  let answer;
  fetchReadIds.mockReturnValue(new Promise((resolve) => (answer = resolve)));
  const loading = loadReadBooks();
  resetReadBooks();
  answer({ ids: [5] });
  await loading;
  show();
  expect(screen.queryByRole("button")).toBeNull();
  expect(badge()).toBeNull();
});

it("reports a failed save and keeps the mark as it was", async () => {
  const alertSpy = vi.spyOn(window, "alert").mockImplementation(() => {});
  setRead.mockRejectedValue(new Error("offline"));
  await loadReadBooks();
  show();
  await click();
  expect(alertSpy).toHaveBeenCalled();
  expect(badge()).toBeNull();
  alertSpy.mockRestore();
});
