import { t } from "../i18n";
import { useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import BookCard from "../components/BookCard";
import { deleteTag, fetchTagBooks, renameTag } from "../api/tags";
import { loadTags, useTags } from "../bookTags";
import "./ListsPage.css";
import "./TagsPage.css";

// All the user's tags. Choosing several narrows the books to those carrying
// every chosen tag; only tags that still leave something are offered.
// The selection lives in the address, so it can be bookmarked.
const TagsPage = () => {
  const { loaded, tags, byId } = useTags();
  const [params, setParams] = useSearchParams();
  const idsKey = params.get("ids") ?? "";
  const [result, setResult] = useState(null); // { key, books, total, related, hasMore, nextOffset }
  const [failed, setFailed] = useState(false);

  const chosen = idsKey.split(",").map(Number).filter((id) => id > 0);

  useEffect(() => {
    setFailed(false);
    if (!idsKey) return undefined;
    let cancelled = false;
    fetchTagBooks(idsKey.split(","))
      .then((res) => !cancelled && setResult({ ...res, key: idsKey, books: res.titlesList ?? [] }))
      .catch(() => !cancelled && setFailed(true));
    return () => {
      cancelled = true;
    };
  }, [idsKey]);

  const choose = (ids) => setParams(ids.length ? { ids: ids.join(",") } : {});

  const current = result?.key === idsKey ? result : null;

  const loadMore = () =>
    fetchTagBooks(chosen, current.nextOffset)
      .then((res) =>
        setResult((prev) =>
          prev?.key === idsKey ? { ...prev, ...res, books: [...prev.books, ...(res.titlesList ?? [])] } : prev
        )
      )
      .catch(() => alert(t("tags.loadFail")));

  const active = chosen.length === 1 ? byId.get(chosen[0]) : null;

  const rename = () => {
    const name = prompt(t("tags.renamePrompt"), active.name)?.trim();
    if (!name || name === active.name) return;
    renameTag(active.id, name)
      .then(loadTags)
      .catch((err) => alert(err.status === 409 ? t("tags.nameTaken") : t("tags.saveFail")));
  };

  const remove = () => {
    if (!confirm(t("tags.deleteConfirm", { name: active.name, n: active.books }))) return;
    deleteTag(active.id)
      .then(() => {
        choose([]);
        return loadTags();
      })
      .catch(() => alert(t("tags.saveFail")));
  };

  const offered = chosen.length ? current?.related ?? [] : tags;

  return (
    <div className="container lists-page">
      <header className="lists-page__header">
        <h1>{t("tags.title")}</h1>
      </header>

      {!loaded && <div className="lists-page__hint">{t("loading")}</div>}
      {loaded && tags.length === 0 && <div className="lists-page__hint">{t("tags.none")}</div>}

      {chosen.length > 0 && (
        <div className="lists-page__tabs">
          {chosen.map((id) => (
            <button
              key={id}
              type="button"
              className="lists-page__tab is-active"
              title={t("tags.unselect")}
              onClick={() => choose(chosen.filter((other) => other !== id))}
            >
              {byId.get(id)?.name ?? "…"}
              <span aria-hidden="true">×</span>
            </button>
          ))}
          <button type="button" className="btn btn-link" onClick={() => choose([])}>
            {t("tags.all")}
          </button>
          {active && (
            <>
              <button type="button" className="btn btn-link" onClick={rename}>
                {t("lists.rename")}
              </button>
              <button type="button" className="btn btn-link lists-page__danger" onClick={remove}>
                {t("tags.delete")}
              </button>
            </>
          )}
        </div>
      )}

      {offered.length > 0 && (
        <div className="lists-page__tabs tags-page__offered">
          {chosen.length > 0 && <span className="tags-page__label">{t("tags.narrow")}</span>}
          {offered.map((tag) => (
            <button
              key={tag.id}
              type="button"
              className="lists-page__tab"
              onClick={() => choose([...chosen, tag.id])}
            >
              {tag.name}
              <span className="lists-page__tab-count">{tag.books}</span>
            </button>
          ))}
        </div>
      )}

      {chosen.length > 0 && failed && <div className="lists-page__hint">{t("tags.loadFail")}</div>}
      {chosen.length > 0 && !failed && !current && <div className="lists-page__hint">{t("loading")}</div>}

      {chosen.length > 0 && current && (
        <>
          <p className="tags-page__total">{t("tags.found", { n: current.total })}</p>
          <div className="lists-page__grid">
            {current.books.map((b) => (
              <BookCard book={b} key={b.BookID} />
            ))}
          </div>
          {current.hasMore && (
            <div className="lists-page__more">
              <button type="button" className="btn btn-primary" onClick={loadMore}>
                {t("lists.more")}
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
};

export default TagsPage;
