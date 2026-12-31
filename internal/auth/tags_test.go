package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestTags(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	u, err := s.CreateUser(ctx, "reader", "pass1234", "", RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := s.CreateUser(ctx, "other", "pass1234", "", RoleUser)

	tag := func(user, book int64, name string) *Tag {
		t.Helper()
		got, err := s.TagBook(ctx, user, book, name)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	sea := tag(u.ID, 1, "Море")
	// Case (Cyrillic too) and extra spaces do not make another tag.
	if again := tag(u.ID, 2, "  мОРЕ "); again.ID != sea.ID || again.Name != "Море" || again.Books != 2 {
		t.Fatalf("same tag = %+v, want %+v", again, sea)
	}
	tag(u.ID, 2, "море") // repeating is harmless
	travel := tag(u.ID, 2, "Путешествия")
	tag(u.ID, 3, "Путешествия")
	foreign := tag(other.ID, 2, "Чужой")

	for _, bad := range []string{"", "   ", strings.Repeat("я", MaxTagName+1)} {
		if _, err := s.TagBook(ctx, u.ID, 1, bad); !errors.Is(err, ErrTagName) {
			t.Errorf("TagBook(%q) = %v", bad, err)
		}
	}

	tags, _ := s.Tags(ctx, u.ID)
	if len(tags) != 2 || tags[0] != (Tag{sea.ID, "Море", 2}) || tags[1] != (Tag{travel.ID, "Путешествия", 2}) {
		t.Fatalf("tags = %+v", tags)
	}
	index, _ := s.TaggedBooks(ctx, u.ID)
	if len(index) != 3 || !slices.Equal(index[2], []int64{sea.ID, travel.ID}) {
		t.Errorf("tagged books = %v", index)
	}

	// One tag, then both: books must carry all the tags.
	ids, total, related, err := s.BooksWithTags(ctx, u.ID, []int64{sea.ID}, 10, 0)
	if err != nil || total != 2 || !slices.Equal(ids, []int64{2, 1}) {
		t.Fatalf("by one tag = %v, %d, %v", ids, total, err)
	}
	// Only the user's own tags are offered for narrowing.
	if len(related) != 1 || related[0] != (Tag{travel.ID, "Путешествия", 1}) {
		t.Errorf("related = %+v", related)
	}
	ids, total, related, _ = s.BooksWithTags(ctx, u.ID, []int64{sea.ID, travel.ID}, 10, 0)
	if total != 1 || !slices.Equal(ids, []int64{2}) || len(related) != 0 {
		t.Errorf("by two tags = %v, %d, %+v", ids, total, related)
	}
	if ids, total, _, _ = s.BooksWithTags(ctx, u.ID, []int64{sea.ID}, 1, 1); total != 2 || !slices.Equal(ids, []int64{1}) {
		t.Errorf("second page = %v, %d", ids, total)
	}

	// Another user's tags are out of reach.
	if _, _, _, err := s.BooksWithTags(ctx, u.ID, []int64{sea.ID, foreign.ID}, 10, 0); !errors.Is(err, ErrTagNotFound) {
		t.Errorf("foreign filter: %v", err)
	}
	for name, err := range map[string]error{
		"untag":  s.UntagBook(ctx, u.ID, foreign.ID, 2),
		"rename": s.RenameTag(ctx, u.ID, foreign.ID, "Моё"),
		"delete": s.DeleteTag(ctx, u.ID, foreign.ID),
	} {
		if !errors.Is(err, ErrTagNotFound) {
			t.Errorf("foreign %s: %v", name, err)
		}
	}

	if err := s.RenameTag(ctx, u.ID, travel.ID, "МОРЕ"); !errors.Is(err, ErrTagNameTaken) {
		t.Errorf("rename to a taken name: %v", err)
	}
	if err := s.RenameTag(ctx, u.ID, sea.ID, "море"); err != nil {
		t.Errorf("changing the case: %v", err)
	}
	if err := s.UntagBook(ctx, u.ID, sea.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTag(ctx, u.ID, travel.ID); err != nil {
		t.Fatal(err)
	}
	index, _ = s.TaggedBooks(ctx, u.ID)
	if len(index) != 1 || !slices.Equal(index[2], []int64{sea.ID}) {
		t.Errorf("after untag and delete = %v", index)
	}
}
