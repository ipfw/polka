import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import BookListPage from "./BookListPage";

vi.mock("../api/fetchBooks", () => ({
  fetchAuthorBooks: vi.fn(),
  fetchSeriesBooks: vi.fn(),
  fetchShelfBooks: vi.fn(),
}));
vi.mock("../api/lists", () => ({
  setRead: vi.fn(),
  fetchReadIds: vi.fn(() => Promise.resolve({ ids: [] })),
}));
vi.mock("../api/aliases", () => ({
  addAuthorAlias: vi.fn(() => Promise.resolve({})),
  deleteAuthorAlias: vi.fn(() => Promise.resolve({})),
}));
import { addAuthorAlias, deleteAuthorAlias } from "../api/aliases";
import { fetchAuthorBooks, fetchSeriesBooks } from "../api/fetchBooks";
import { t } from "../i18n";

const books = [
  { BookID: 1, Title: "А", SeriesID: 20, SeriesTitle: "Доктор", SeqNumber: 1 },
  { BookID: 2, Title: "Б", SeriesID: 20, SeriesTitle: "Доктор", SeqNumber: 2 },
  { BookID: 3, Title: "В", SeriesID: 10, SeriesTitle: "Алгоритм", SeqNumber: 1 },
  { BookID: 4, Title: "Г" },
];

const renderAt = (path, user) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/author/:authorId" element={<BookListPage kind="author" user={user} />} />
        <Route path="/series/:seriesId" element={<BookListPage kind="series" />} />
      </Routes>
    </MemoryRouter>
  );

const seriesLinks = () =>
  [...document.querySelectorAll(".booklist-page__series-link")].map((a) => [
    a.getAttribute("href"),
    a.children[0].textContent,
    a.children[1].textContent,
  ]);

describe("BookListPage", () => {
  beforeEach(() => vi.clearAllMocks());

  it("lists the author's series with book counts, alphabetically", async () => {
    fetchAuthorBooks.mockResolvedValue({ titlesList: books, title: "Автор" });
    renderAt("/author/5");
    await screen.findByRole("heading", { name: t("scope.series") });
    expect(seriesLinks()).toEqual([
      ["/series/10", "Алгоритм", t("books.count", { n: 1 })],
      ["/series/20", "Доктор", t("books.count", { n: 2 })],
    ]);
  });

  it("shows no series block when the author has none", async () => {
    fetchAuthorBooks.mockResolvedValue({ titlesList: [books[3]], title: "Автор" });
    renderAt("/author/5");
    await screen.findByText("Г");
    expect(seriesLinks()).toEqual([]);
  });

  it("shows no series block on a series page", async () => {
    fetchSeriesBooks.mockResolvedValue({ titlesList: books.slice(0, 2), title: "Доктор" });
    renderAt("/series/20");
    await screen.findByText("А");
    expect(seriesLinks()).toEqual([]);
  });

  const otherNames = [
    { id: 1, name: "Калбазов Константин", kind: "spelling" },
    { id: 2, name: "Гэлбрейт Роберт", kind: "pseudonym", AuthorID: 77 },
  ];

  it("shows the author's other names to readers without edit controls", async () => {
    fetchAuthorBooks.mockResolvedValue({ titlesList: books, title: "Автор", otherNames });
    renderAt("/author/5", { role: "user" });
    await screen.findByText("Калбазов Константин");
    expect(screen.getByRole("link", { name: "Гэлбрейт Роберт" })).toHaveAttribute("href", "/author/77");
    expect(screen.queryByText(t("aliases.open"))).toBeNull();
    expect(screen.queryByLabelText(t("aliases.remove", { name: "Гэлбрейт Роберт" }))).toBeNull();
  });

  it("lets the administrator add and remove names, reloading the page", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(true);
    fetchAuthorBooks.mockResolvedValue({ titlesList: books, title: "Автор", otherNames });
    renderAt("/author/5", { role: "admin" });
    fireEvent.click(await screen.findByText(t("aliases.open")));
    fireEvent.change(screen.getByLabelText(t("aliases.placeholder")), { target: { value: " Иванов Иван " } });
    fireEvent.change(screen.getByLabelText(t("aliases.kind")), { target: { value: "pseudonym" } });
    fireEvent.click(screen.getByText(t("aliases.add")));
    await waitFor(() => expect(fetchAuthorBooks).toHaveBeenCalledTimes(2));
    expect(addAuthorAlias).toHaveBeenCalledWith("5", "Иванов Иван", "pseudonym");
    fireEvent.click(await screen.findByLabelText(t("aliases.remove", { name: "Калбазов Константин" })));
    await waitFor(() => expect(fetchAuthorBooks).toHaveBeenCalledTimes(3));
    expect(deleteAuthorAlias).toHaveBeenCalledWith(1);
  });
});
