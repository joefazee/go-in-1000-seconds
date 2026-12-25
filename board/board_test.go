package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func call(t *testing.T, h http.Handler, method, path, body string) (int, string) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body)))
	b, err := io.ReadAll(w.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	return w.Code, strings.TrimSpace(string(b))
}

// checkBoard holds every store to the same behavior.
func checkBoard(t *testing.T, h http.Handler) {
	const want = `{"code":"GO127","from":"Lagos","to":"Frankfurt","seats":186}`
	steps := []struct {
		method, path, body string
		code               int
		reply              string
	}{
		{"GET", "/flights/GO127", "", 404, "flight not found"},
		{"PUT", "/flights/GO127", `{"from":"Lagos","to":"Frankfurt","seats":186}`, 200, want},
		{"GET", "/flights/GO127", "", 200, want},
		{"PUT", "/flights/GO127", `{"seats":`, 400, "invalid JSON"},
		{"PUT", "/flights/GO127", `{"seats":"many"}`, 400, "invalid JSON"},
		{"GET", "/flights/x'%20OR%20'1'='1", "", 404, "flight not found"},
		{"PUT", "/flights/GO127", `{"Seats":9}`, 400, "invalid JSON"},
		{"PUT", "/flights/%FF", `{"seats":9}`, 500, "internal error"},
		{"DELETE", "/flights/GO127", "", 405, "Method Not Allowed"},
		{"GET", "/flights/GO127", "", 200, want},
	}
	for _, s := range steps {
		if code, reply := call(t, h, s.method, s.path, s.body); code != s.code || reply != s.reply {
			t.Errorf("%s %s = %d %q, want %d %q", s.method, s.path, code, reply, s.code, s.reply)
		}
	}
}

// checkTogether fails under -race, or with a busy database, when a store is not safe to share.
func checkTogether(t *testing.T, h http.Handler) {
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			path := fmt.Sprintf("/flights/GO%d", i%10)
			if code, reply := call(t, h, "PUT", path, `{"seats":1}`); code != 200 {
				t.Errorf("PUT %s = %d %q", path, code, reply)
			}
			if code, reply := call(t, h, "GET", path, ""); code != 200 {
				t.Errorf("GET %s = %d %q", path, code, reply)
			}
		})
	}
	wg.Wait()
}

func TestMemory(t *testing.T) {
	h := routes(&server{store: NewMemory()})
	checkBoard(t, h)
	checkTogether(t, h)
}

func TestSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flights.db")
	open := func() *SQLite {
		store, err := OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { store.db.Close() })
		return store
	}

	first := open()
	h := routes(&server{store: first})
	checkBoard(t, h)
	checkTogether(t, h)
	if err := first.db.Close(); err != nil {
		t.Fatal(err)
	}

	// A saved flight is still there after a restart.
	h = routes(&server{store: open()})
	if code, reply := call(t, h, "GET", "/flights/GO127", ""); code != 200 || !strings.Contains(reply, "Lagos") {
		t.Errorf("after a restart: %d %q", code, reply)
	}
}
