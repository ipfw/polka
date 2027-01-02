import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { fetchHiddenBooks, restoreBook } from "../api/manage";
import { t } from "../i18n";
import "./AdminLibraryPage.css";

const PAGE = 50;

export default function HiddenBooks() {
  const [books, setBooks] = useState(null);
  const [query, setQuery] = useState("");
  const [limit, setLimit] = useState(PAGE);
  const [busy, setBusy] = useState(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [reload, setReload] = useState(0);

  // The router keeps the scroll position of the management page.
  useEffect(() => { window.scrollTo(0, 0); }, []);

  useEffect(() => {
    let cancelled = false;
    fetchHiddenBooks()
      .then((items) => { if (!cancelled) setBooks(items); })
      .catch(() => { if (!cancelled) setError(t("hidden.loadError")); });
    return () => { cancelled = true; };
  }, [reload]);

  async function restore(book) {
    setBusy(book.id);
    setError("");
    setMessage("");
    try {
      await restoreBook(book.id);
      setBooks((prev) => prev.filter((item) => item.id !== book.id));
      setMessage(t(book.sourceDeleted ? "hidden.cleared" : "hidden.restored", { title: book.title }));
    } catch {
      setError(t("hidden.restoreError"));
    } finally {
      setBusy(null);
    }
  }

  const term = query.trim().toLowerCase();
  const matches = books?.filter((b) => [b.title, b.authors, String(b.id)].some((v) => v.toLowerCase().includes(term)));
  return (
    <div className="container library-admin">
      <header className="library-admin__header">
        <Link to="/admin/library">{t("hidden.back")}</Link>
        <h1>{t("hidden.title")}{books && " (" + books.length + ")"}</h1>
      </header>
      <p className="library-admin__hint">{t("hidden.hint")}</p>
      {error && <p role="alert">{error} <button className="btn btn-link" type="button" onClick={() => {
        setError(""); setBooks(null); setReload((n) => n + 1);
      }}>{t("hidden.retry")}</button></p>}
      <div role="status">{message}</div>
      {!books && !error && t("loading")}
      {books?.length === 0 && t("hidden.empty")}
      {books?.length > 0 && <>
        <input type="search" className="library-admin__search" aria-label={t("hidden.search")} placeholder={t("hidden.search")}
          value={query} onChange={(e) => { setQuery(e.target.value); setLimit(PAGE); }} />
        {!matches.length && <p>{t("hidden.noMatches")}</p>}
        <ul className="library-admin__results">
          {matches.slice(0, limit).map((book) => (
            <li key={book.id} style={{ flexWrap: "wrap" }}>
              <div style={{ flex: "1 1 16rem", overflowWrap: "anywhere" }}>
                <strong>{book.title}</strong> · ID {book.id}
                <div className="library-admin__authors">{book.authors}</div>
                {book.sourceDeleted && <div>{t("hidden.sourceDeleted")}</div>}
              </div>
              <button type="button" className="btn btn-ghost" disabled={busy !== null} onClick={() => restore(book)}>
                {busy === book.id ? "…" : t(book.sourceDeleted ? "hidden.clear" : "hidden.restore")}
              </button>
            </li>
          ))}
        </ul>
        {matches.length > limit && (
          <button type="button" className="btn btn-ghost library-admin__more" onClick={() => setLimit((n) => n + PAGE)}>
            {t("lists.more")} ({matches.length - limit})
          </button>
        )}
      </>}
    </div>
  );
}
