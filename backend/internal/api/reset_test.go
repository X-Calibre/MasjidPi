package api

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestResetHold(t *testing.T) {
	now := time.Now()
	calls := 0
	h := resetHandler{reset: func() error { calls++; return nil }, now: func() time.Time { return now }}
	const origin = "http://192.168.1.10:8080"
	post := func(from, action string, want int) string {
		t.Helper()
		r := httptest.NewRequest("POST", origin+"/api/system/reset", nil)
		r.RemoteAddr = "192.168.1.3:1200"
		r.Header.Set("Origin", from)
		r.Header.Set("X-MasjidFrame-Reset", action)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d want %d: %s", w.Code, want, w.Body)
		}
		var result struct{ Token string }
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Token
	}
	post("https://example.org", "begin", 403)
	post(origin, "", 403)
	token := post(origin, "begin", 200)
	now = now.Add(4999 * time.Millisecond)
	post(origin, token, 409)
	token = post(origin, "begin", 200)
	now = now.Add(21 * time.Second)
	post(origin, token, 409)
	token = post(origin, "begin", 200)
	now = now.Add(5 * time.Second)
	post(origin, token, 202)
	post(origin, token, 409)
	if calls != 1 {
		t.Fatal(calls)
	}
}
