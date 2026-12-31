import { afterEach, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { Link, MemoryRouter } from "react-router-dom";

vi.mock("./api/lists", () => ({ fetchReadIds: vi.fn(), post: vi.fn() }));
vi.mock("./api/tags", () => ({ fetchTags: vi.fn(() => Promise.resolve({ tags: [], books: {} })) }));
import { fetchReadIds } from "./api/lists";
import BookCard from "./components/BookCard";
import { setBookRead } from "./readBooks";
import { loadMarks, MarksRefresher } from "./refreshMarks";

afterEach(() => vi.useRealTimers());

const badge = () => document.querySelector(".book-card__read-badge");
const flush = () => act(async () => {});

it("picks up books marked read elsewhere, at most once in a while", async () => {
  vi.useFakeTimers();
  fetchReadIds.mockResolvedValue({ ids: [] });
  loadMarks();
  render(
    <MemoryRouter>
      <MarksRefresher />
      <Link to="/next">next</Link>
      <BookCard book={{ BookID: 42, Title: "Книга" }} />
    </MemoryRouter>
  );
  await flush();
  expect(badge()).toBeNull();

  fetchReadIds.mockResolvedValue({ ids: [42] });
  fireEvent.click(screen.getByText("next")); // too soon after the first load
  await flush();
  expect(fetchReadIds).toHaveBeenCalledTimes(1);

  vi.advanceTimersByTime(20_000);
  fireEvent.click(screen.getByText("next"));
  await flush();
  expect(badge()).not.toBeNull();

  fetchReadIds.mockResolvedValue({ ids: [] });
  vi.advanceTimersByTime(20_000);
  fireEvent(document, new Event("visibilitychange"));
  await flush();
  expect(badge()).toBeNull();
});

it("a load under way does not undo the Read button", async () => {
  let answer;
  fetchReadIds.mockReturnValue(new Promise((resolve) => (answer = resolve)));
  loadMarks();
  render(<MemoryRouter><BookCard book={{ BookID: 7, Title: "Книга" }} /></MemoryRouter>);
  act(() => setBookRead(7, true));
  answer({ ids: [] });
  await flush();
  expect(badge()).not.toBeNull();
});
