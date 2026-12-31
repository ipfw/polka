import { t } from "../i18n";
import { useId, useState } from "react";
import { Link } from "react-router-dom";
import { tagBook, untagBook } from "../api/tags";
import { loadTags, useBookTags, useTags } from "../bookTags";
import "./TagEditor.css";

// The user's tags on the book page: open, remove, add (existing tags are
// suggested while typing, a new name creates a tag).
const TagEditor = ({ bookId }) => {
  const { tags } = useTags();
  const own = useBookTags(bookId);
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const listId = useId();

  const run = (request) => {
    setBusy(true);
    return request
      .then(loadTags)
      .then(() => true)
      .catch(() => alert(t("tags.saveFail")))
      .finally(() => setBusy(false));
  };

  const submit = (e) => {
    e.preventDefault();
    if (!name.trim() || busy) return;
    run(tagBook(bookId, name.trim())).then((ok) => ok && setName(""));
  };

  const used = new Set(own.map((tag) => tag.id));

  return (
    <div className="tag-editor">
      <span className="tag-editor__label">{t("tags.mine")}</span>
      {own.map((tag) => (
        <span className="tag tag-editor__tag" key={tag.id}>
          <Link to={`/tags?ids=${tag.id}`}>{tag.name}</Link>
          <button
            type="button"
            onClick={() => run(untagBook(bookId, tag.id))}
            disabled={busy}
            aria-label={t("tags.removeFrom", { name: tag.name })}
            title={t("tags.removeFrom", { name: tag.name })}
          >
            ×
          </button>
        </span>
      ))}
      <form className="tag-editor__form" onSubmit={submit}>
        <input
          type="text"
          list={listId}
          maxLength={64}
          placeholder={t("tags.add")}
          aria-label={t("tags.add")}
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <datalist id={listId}>
          {tags.filter((tag) => !used.has(tag.id)).map((tag) => (
            <option key={tag.id} value={tag.name} />
          ))}
        </datalist>
        {name.trim() && (
          <button type="submit" className="btn btn-primary" disabled={busy} aria-label={t("tags.addButton")}>
            +
          </button>
        )}
      </form>
    </div>
  );
};

export default TagEditor;
