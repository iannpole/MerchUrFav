// Package auth signs users in with Google and keeps their sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	sessionCookie = "session"
	stateCookie   = "oauth_state"
	sessionTTL    = 30 * 24 * time.Hour
)

type Auth struct {
	DB           *pgxpool.Pool
	ClientID     string
	ClientSecret string
	BaseURL      string // public address of the frontend, which proxies /api here
	AdminEmail   string

	AuthURL, TokenURL, UserInfoURL string
}

// New returns an Auth that talks to Google.
func New(db *pgxpool.Pool, clientID, clientSecret, baseURL, adminEmail string) *Auth {
	return &Auth{
		DB: db, ClientID: clientID, ClientSecret: clientSecret,
		BaseURL: strings.TrimRight(baseURL, "/"), AdminEmail: adminEmail,
		AuthURL:     "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL:    "https://oauth2.googleapis.com/token",
		UserInfoURL: "https://openidconnect.googleapis.com/v1/userinfo",
	}
}

func (a *Auth) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/google/login", a.login)
	mux.HandleFunc("GET /api/auth/google/callback", a.callback)
	mux.HandleFunc("GET /api/me", a.me)
	mux.HandleFunc("POST /api/auth/logout", a.logout)
}

func (a *Auth) redirectURI() string { return a.BaseURL + "/api/auth/google/callback" }

func (a *Auth) setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(a.BaseURL, "https://"),
	})
}

func (a *Auth) login(w http.ResponseWriter, r *http.Request) {
	if a.ClientID == "" || a.ClientSecret == "" {
		http.Error(w, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}
	state := rand.Text()
	a.setCookie(w, stateCookie, state, 600)
	http.Redirect(w, r, a.AuthURL+"?"+url.Values{
		"client_id":     {a.ClientID},
		"redirect_uri":  {a.redirectURI()},
		"response_type": {"code"},
		"scope":         {"openid email profile"},
		"state":         {state},
	}.Encode(), http.StatusFound)
}

type profile struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
}

func (a *Auth) callback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(stateCookie)
	if err != nil || c.Value == "" || c.Value != r.URL.Query().Get("state") {
		http.Error(w, "sign-in expired, try again", http.StatusBadRequest)
		return
	}
	a.setCookie(w, stateCookie, "", -1)

	code := r.URL.Query().Get("code")
	if code == "" { // the user pressed cancel at Google
		http.Redirect(w, r, a.BaseURL+"/login", http.StatusFound)
		return
	}
	p, err := a.fetchProfile(r.Context(), code)
	if err != nil {
		log.Printf("google sign-in: %v", err)
		http.Error(w, "Google sign-in failed", http.StatusBadGateway)
		return
	}
	if !p.EmailVerified {
		http.Error(w, "your Google email is not verified", http.StatusForbidden)
		return
	}
	token, err := a.startSession(r.Context(), p)
	if err != nil {
		log.Printf("start session: %v", err)
		http.Error(w, "could not sign in", http.StatusInternalServerError)
		return
	}
	a.setCookie(w, sessionCookie, token, int(sessionTTL.Seconds()))
	http.Redirect(w, r, a.BaseURL+"/login", http.StatusFound)
}

// fetchProfile trades the code for a token and asks Google who it belongs to, both over TLS.
func (a *Auth) fetchProfile(ctx context.Context, code string) (p profile, err error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", a.TokenURL, strings.NewReader(url.Values{
		"code":          {code},
		"client_id":     {a.ClientID},
		"client_secret": {a.ClientSecret},
		"redirect_uri":  {a.redirectURI()},
		"grant_type":    {"authorization_code"},
	}.Encode()))
	if err != nil {
		return p, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := doJSON(req, &token); err != nil {
		return p, err
	}

	req, err = http.NewRequestWithContext(ctx, "GET", a.UserInfoURL, nil)
	if err != nil {
		return p, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	if err := doJSON(req, &p); err != nil {
		return p, err
	}
	if p.Sub == "" || p.Email == "" {
		return p, errors.New("profile without id or email")
	}
	return p, nil
}

func doJSON(req *http.Request, v any) error {
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", req.URL.Host, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(v)
}

func hash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// startSession creates the user on first sign-in, then opens a session.
func (a *Auth) startSession(ctx context.Context, p profile) (string, error) {
	token := rand.Text()
	_, err := a.DB.Exec(ctx, `
		WITH u AS (
			INSERT INTO users (google_sub, email, name) VALUES ($1, $2, $3)
			ON CONFLICT (google_sub) DO UPDATE SET email = excluded.email, name = excluded.name
			RETURNING id
		), expired AS (
			DELETE FROM sessions WHERE expires_at < now()
		)
		INSERT INTO sessions (token_hash, user_id, expires_at) SELECT $4, id, $5 FROM u`,
		p.Sub, p.Email, p.Name, hash(token), time.Now().Add(sessionTTL))
	return token, err
}

type user struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
}

func (a *Auth) me(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		http.Error(w, "not signed in", http.StatusUnauthorized)
		return
	}
	var u user
	err = a.DB.QueryRow(r.Context(), `
		SELECT u.email, u.name FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, hash(c.Value)).Scan(&u.Email, &u.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not signed in", http.StatusUnauthorized)
		return
	}
	if err != nil {
		log.Printf("load session: %v", err)
		http.Error(w, "could not load account", http.StatusInternalServerError)
		return
	}
	u.Admin = a.AdminEmail != "" && strings.EqualFold(u.Email, a.AdminEmail)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(u)
}

func (a *Auth) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if _, err := a.DB.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash = $1`, hash(c.Value)); err != nil {
			log.Printf("logout: %v", err)
			http.Error(w, "could not sign out", http.StatusInternalServerError)
			return
		}
	}
	a.setCookie(w, sessionCookie, "", -1)
	http.Redirect(w, r, a.BaseURL+"/login", http.StatusSeeOther)
}
