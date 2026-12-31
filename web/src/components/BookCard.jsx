import { t } from "../i18n";
import { useState } from "react";
import { Link } from "react-router-dom";
import api from "../api/api";
import RatingStars from "./RatingStars";
import { useIsRead } from "../readBooks";
import { useBookTags } from "../bookTags";
import "./BookCard.css";

const BookCard = ({ book, size = "md" }) => {
  const [coverFailed, setCoverFailed] = useState(false);
  const isRead = useIsRead(book?.BookID);
  const tags = useBookTags(book?.BookID);

  if (!book) return null;

  const { BookID, Title, AuthorsNames, Authors, SeriesID, SeriesTitle, SeqNumber, Year, LibRate, ReadingProgress } =
    book;

  const initials = (Title || "").trim().slice(0, 2).toUpperCase();
  const seriesLabel =
    SeriesTitle && SeqNumber
      ? `${SeriesTitle} · ${SeqNumber}`
      : SeriesTitle || (Year ? `${Year}` : "");
  const authorLinks = Array.isArray(Authors) ? Authors.filter((a) => a?.AuthorID && a?.Name) : [];

  return (
    <article className={`book-card book-card--${size}`}>
      <Link to={`/book/${BookID}`} className="book-card__cover-link" aria-label={Title}>
        <div className="book-card__cover">
          {coverFailed ? (
            <div className="book-card__cover-fallback">
              <span>{initials || "?"}</span>
            </div>
          ) : (
            <img
              src={api.coverUrl(BookID)}
              alt=""
              loading="lazy"
              onError={() => setCoverFailed(true)}
            />
          )}
          {isRead && (
            <div className="book-card__read-badge" title={t("card.read")} aria-label={t("card.read")}>
              ✓
            </div>
          )}
          {LibRate > 0 && (
            <div className="book-card__rating-badge">
              <RatingStars value={LibRate} size="sm" showNumeric={false} />
            </div>
          )}
          {typeof ReadingProgress === "number" && (
            <div className="book-card__progress" title={`${Math.round(ReadingProgress * 100)}%`}>
              <div
                className="book-card__progress-fill"
                style={{ width: `${Math.max(2, Math.round(ReadingProgress * 100))}%` }}
              />
            </div>
          )}
        </div>
      </Link>

      <div className="book-card__meta">
        <Link to={`/book/${BookID}`} className="book-card__title" title={Title}>
          {Title}
        </Link>
        {authorLinks.length ? (
          <div className="book-card__author" title={AuthorsNames || authorLinks.map((a) => a.Name).join(", ")}>
            {authorLinks.map((a, i) => (
              <span key={a.AuthorID}>
                {i > 0 && ", "}
                <Link to={`/author/${a.AuthorID}`} className="book-card__meta-link">
                  {a.Name}
                </Link>
              </span>
            ))}
          </div>
        ) : (
          AuthorsNames && (
            <div className="book-card__author" title={AuthorsNames}>
              {AuthorsNames}
            </div>
          )
        )}
        {seriesLabel && (
          <div className="book-card__series" title={SeriesTitle || undefined}>
            {SeriesTitle && SeriesID ? (
              <Link to={`/series/${SeriesID}`} className="book-card__meta-link">
                {seriesLabel}
              </Link>
            ) : (
              seriesLabel
            )}
          </div>
        )}
        {tags.length > 0 && (
          <div className="book-card__tags" title={tags.map((tag) => tag.name).join(", ")}>
            {tags.map((tag) => (
              <Link key={tag.id} to={`/tags?ids=${tag.id}`} className="book-card__meta-link">
                #{tag.name}
              </Link>
            ))}
          </div>
        )}
      </div>
    </article>
  );
};

export default BookCard;
