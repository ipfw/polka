import { expect, test, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { fetchHiddenBooks, restoreBook } from "../api/manage";
import { t } from "../i18n";
import HiddenBooks from "./HiddenBooks";

vi.mock("../api/manage", () => ({ fetchHiddenBooks: vi.fn(), restoreBook: vi.fn() }));

window.scrollTo = vi.fn();

test("filter and restore only the selected edition, keep it on failure", async () => {
  fetchHiddenBooks.mockResolvedValue([
    { id: 42, title: "Книга", authors: "Автор", sourceDeleted: false },
    { id: 51, title: "Книга", authors: "Автор", sourceDeleted: true },
  ]);
  restoreBook.mockRejectedValueOnce(new Error()).mockResolvedValueOnce({});
  render(<HiddenBooks />, { wrapper: MemoryRouter });
  await screen.findByText(t("hidden.sourceDeleted"));
  fireEvent.change(screen.getByRole("searchbox"), { target: { value: "42" } });
  const restore = screen.getByRole("button", { name: t("hidden.restore") });
  fireEvent.click(restore);
  await screen.findByRole("alert");
  fireEvent.click(restore);
  await screen.findByText(t("hidden.restored", { title: "Книга" }));
  expect(restoreBook).toHaveBeenLastCalledWith(42);
  expect(screen.queryByText(/ID 42/)).toBeNull();
  fireEvent.change(screen.getByRole("searchbox"), { target: { value: "" } });
  expect(screen.getByText(t("hidden.sourceDeleted"))).toBeVisible();
});

test("a long list opens in parts, and search covers all of it", async () => {
  fetchHiddenBooks.mockResolvedValue(Array.from({ length: 120 }, (_, i) => (
    { id: 1000 + i, title: `Том ${i}`, authors: "Автор", sourceDeleted: false })));
  render(<HiddenBooks />, { wrapper: MemoryRouter });
  const more = await screen.findByRole("button", { name: `${t("lists.more")} (70)` });
  expect(screen.getAllByRole("listitem")).toHaveLength(50);
  fireEvent.click(more);
  expect(screen.getAllByRole("listitem")).toHaveLength(100);
  fireEvent.change(screen.getByRole("searchbox"), { target: { value: "1119" } });
  expect(screen.getAllByRole("listitem")).toHaveLength(1);
});
