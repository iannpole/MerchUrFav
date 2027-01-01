package auth

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"merchurfav/migrations"
)

// Runs the whole sign-in against a fake Google and a real database.
func TestSignInFlow(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(ctx, migrations.Schema); err != nil {
		t.Fatal(err)
	}
	const sub = "test-sub-signin-flow"
	db.Exec(ctx, `DELETE FROM users WHERE google_sub = $1`, sub)
	defer db.Exec(ctx, `DELETE FROM users WHERE google_sub = $1`, sub)

	verified := "true"
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"access_token":"t"}`)
			return
		}
		io.WriteString(w, `{"sub":"`+sub+`","email":"Owner@example.com","name":"Owner","email_verified":`+verified+`}`)
	}))
	defer google.Close()

	a := New(db, "id", "secret", "http://shop.test", "owner@example.com")
	a.TokenURL, a.UserInfoURL = google.URL+"/token", google.URL+"/userinfo"
	mux := http.NewServeMux()
	a.Register(mux)
	do := func(method, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, nil)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	login := do("GET", "/api/auth/google/login")
	loc, err := url.Parse(login.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := login.Result().Cookies()[0]
	callback := "/api/auth/google/callback?code=c&state=" + loc.Query().Get("state")

	if rec := do("GET", callback); rec.Code != http.StatusBadRequest {
		t.Fatalf("callback without state cookie = %d, want 400", rec.Code)
	}
	verified = "false"
	if rec := do("GET", callback, state); rec.Code != http.StatusForbidden {
		t.Fatalf("unverified email = %d, want 403", rec.Code)
	}
	verified = "true"

	var session *http.Cookie
	for range 2 { // signing in twice must not create a second user
		for _, c := range do("GET", callback, state).Result().Cookies() {
			if c.Name == sessionCookie {
				session = c
			}
		}
	}
	if session == nil {
		t.Fatal("no session cookie")
	}
	var users int
	db.QueryRow(ctx, `SELECT count(*) FROM users WHERE google_sub = $1`, sub).Scan(&users)
	if users != 1 {
		t.Fatalf("users = %d, want 1", users)
	}
	if rec := do("GET", "/api/me", session); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"admin":true`) {
		t.Fatalf("me = %d %s", rec.Code, rec.Body)
	}
	do("POST", "/api/auth/logout", session)
	if rec := do("GET", "/api/me", session); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout = %d, want 401", rec.Code)
	}
}
