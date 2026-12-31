package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Author aliases tie together the names one author is known by. They are
// shared by all users and live in users.db: the catalog itself stays as the
// inpx has it. An alias is a pair of plain names rather than author ids, so it
// survives catalog updates and re-imports, and either name may be missing from
// the catalog ("Калбазов" is not there, "Калбанов" is).

const aliasesSchema = `
CREATE TABLE IF NOT EXISTS author_aliases (
	id         INTEGER PRIMARY KEY,
	alias      TEXT NOT NULL,
	alias_key  TEXT NOT NULL,
	author     TEXT NOT NULL,
	author_key TEXT NOT NULL,
	kind       TEXT NOT NULL CHECK (kind IN ('spelling', 'pseudonym')),
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	UNIQUE (alias_key, author_key)
);
`

// Alias kinds: a spelling is the same name written differently, so the books
// are listed together; a pseudonym only links the authors to each other.
const (
	AliasSpelling  = "spelling"
	AliasPseudonym = "pseudonym"
)

// MaxAuthorName is the longest allowed alias, in characters.
const MaxAuthorName = 200

var (
	ErrAliasNotFound = errors.New("alias not found")
	ErrAliasTaken    = errors.New("alias already exists")
	ErrAliasInvalid  = errors.New("invalid alias")
)

type AuthorAlias struct {
	ID     int64
	Alias  string
	Author string
	Kind   string
}

func nameWords(name string) []string {
	name = strings.ReplaceAll(strings.ToLower(name), "ё", "е")
	return strings.FieldsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	})
}

// NameKey identifies a name regardless of word order, case, punctuation and
// ё/е: "Константин Калбазов" and "Калбазов, Константин" have the same key.
func NameKey(name string) string {
	words := nameWords(name)
	slices.Sort(words)
	return strings.Join(words, " ")
}

// NameMatches reports whether every word of the query starts some word of the
// name, like the catalog's author search does.
func NameMatches(query, name string) bool {
	q, words := nameWords(query), nameWords(name)
	for _, w := range q {
		if !slices.ContainsFunc(words, func(n string) bool { return strings.HasPrefix(n, w) }) {
			return false
		}
	}
	return len(q) > 0
}

// AuthorAliases returns all aliases, oldest first.
func (s *Service) AuthorAliases(ctx context.Context) ([]AuthorAlias, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, alias, author, kind FROM author_aliases ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuthorAlias
	for rows.Next() {
		var a AuthorAlias
		if err := rows.Scan(&a.ID, &a.Alias, &a.Author, &a.Kind); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AddAuthorAlias records that the author is also known as alias.
func (s *Service) AddAuthorAlias(ctx context.Context, alias, author, kind string) error {
	alias, author = strings.Join(strings.Fields(alias), " "), strings.Join(strings.Fields(author), " ")
	aliasKey, authorKey := NameKey(alias), NameKey(author)
	if aliasKey == "" || authorKey == "" || aliasKey == authorKey ||
		utf8.RuneCountInString(alias) > MaxAuthorName ||
		(kind != AliasSpelling && kind != AliasPseudonym) {
		return ErrAliasInvalid
	}
	// The pair is the same whichever way round it was entered.
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO author_aliases (alias, alias_key, author, author_key, kind)
		SELECT ?1, ?2, ?3, ?4, ?5 WHERE NOT EXISTS (SELECT 1 FROM author_aliases
			WHERE (alias_key = ?2 AND author_key = ?4) OR (alias_key = ?4 AND author_key = ?2))`,
		alias, aliasKey, author, authorKey, kind)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrAliasTaken)
	}
	return nil
}

func (s *Service) DeleteAuthorAlias(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM author_aliases WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrAliasNotFound)
	}
	return nil
}

// OtherName is a name linked to an author through an alias.
type OtherName struct {
	AliasID int64
	Name    string
	Kind    string
}

// OtherNames collects the names linked to name. Spellings are followed further
// (a spelling of a spelling is the same author), pseudonyms are not.
func OtherNames(aliases []AuthorAlias, name string) []OtherName {
	var out []OtherName
	seen := map[string]bool{NameKey(name): true}
	queue := []string{NameKey(name)}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, a := range aliases {
			other := ""
			switch cur {
			case NameKey(a.Author):
				other = a.Alias
			case NameKey(a.Alias):
				other = a.Author
			}
			key := NameKey(other)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, OtherName{AliasID: a.ID, Name: other, Kind: a.Kind})
			if a.Kind == AliasSpelling {
				queue = append(queue, key)
			}
		}
	}
	return out
}
