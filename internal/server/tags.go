package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/vestigiumincaligne/polka/internal/auth"
)

// maxFilterTags caps how many tags one filter request may combine.
const maxFilterTags = 20

func (s *Server) tagError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrTagNotFound):
		http.Error(w, "tag not found", http.StatusNotFound)
	case errors.Is(err, auth.ErrTagNameTaken):
		http.Error(w, "tag name already exists", http.StatusConflict)
	case errors.Is(err, auth.ErrTagName):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		s.apiError(w, err)
	}
}

func tagsJSON(tags []auth.Tag) []map[string]any {
	out := make([]map[string]any, 0, len(tags))
	for _, t := range tags {
		out = append(out, map[string]any{"id": t.ID, "name": t.Name, "books": t.Books})
	}
	return out
}

// GET /api/v1/tags — the user's tags and which books carry them
// (for the tags on book cards).
func (s *Server) handleTagsGet(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	tags, err := s.users.Tags(r.Context(), u.ID)
	if err != nil {
		s.apiError(w, err)
		return
	}
	books, err := s.users.TaggedBooks(r.Context(), u.ID)
	if err != nil {
		s.apiError(w, err)
		return
	}
	writeJSON(w, map[string]any{"tags": tagsJSON(tags), "books": books})
}

// GET /api/v1/tags/books?ids=1,2 — books carrying all the given tags.
func (s *Server) handleTagBooks(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var tagIDs []int64
	for _, part := range strings.Split(r.URL.Query().Get("ids"), ",") {
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || len(tagIDs) == maxFilterTags {
			http.Error(w, "invalid ids", http.StatusBadRequest)
			return
		}
		if !slices.Contains(tagIDs, id) {
			tagIDs = append(tagIDs, id)
		}
	}
	limit := intParam(r, "limit", 60)
	offset := 0
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v > 0 {
		offset = v
	}
	ids, total, related, err := s.users.BooksWithTags(r.Context(), u.ID, tagIDs, limit, offset)
	if err != nil {
		s.tagError(w, err)
		return
	}
	writeJSON(w, map[string]any{
		"titlesList": s.resolveBooksJSON(r, ids),
		"total":      total,
		"related":    tagsJSON(related),
		"hasMore":    offset+len(ids) < total,
		"nextOffset": offset + len(ids),
	})
}

// tagRequest handles the common part of the tag write requests: the user,
// the numeric {id} and the JSON body.
func (s *Server) tagRequest(w http.ResponseWriter, r *http.Request, body any) (*auth.User, int64) {
	u := s.requireUser(w, r)
	if u == nil {
		return nil, 0
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return nil, 0
	}
	if body != nil {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return nil, 0
		}
	}
	return u, id
}

// POST /api/v1/books/{id}/tags {name} — tag a book, creating the tag if needed.
func (s *Server) handleBookTagAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	u, bookID := s.tagRequest(w, r, &req)
	if u == nil {
		return
	}
	tag, err := s.users.TagBook(r.Context(), u.ID, bookID, req.Name)
	if err != nil {
		s.tagError(w, err)
		return
	}
	writeJSON(w, map[string]any{"tag": tagsJSON([]auth.Tag{*tag})[0]})
}

// POST /api/v1/books/{id}/tags/remove {tagId} — take a tag off a book.
func (s *Server) handleBookTagRemove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TagID int64 `json:"tagId"`
	}
	u, bookID := s.tagRequest(w, r, &req)
	if u == nil {
		return
	}
	if err := s.users.UntagBook(r.Context(), u.ID, req.TagID, bookID); err != nil {
		s.tagError(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// POST /api/v1/tags/{id} {name} — rename.
func (s *Server) handleTagRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	u, id := s.tagRequest(w, r, &req)
	if u == nil {
		return
	}
	if err := s.users.RenameTag(r.Context(), u.ID, id, req.Name); err != nil {
		s.tagError(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// POST /api/v1/tags/{id}/delete — delete a tag; the books stay.
func (s *Server) handleTagDelete(w http.ResponseWriter, r *http.Request) {
	u, id := s.tagRequest(w, r, nil)
	if u == nil {
		return
	}
	if err := s.users.DeleteTag(r.Context(), u.ID, id); err != nil {
		s.tagError(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}
