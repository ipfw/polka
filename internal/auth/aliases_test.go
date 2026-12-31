package auth

import (
	"context"
	"errors"
	"testing"
)

func TestNameKeyAndMatches(t *testing.T) {
	if NameKey("Калбазов, Константин") != NameKey("константин  КАЛБАЗОВ") || NameKey("Чёрный") != NameKey("Черный") {
		t.Error("keys must ignore order, case, punctuation and ё")
	}
	if NameKey("Богачев Филипп") == NameKey("Богачев Филипп Олегович") {
		t.Error("different names share a key")
	}
	if !NameMatches("калб конст", "Калбазов Константин") || NameMatches("калбанов", "Калбазов Константин") || NameMatches(" ", "Калбазов") {
		t.Error("NameMatches")
	}
}

func TestAuthorAliases(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	add := func(alias, author, kind string, want error) {
		t.Helper()
		if err := s.AddAuthorAlias(ctx, alias, author, kind); !errors.Is(err, want) {
			t.Fatalf("add %q = %v, want %v", alias, err, want)
		}
	}
	add(" Калбазов  Константин ", "Калбанов Константин", AliasSpelling, nil)
	add("Константин Калбазов", "Калбанов Константин", AliasPseudonym, ErrAliasTaken)
	add("Калбанов Константин", "Калбазов Константин", AliasSpelling, ErrAliasTaken) // the other way round
	add("Константин Калбанов", "Калбанов Константин", AliasSpelling, ErrAliasInvalid)
	add("", "Калбанов Константин", AliasSpelling, ErrAliasInvalid)
	add("Кто-то", "Калбанов Константин", "other", ErrAliasInvalid)
	add("Калбазов К", "Калбазов Константин", AliasSpelling, nil)
	add("Псевдоним", "Калбанов Константин", AliasPseudonym, nil)
	add("Чужой", "Псевдоним", AliasSpelling, nil)

	all, err := s.AuthorAliases(ctx)
	if err != nil || len(all) != 4 || all[0].Alias != "Калбазов Константин" {
		t.Fatalf("aliases = %v, %v", all, err)
	}
	// Spellings are followed further, pseudonyms are not.
	names := OtherNames(all, "Калбанов Константин")
	if len(names) != 3 || names[0].Name != "Калбазов Константин" || names[1].Kind != AliasPseudonym || names[2].Name != "Калбазов К" {
		t.Errorf("other names = %v", names)
	}
	if names = OtherNames(all, "Калбазов К"); len(names) != 3 {
		t.Errorf("from the far end = %v", names)
	}
	if err := s.DeleteAuthorAlias(ctx, all[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteAuthorAlias(ctx, all[0].ID); !errors.Is(err, ErrAliasNotFound) {
		t.Errorf("second delete = %v", err)
	}
}
