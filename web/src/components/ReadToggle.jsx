import { useState } from "react";
import { t } from "../i18n";
import { setRead } from "../api/lists";
import { setBookRead, useCanMarkRead, useIsRead } from "../readBooks";
import "./ReadToggle.css";

// ✓ in the corner of a cover: shows that the book is read and, for a signed-in
// user, marks or unmarks it without opening the book.
const ReadToggle = ({ bookId }) => {
  const isRead = useIsRead(bookId);
  const canMark = useCanMarkRead();
  const [busy, setBusy] = useState(false);

  const mark = <span className={isRead ? "book-card__read-badge" : "book-card__read-empty"}>✓</span>;

  if (!canMark) {
    return isRead ? (
      <span className="read-toggle" title={t("card.read")} role="img" aria-label={t("card.read")}>
        {mark}
      </span>
    ) : null;
  }

  const flip = () => {
    if (busy) return;
    setBusy(true);
    setRead(bookId, !isRead)
      .then((res) => setBookRead(bookId, res.read))
      .catch(() => alert(t("card.readFail")))
      .finally(() => setBusy(false));
  };

  return (
    <button
      type="button"
      className={`read-toggle read-toggle--button ${isRead ? "is-on" : ""}`}
      onClick={flip}
      aria-busy={busy}
      aria-pressed={isRead}
      aria-label={t("card.read")}
      title={isRead ? t("book.read.unmark") : t("book.read.mark")}
    >
      {mark}
    </button>
  );
};

export default ReadToggle;
