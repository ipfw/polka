package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

// Personal book tags live in users.db next to the reading lists and survive
// collection re-import. Tags are created on first use; names are unique per
// user regardless of case (name_key is folded in Go: SQLite's NOCASE only
// knows ASCII).

const tagsSchema = `
CREATE TABLE IF NOT EXISTS tags (
	id         INTEGER PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	name       TEXT NOT NULL,
	name_key   TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	UNIQUE (user_id, name_key)
);

CREATE TABLE IF NOT EXISTS book_tags (
	tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
	book_id  INTEGER NOT NULL,
	added_at TEXT NOT NULL DEFAULT (datetime('now')),
	PRIMARY KEY (tag_id, book_id)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS idx_book_tags_book ON book_tags (book_id);
`

// MaxTagName is the longest allowed tag name, in characters.
const MaxTagName = 64

var (
	ErrTagNotFound  = errors.New("tag not found")
	ErrTagNameTaken = errors.New("tag name already exists")
	ErrTagName      = errors.New("tag name must be 1 to 64 characters")
)

type Tag struct {
	ID    int64
	Name  string
	Books int
}

// cleanTagName collapses whitespace and returns the name with its folded key.
func cleanTagName(name string) (string, string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || utf8.RuneCountInString(name) > MaxTagName {
		return "", "", ErrTagName
	}
	return name, strings.ToLower(name), nil
}

func scanTags(rows *sql.Rows) ([]Tag, error) {
	defer rows.Close()
	var out []Tag
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Books); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Tags returns the user's tags with book counts, by name.
func (s *Service) Tags(ctx context.Context, userID int64) ([]Tag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, (SELECT count(*) FROM book_tags bt WHERE bt.tag_id = t.id)
		FROM tags t WHERE t.user_id = ? ORDER BY t.name_key`, userID)
	if err != nil {
		return nil, err
	}
	return scanTags(rows)
}

// TaggedBooks returns the tag ids of every book the user tagged.
func (s *Service) TaggedBooks(ctx context.Context, userID int64) (map[int64][]int64, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT bt.book_id, bt.tag_id FROM book_tags bt JOIN tags t ON t.id = bt.tag_id
		WHERE t.user_id = ? ORDER BY t.name_key`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]int64{}
	for rows.Next() {
		var book, tag int64
		if err := rows.Scan(&book, &tag); err != nil {
			return nil, err
		}
		out[book] = append(out[book], tag)
	}
	return out, rows.Err()
}

// TagBook puts the tag on the book, creating the tag if the user has none
// with this name.
func (s *Service) TagBook(ctx context.Context, userID, bookID int64, name string) (*Tag, error) {
	name, key, err := cleanTagName(name)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO tags (user_id, name, name_key) VALUES (?, ?, ?)`, userID, name, key); err != nil {
		return nil, err
	}
	var t Tag
	if err := tx.QueryRowContext(ctx,
		`SELECT id, name FROM tags WHERE user_id = ? AND name_key = ?`, userID, key).Scan(&t.ID, &t.Name); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO book_tags (tag_id, book_id) VALUES (?, ?)`, t.ID, bookID); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM book_tags WHERE tag_id = ?`, t.ID).Scan(&t.Books); err != nil {
		return nil, err
	}
	return &t, tx.Commit()
}

// ownsTags checks that every tag belongs to the user.
func (s *Service) ownsTags(ctx context.Context, userID int64, tagIDs ...int64) error {
	for _, id := range tagIDs {
		var one int
		err := s.db.QueryRowContext(ctx, `SELECT 1 FROM tags WHERE id = ? AND user_id = ?`, id, userID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTagNotFound
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// UntagBook takes the tag off the book; the tag itself stays.
func (s *Service) UntagBook(ctx context.Context, userID, tagID, bookID int64) error {
	if err := s.ownsTags(ctx, userID, tagID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM book_tags WHERE tag_id = ? AND book_id = ?`, tagID, bookID)
	return err
}

func (s *Service) RenameTag(ctx context.Context, userID, tagID int64, name string) error {
	name, key, err := cleanTagName(name)
	if err != nil {
		return err
	}
	if err := s.ownsTags(ctx, userID, tagID); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE tags SET name = ?, name_key = ? WHERE id = ?`, name, key, tagID)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return ErrTagNameTaken
	}
	return err
}

func (s *Service) DeleteTag(ctx context.Context, userID, tagID int64) error {
	if err := s.ownsTags(ctx, userID, tagID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM tags WHERE id = ?`, tagID)
	return err
}

// matchAll is a subquery selecting the books that carry every given tag.
// tagIDs must be distinct.
func matchAll(tagIDs []int64) (string, []any) {
	args := make([]any, 0, len(tagIDs)+1)
	for _, id := range tagIDs {
		args = append(args, id)
	}
	args = append(args, len(tagIDs))
	return `SELECT book_id, max(added_at) AS added FROM book_tags
		WHERE tag_id IN (?` + strings.Repeat(", ?", len(tagIDs)-1) + `)
		GROUP BY book_id HAVING count(*) = ?`, args
}

// BooksWithTags returns the books carrying all the given tags (recently
// tagged first), their total number, and the other tags found on them with
// counts, for narrowing the selection further.
func (s *Service) BooksWithTags(ctx context.Context, userID int64, tagIDs []int64, limit, offset int) (ids []int64, total int, related []Tag, err error) {
	if len(tagIDs) == 0 {
		return nil, 0, nil, ErrTagNotFound
	}
	if err := s.ownsTags(ctx, userID, tagIDs...); err != nil {
		return nil, 0, nil, err
	}
	sub, args := matchAll(tagIDs)

	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM (`+sub+`)`, args...).Scan(&total); err != nil {
		return nil, 0, nil, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT book_id FROM (`+sub+`) ORDER BY added DESC, book_id DESC LIMIT ? OFFSET ?`,
		append(append([]any{}, args...), limit, offset)...)
	if err != nil {
		return nil, 0, nil, err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, 0, nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, nil, err
	}

	// Tags are matched by user: other users may have tagged the same books.
	trows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, count(*) FROM (`+sub+`) m
		JOIN book_tags bt ON bt.book_id = m.book_id
		JOIN tags t ON t.id = bt.tag_id
		WHERE t.user_id = ? GROUP BY t.id ORDER BY t.name_key`,
		append(append([]any{}, args...), userID)...)
	if err != nil {
		return nil, 0, nil, err
	}
	all, err := scanTags(trows)
	if err != nil {
		return nil, 0, nil, err
	}
	chosen := map[int64]bool{}
	for _, id := range tagIDs {
		chosen[id] = true
	}
	for _, t := range all {
		if !chosen[t.ID] {
			related = append(related, t)
		}
	}
	return ids, total, related, nil
}
