import { expect, test, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { fetchHiddenBooks, restoreBook } from "../api/manage";
import { t } from "../i18n";
import HiddenBooks from "./HiddenBooks";

vi.mock("../api/manage", () => ({ fetchHiddenBooks: vi.fn(), restoreBook: vi.fn() }));

test("filter and restore only the selected edition, keep it on failure", async () => {
  fetchHiddenBooks.mockResolvedValue([
    { id: 42, title: "Книга", authors: "Автор", sourceDeleted: false },
    { id: 51, title: "Книга", authors: "Автор", sourceDeleted: true },
  ]);
  restoreBook.mockRejectedValueOnce(new Error()).mockResolvedValueOnce({});
  render(<HiddenBooks />);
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
