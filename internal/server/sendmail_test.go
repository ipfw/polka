package server

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func fakeSMTP(t *testing.T) (host string, port int, got chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got = make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		r := bufio.NewReader(conn)
		w := func(s string) { conn.Write([]byte(s + "\r\n")) }
		w("220 fake")
		var data strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					w("250 OK")
					got <- data.String()
					continue
				}
				data.WriteString(line)
				continue
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				w("250-fake")
				w("250 OK")
			case strings.HasPrefix(cmd, "DATA"):
				w("354 ok")
				inData = true
			case strings.HasPrefix(cmd, "QUIT"):
				w("221 bye")
				return
			default:
				w("250 OK")
			}
		}
	}()
	h, p, _ := net.SplitHostPort(ln.Addr().String())
	port = 0
	for _, c := range p {
		port = port*10 + int(c-'0')
	}
	return h, port, got
}

func TestSendBookByEmail(t *testing.T) {
	for _, mode := range []string{"default", "original", "epub"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "default" {
				if _, err := exec.LookPath("pandoc"); err != nil {
					t.Skip("requires pandoc")
				}
			}
			ts, client, _ := newManageServer(t)
			filename := "voyna.fb2"
			source := []byte(opdsFB2)
			if mode == "epub" {
				filename = "native.epub"
				source = metaEPUB(t, "Native", "Author Name")
			}

			resp := uploadFiles(t, client, ts.URL+"/admin/books/upload", map[string][]byte{
				filename: source,
			}, nil)
			var up map[string][]uploadResult
			json.NewDecoder(resp.Body).Decode(&up)
			resp.Body.Close()
			bookID := up["results"][0].BookID

			send := func() int {
				r, err := client.Post(ts.URL+"/api/v1/books/"+itoa64(bookID)+"/send", "application/json", nil)
				if err != nil {
					t.Fatalf("send request: %v", err)
				}
				defer r.Body.Close()
				return r.StatusCode
			}

			// No SMTP configured -> 503
			if code := send(); code != http.StatusServiceUnavailable {
				t.Fatalf("send without smtp -> %d", code)
			}

			// Configure SMTP at the fake server + enable
			host, port, got := fakeSMTP(t)
			postJSON(t, client, ts.URL+"/admin/settings", map[string]any{
				"smtp": map[string]any{
					"enabled": true, "host": host, "port": port,
					"from": "lib@polka.test", "security": "none",
				},
			}).Body.Close()

			// No reader email yet -> 400
			if code := send(); code != http.StatusBadRequest {
				t.Fatalf("send without reader email -> %d", code)
			}

			// Set reader email
			postJSON(t, client, ts.URL+"/api/v1/me/reader-email", map[string]any{"email": "me@kindle.com"}).Body.Close()

			url := ts.URL + "/api/v1/me/reader-email"
			bad := postJSON(t, client, url, map[string]string{"format": "bad"})
			bad.Body.Close()
			if bad.StatusCode != 400 {
				t.Fatal("invalid format accepted")
			}
			if mode == "original" {
				postJSON(t, client, url, map[string]string{"format": mode}).Body.Close()
			}
			if code := send(); code != http.StatusOK {
				t.Fatalf("send -> %d, want 200", code)
			}
			select {
			case msg := <-got:
				ext := ".epub"
				if mode == "original" {
					ext = ".fb2"
				} else if !strings.Contains(msg, "application/epub+zip") {
					t.Fatal("missing EPUB MIME type")
				}
				_, body, ok := strings.Cut(msg, "Content-Disposition: attachment; filename=")
				name, payload, _ := strings.Cut(body, "\r\n\r\n")
				if !ok || !strings.HasSuffix(name, ext+`"`) {
					t.Fatalf("incorrect filename %q", name)
				}
				encoded, _, _ := strings.Cut(payload, "\r\n--")
				raw, err := base64.StdEncoding.DecodeString(encoded)
				if err != nil {
					t.Fatal(err)
				}
				if mode == "default" {
					z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
					if err != nil || len(z.File) == 0 || z.File[0].Name != "mimetype" {
						t.Fatal("not EPUB")
					}
				} else if !bytes.Equal(raw, source) {
					t.Fatal("original changed")
				}
				// Push a position using only the file recovered from the SMTP message.
				password := "test-device-password"
				postJSON(t, client, ts.URL+"/api/v1/me/kosync", map[string]string{"password": password}).Body.Close()
				doc := referenceDigest(raw)
				if code, _ := kosyncDo(t, ts.URL, "PUT", "/syncs/progress", "admin", md5hex(password),
					`{"document":"`+doc+`","progress":"/body/p[3]","percentage":0.37,"device":"Kobo"}`); code != http.StatusOK {
					t.Fatalf("sync returned %d", code)
				}
				prog := getJSONWith(t, client, ts.URL+"/api/v1/read/"+itoa64(bookID)+"/progress")
				if prog["progress"] != 0.37 {
					t.Fatalf("wrong progress for mailed attachment: %v", prog)
				}
				for _, want := range []string{"To: me@kindle.com", "multipart/mixed", "base64"} {
					if !strings.Contains(msg, want) {
						t.Errorf("sent message missing %q", want)
					}
				}
			case <-time.After(5 * time.Second):
				t.Fatal("fake smtp received nothing")
			}
		})
	}
}

func TestSecretRoundtrip(t *testing.T) {
	s := &Server{secret: make([]byte, 32)}
	for i := range s.secret {
		s.secret[i] = byte(i)
	}
	enc := s.encryptSecret("hunter2")
	if enc == "" || enc == "hunter2" {
		t.Fatal("not encrypted")
	}
	if dec := s.decryptSecret(enc); dec != "hunter2" {
		t.Errorf("roundtrip = %q", dec)
	}
}
