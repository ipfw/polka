import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";

vi.mock("../api/tags", () => ({
  fetchTags: vi.fn(),
  fetchTagBooks: vi.fn(),
  tagBook: vi.fn(() => Promise.resolve({})),
  untagBook: vi.fn(() => Promise.resolve({})),
  renameTag: vi.fn(),
  deleteTag: vi.fn(),
}));
import { fetchTagBooks, fetchTags, tagBook, untagBook } from "../api/tags";
import { loadTags, resetTags } from "../bookTags";
import BookCard from "../components/BookCard";
import TagEditor from "../components/TagEditor";
import TagsPage from "./TagsPage";

const sea = { id: 1, name: "море", books: 2 };
const travel = { id: 2, name: "путешествия", books: 1 };
const book = (id) => ({ BookID: id, Title: `Книга ${id}` });

const show = (node, at = "/") => render(<MemoryRouter initialEntries={[at]}>{node}</MemoryRouter>);

beforeEach(async () => {
  resetTags();
  fetchTags.mockResolvedValue({ tags: [sea, travel], books: { 7: [1, 2], 8: [1] } });
  await loadTags();
});

describe("TagsPage", () => {
  it("narrows the books by a second tag and goes back", async () => {
    fetchTagBooks.mockImplementation((ids) =>
      Promise.resolve(
        ids.length === 2
          ? { titlesList: [book(7)], total: 1, related: [], hasMore: false }
          : { titlesList: [book(7), book(8)], total: 2, related: [travel], hasMore: false }
      )
    );
    show(<TagsPage />, "/tags");
    fireEvent.click(screen.getByRole("button", { name: /море/ }));
    expect(await screen.findByText("Книга 8")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: /путешествия/ }));
    await waitFor(() => expect(screen.queryByText("Книга 8")).toBeNull());
    expect(await screen.findByText("Книга 7")).toBeInTheDocument();
    expect(fetchTagBooks).toHaveBeenLastCalledWith(["1", "2"]);
    fireEvent.click(screen.getByRole("button", { name: /море/ })); // drops "море" from the filter
    await waitFor(() => expect(fetchTagBooks).toHaveBeenLastCalledWith(["2"]));
  });

  it("opens a selection from the address and loads the next page", async () => {
    fetchTagBooks
      .mockResolvedValueOnce({ titlesList: [book(7)], total: 2, related: [], hasMore: true, nextOffset: 1 })
      .mockResolvedValueOnce({ titlesList: [book(8)], total: 2, related: [], hasMore: false, nextOffset: 2 });
    show(<TagsPage />, "/tags?ids=1");
    fireEvent.click(await screen.findByRole("button", { name: /Показать ещё|Show more/ }));
    expect(await screen.findByText("Книга 8")).toBeInTheDocument();
    expect(screen.getByText("Книга 7")).toBeInTheDocument();
    expect(fetchTagBooks).toHaveBeenLastCalledWith([1], 1);
  });
});

describe("TagEditor", () => {
  it("adds and removes tags", async () => {
    show(<TagEditor bookId={8} />);
    expect(screen.getByRole("link", { name: "море" })).toHaveAttribute("href", "/tags?ids=1");
    // Only tags the book does not have yet are suggested.
    expect([...document.querySelectorAll("option")].map((o) => o.value)).toEqual(["путешествия"]);

    fetchTags.mockResolvedValue({ tags: [sea, travel], books: { 8: [1, 2] } });
    const input = screen.getByRole("combobox");
    fireEvent.change(input, { target: { value: " путешествия " } });
    fireEvent.submit(input.closest("form"));
    expect(await screen.findByRole("link", { name: "путешествия" })).toBeInTheDocument();
    expect(tagBook).toHaveBeenCalledWith(8, "путешествия");
    expect(input.value).toBe("");

    fetchTags.mockResolvedValue({ tags: [sea, travel], books: { 8: [2] } });
    fireEvent.click(screen.getByRole("button", { name: /«море»|“море”/ }));
    await waitFor(() => expect(screen.queryByRole("link", { name: "море" })).toBeNull());
    expect(untagBook).toHaveBeenCalledWith(8, 1);
  });
});

describe("tags on book cards", () => {
  it("links to the tag and disappears on sign-out", () => {
    show(<BookCard book={book(8)} />);
    expect(screen.getByRole("link", { name: "#море" })).toHaveAttribute("href", "/tags?ids=1");
    act(() => resetTags());
    expect(document.querySelector(".book-card__tags")).toBeNull();
  });
});
