package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/vestigiumincaligne/polka/internal/auth"
	"github.com/vestigiumincaligne/polka/internal/store"
)

// authorsNamed returns the catalog authors with exactly this name
// (in any word order).
func (s *Server) authorsNamed(ctx context.Context, name string) ([]store.AuthorEntry, error) {
	key := auth.NameKey(name)
	return s.st.AuthorsNamed(ctx, name, func(n string) bool { return auth.NameKey(n) == key })
}

// otherNames describes the author's other names for the author page and
// returns the ids of the authors whose books belong on that page as well.
func (s *Server) otherNames(ctx context.Context, name string) ([]map[string]any, []int64, error) {
	aliases, err := s.users.AuthorAliases(ctx)
	if err != nil {
		return nil, nil, err
	}
	list := []map[string]any{}
	var same []int64
	for _, o := range auth.OtherNames(aliases, name) {
		authors, err := s.authorsNamed(ctx, o.Name)
		if err != nil {
			return nil, nil, err
		}
		item := map[string]any{"id": o.AliasID, "name": o.Name, "kind": o.Kind}
		for _, a := range authors {
			item["AuthorID"] = a.ID
			if o.Kind == auth.AliasSpelling {
				same = append(same, a.ID)
			}
		}
		list = append(list, item)
	}
	return list, same, nil
}

type aliasHit struct {
	store.AuthorEntry
	Alias string // the name the query matched
}

// searchAliases finds authors by their other names, leaving out those the
// catalog search finds anyway.
func (s *Server) searchAliases(ctx context.Context, query string) ([]aliasHit, error) {
	aliases, err := s.users.AuthorAliases(ctx)
	if err != nil {
		return nil, err
	}
	var hits []aliasHit
	seen := map[int64]bool{}
	for _, a := range aliases {
		for _, pair := range [][2]string{{a.Alias, a.Author}, {a.Author, a.Alias}} {
			if !auth.NameMatches(query, pair[0]) || auth.NameMatches(query, pair[1]) {
				continue
			}
			authors, err := s.authorsNamed(ctx, pair[1])
			if err != nil {
				return nil, err
			}
			for _, e := range authors {
				if !seen[e.ID] {
					seen[e.ID] = true
					hits = append(hits, aliasHit{e, pair[0]})
				}
			}
		}
	}
	return hits, nil
}

func (s *Server) aliasError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrAliasNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, auth.ErrAliasTaken):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, auth.ErrAliasInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		s.apiError(w, err)
	}
}

// POST /admin/authors/{id}/aliases {name, kind} — the author is also known as name.
func (s *Server) handleAliasAdd(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var req struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	author, err := s.st.AuthorName(r.Context(), id)
	if err != nil {
		s.apiError(w, err)
		return
	}
	if err := s.users.AddAuthorAlias(r.Context(), req.Name, author, req.Kind); err != nil {
		s.aliasError(w, err)
		return
	}
	s.log.Info("author alias added", "author", author, "alias", req.Name, "kind", req.Kind)
	writeJSON(w, map[string]any{"ok": true})
}

// POST /admin/authors/aliases/{id}/delete
func (s *Server) handleAliasDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := s.users.DeleteAuthorAlias(r.Context(), id); err != nil {
		s.aliasError(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}
