package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestAuthorAliases(t *testing.T) {
	ts, client, _ := newManageServer(t)
	other := strings.NewReplacer("Толстой", "Толстый", "Война и мир", "Анна Каренина", "Текст", "Другой").Replace(opdsFB2)
	resp := uploadFiles(t, client, ts.URL+"/admin/books/upload",
		map[string][]byte{"a.fb2": []byte(opdsFB2), "b.fb2": []byte(other)}, nil)
	resp.Body.Close()

	get := func(path string) map[string]any {
		t.Helper()
		resp, err := client.Get(ts.URL + "/main/getBooks/" + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s -> %d", path, resp.StatusCode)
		}
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	post := func(c *http.Client, path string, body any, want int) {
		t.Helper()
		resp := postJSON(t, c, ts.URL+path, body)
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("POST %s -> %d, want %d", path, resp.StatusCode, want)
		}
	}
	search := func(q string) []any { return get("getSearchAuthors?search=" + url.QueryEscape(q))["authorsList"].([]any) }
	count := func(q string) any {
		return get("getSearchStats?search=" + url.QueryEscape(q))["searchStats"].(map[string]any)["authors"]
	}
	idOf := func(q string) string { return itoa64(int64(search(q)[0].(map[string]any)["AuthorID"].(float64))) }
	page := func(id string) ([]any, []any) {
		p := get("getSearchAuthorBooks?selectedItemID=" + id)
		return p["titlesList"].([]any), p["otherNames"].([]any)
	}

	right, wrong := idOf("Толстой"), idOf("Толстый")
	if books, names := page(right); len(books) != 1 || len(names) != 0 {
		t.Fatalf("before = %v %v", books, names)
	}

	// A name missing from the catalog finds the author.
	if n := len(search("Tolstoy")); n != 0 {
		t.Fatalf("found %d too early", n)
	}
	add := "/admin/authors/" + right + "/aliases"
	post(client, add, map[string]string{"name": "Tolstoy Leo", "kind": "spelling"}, 200)
	post(client, add, map[string]string{"name": "Leo Tolstoy", "kind": "spelling"}, http.StatusConflict)
	post(client, add, map[string]string{"name": " ", "kind": "spelling"}, http.StatusBadRequest)
	post(client, "/admin/authors/9999/aliases", map[string]string{"name": "X", "kind": "spelling"}, http.StatusNotFound)
	hits := search("tolst")
	if len(hits) != 1 || hits[0].(map[string]any)["Authors"] != "Толстой Лев" || hits[0].(map[string]any)["Alias"] != "Tolstoy Leo" || count("tolst") != 1.0 {
		t.Fatalf("by alias = %v, count %v", hits, count("tolst"))
	}

	// A pseudonym only links the two catalog authors...
	post(client, add, map[string]string{"name": "Лев Толстый", "kind": "pseudonym"}, 200)
	books, names := page(right)
	if len(books) != 1 || len(names) != 2 || itoa64(int64(names[1].(map[string]any)["AuthorID"].(float64))) != wrong {
		t.Fatalf("pseudonym = %v %v", books, names)
	}
	pair := "/admin/authors/aliases/" + itoa64(int64(names[1].(map[string]any)["id"].(float64))) + "/delete"
	post(client, pair, nil, 200)
	post(client, pair, nil, http.StatusNotFound)

	// ...a spelling lists their books together, on both pages.
	post(client, add, map[string]string{"name": "Лев Толстый", "kind": "spelling"}, 200)
	for _, id := range []string{right, wrong} {
		if books, names := page(id); len(books) != 2 || len(names) != 2 {
			t.Errorf("spelling, author %s = %v %v", id, books, names)
		}
	}
	// An author found by the catalog search is not repeated.
	if hits := search("Лев"); len(hits) != 2 || count("Лев") != 2.0 {
		t.Errorf("Лев = %v", hits)
	}

	// Only the administrator edits aliases.
	post(client, "/admin/users", map[string]any{"login": "reader", "password": "readpass1"}, 200)
	reader := newClientLoggedIn(t, ts.URL, "reader", "readpass1")
	post(reader, add, map[string]string{"name": "Граф", "kind": "pseudonym"}, http.StatusForbidden)
}
