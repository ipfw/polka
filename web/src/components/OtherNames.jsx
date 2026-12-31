import { t } from "../i18n";
import { useState } from "react";
import { Link } from "react-router-dom";
import { addAuthorAlias, deleteAuthorAlias } from "../api/aliases";
import "./OtherNames.css";

// Other names of an author: spellings (their books are on this page too) and
// pseudonyms (links to the other author). The administrator edits them here.
const OtherNames = ({ authorId, names, canEdit, onChange }) => {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [kind, setKind] = useState("spelling");
  const [busy, setBusy] = useState(false);

  if (!names.length && !canEdit) return null;

  const run = (request) => {
    setBusy(true);
    return request
      .then(() => {
        onChange();
        return true;
      })
      .catch((err) => alert(t(err.status === 409 ? "aliases.taken" : "aliases.saveFail")))
      .finally(() => setBusy(false));
  };

  const submit = (e) => {
    e.preventDefault();
    if (!name.trim() || busy) return;
    run(addAuthorAlias(authorId, name.trim(), kind)).then((ok) => {
      if (!ok) return;
      setName("");
      setOpen(false);
    });
  };

  const remove = (item) => {
    if (window.confirm(t("aliases.deleteConfirm", { name: item.name }))) run(deleteAuthorAlias(item.id));
  };

  return (
    <div className="other-names">
      {names.length > 0 && <span className="other-names__label">{t("aliases.title")}</span>}
      {names.map((item) => (
        <span className="tag other-names__item" key={item.name}>
          {item.AuthorID ? <Link to={`/author/${item.AuthorID}`}>{item.name}</Link> : item.name}
          {item.kind === "pseudonym" && <small>{t("aliases.pseudonym")}</small>}
          {canEdit && (
            <button
              type="button"
              onClick={() => remove(item)}
              disabled={busy}
              aria-label={t("aliases.remove", { name: item.name })}
              title={t("aliases.remove", { name: item.name })}
            >
              ×
            </button>
          )}
        </span>
      ))}
      {canEdit && !open && (
        <button type="button" className="btn btn-link other-names__open" onClick={() => setOpen(true)}>
          {t("aliases.open")}
        </button>
      )}
      {canEdit && open && (
        <form className="other-names__form" onSubmit={submit}>
          <input
            type="text"
            maxLength={200}
            autoFocus
            placeholder={t("aliases.placeholder")}
            aria-label={t("aliases.placeholder")}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          <select value={kind} aria-label={t("aliases.kind")} onChange={(e) => setKind(e.target.value)}>
            <option value="spelling">{t("aliases.kind.spelling")}</option>
            <option value="pseudonym">{t("aliases.kind.pseudonym")}</option>
          </select>
          <button type="submit" className="btn btn-primary" disabled={busy || !name.trim()}>
            {t("aliases.add")}
          </button>
          <button type="button" className="btn btn-ghost" onClick={() => setOpen(false)}>
            {t("aliases.cancel")}
          </button>
        </form>
      )}
    </div>
  );
};

export default OtherNames;
