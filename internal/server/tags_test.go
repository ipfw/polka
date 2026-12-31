package server

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestBookTags(t *testing.T) {
	ts, client, _ := newManageServer(t)

	resp := uploadFiles(t, client, ts.URL+"/admin/books/upload", map[string][]byte{"a.fb2": []byte(opdsFB2)}, nil)
	var up map[string][]uploadResult
	json.NewDecoder(resp.Body).Decode(&up)
	resp.Body.Close()
	bookURL := ts.URL + "/api/v1/books/" + itoa64(up["results"][0].BookID)

	post := func(c *http.Client, url string, body any, want int) map[string]map[string]any {
		t.Helper()
		resp := postJSON(t, c, url, body)
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("POST %s -> %d, want %d", url, resp.StatusCode, want)
		}
		var out map[string]map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	get := func(url string, want int) map[string]any {
		t.Helper()
		resp, err := client.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("GET %s -> %d, want %d", url, resp.StatusCode, want)
		}
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	id := func(m map[string]map[string]any) string { return itoa64(int64(m["tag"]["id"].(float64))) }

	sea := id(post(client, bookURL+"/tags", map[string]string{"name": "море"}, 200))
	travel := id(post(client, bookURL+"/tags", map[string]string{"name": "путешествия"}, 200))
	post(client, bookURL+"/tags", map[string]string{"name": " "}, http.StatusBadRequest)

	index := get(ts.URL+"/api/v1/tags", 200)
	if len(index["tags"].([]any)) != 2 || len(index["books"].(map[string]any)) != 1 {
		t.Fatalf("tags = %v", index)
	}
	found := get(ts.URL+"/api/v1/tags/books?ids="+sea, 200)
	if len(found["titlesList"].([]any)) != 1 || found["total"] != 1.0 || found["hasMore"] != false || len(found["related"].([]any)) != 1 {
		t.Errorf("by tag = %v", found)
	}
	// A repeated id is the same filter, not an impossible one.
	if found = get(ts.URL+"/api/v1/tags/books?ids="+sea+","+travel+","+sea, 200); found["total"] != 1.0 {
		t.Errorf("by both tags = %v", found)
	}
	get(ts.URL+"/api/v1/tags/books?ids=", http.StatusBadRequest)
	get(ts.URL+"/api/v1/tags/books?ids=9999", http.StatusNotFound)

	post(client, ts.URL+"/api/v1/tags/"+sea, map[string]string{"name": "Путешествия"}, http.StatusConflict)
	post(client, ts.URL+"/api/v1/tags/"+sea, map[string]string{"name": "океан"}, 200)

	// Tags are personal: another user can neither see nor change them.
	postJSON(t, client, ts.URL+"/admin/users", map[string]any{"login": "reader", "password": "readpass1"}).Body.Close()
	reader := newClientLoggedIn(t, ts.URL, "reader", "readpass1")
	post(reader, ts.URL+"/api/v1/tags/"+sea+"/delete", nil, http.StatusNotFound)
	post(reader, bookURL+"/tags/remove", map[string]any{"tagId": json.Number(sea)}, http.StatusNotFound)

	post(client, bookURL+"/tags/remove", map[string]any{"tagId": json.Number(sea)}, 200)
	post(client, ts.URL+"/api/v1/tags/"+travel+"/delete", nil, 200)
	index = get(ts.URL+"/api/v1/tags", 200)
	if len(index["tags"].([]any)) != 1 || len(index["books"].(map[string]any)) != 0 {
		t.Errorf("after removal = %v", index)
	}
}
