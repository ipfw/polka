package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func metaEPUB(t *testing.T, title, author string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`,
		"c.opf": `<package xmlns:dc="http://purl.org/dc/elements/1.1/"><metadata><dc:title>` + title + `</dc:title><dc:creator>` + author +
			`</dc:creator><meta name="calibre:series" content="Цикл"/><meta name="calibre:series_index" content="3.0"/></metadata></package>`,
	} {
		w, _ := zw.Create(name)
		w.Write([]byte(data))
	}
	zw.Close()
	return buf.Bytes()
}

// A bot account from --uploaders reviews the metadata, corrects it and adds
// the book, but gets no other admin rights.
func TestUploadReviewedByUploader(t *testing.T) {
	ts, admin, _ := newManageServer(t)
	uploadFiles(t, admin, ts.URL+"/admin/books/upload", map[string][]byte{"v.fb2": []byte(opdsFB2)}, nil).Body.Close()
	for _, login := range []string{"bot", "reader"} {
		postJSON(t, admin, ts.URL+"/admin/users", map[string]string{"login": login, "password": "secret123", "role": "user"}).Body.Close()
	}
	bot, reader := newClientLoggedIn(t, ts.URL, "bot", "secret123"), newClientLoggedIn(t, ts.URL, "reader", "secret123")
	upload := func(c *http.Client, name string, body []byte, fields map[string]string) (uploadResult, int) {
		t.Helper()
		resp := uploadFiles(t, c, ts.URL+"/admin/books/upload", map[string][]byte{name: body}, fields)
		defer resp.Body.Close()
		var up map[string][]uploadResult
		json.NewDecoder(resp.Body).Decode(&up)
		if len(up["results"]) != 1 {
			return uploadResult{}, resp.StatusCode
		}
		return up["results"][0], resp.StatusCode
	}

	check := map[string]string{"check": "1"}
	if _, code := upload(reader, "a.epub", nil, check); code != http.StatusForbidden {
		t.Errorf("reader upload -> %d", code)
	}
	resp := postJSON(t, bot, ts.URL+"/admin/books/1/delete", nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("bot delete -> %d", resp.StatusCode)
	}

	// The author is found in the catalog in spite of the word order; an
	// unknown one is turned to "Last First".
	known := metaEPUB(t, "Детство", "Лев Толстой")
	got, _ := upload(bot, "a.epub", known, check)
	want := &uploadMeta{Title: "Детство", Authors: []string{"Толстой Лев"}, Series: "Цикл", SeriesNum: 3}
	if got.BookID != 0 || !reflect.DeepEqual(got.Meta, want) {
		t.Fatalf("check = %+v, meta %+v", got, got.Meta)
	}
	if got, _ := upload(bot, "b.epub", metaEPUB(t, "Чайка", "Антон Павлович Чехов"), check); got.Meta == nil || got.Meta.Authors[0] != "Чехов Антон Павлович" {
		t.Errorf("unknown author = %+v", got.Meta)
	}
	if got, _ := upload(bot, "v2.fb2", []byte(opdsFB2), check); got.Duplicate == nil || got.Duplicate.Reason != "file" {
		t.Errorf("duplicate not reported: %+v", got)
	}

	// Nothing was saved by the checks, so the same file can be added.
	fields := map[string]string{"title": "Детство. Отрочество", "author": "лев толстой", "series": "Трилогия", "seriesNum": "1"}
	got, _ = upload(bot, "a.epub", known, fields)
	if got.BookID == 0 || got.Title != "Детство. Отрочество" || got.Authors != "Толстой Лев" {
		t.Fatalf("add = %+v", got)
	}
	r, err := bot.Get(ts.URL + "/main/getBooks/getSearchTitles?search=" + "%D0%9E%D1%82%D1%80%D0%BE%D1%87%D0%B5%D1%81%D1%82%D0%B2%D0%BE")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var found struct {
		TitlesList []struct {
			SeriesTitle string
			SeqNumber   int
		} `json:"titlesList"`
	}
	json.NewDecoder(r.Body).Decode(&found)
	if len(found.TitlesList) != 1 || found.TitlesList[0].SeriesTitle != "Трилогия" || found.TitlesList[0].SeqNumber != 1 {
		t.Errorf("saved = %+v", found)
	}

	// The corrected title takes part in the search for similar books.
	pdf := []byte("%PDF " + strings.Repeat("x", 50))
	fields = map[string]string{"title": "Война и мир", "author": "Толстой Лев"}
	if got, _ := upload(bot, "scan.pdf", pdf, fields); !got.NeedConfirm || got.Duplicate == nil {
		t.Fatalf("similar = %+v", got)
	}
	fields["force"] = "1"
	if got, _ := upload(bot, "scan.pdf", pdf, fields); got.BookID == 0 {
		t.Errorf("forced = %+v", got)
	}
}
