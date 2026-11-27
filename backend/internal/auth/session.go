package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func cookie(value string, age int) *http.Cookie {
	return &http.Cookie{Name: "sender_session", Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(os.Getenv("PUBLIC_URL"), "https://"), MaxAge: age}
}

func (s service) login(w http.ResponseWriter, r *http.Request) {
	v, ok := input(w, r)
	if !ok {
		return
	}
	var id int64
	var hash string
	var verified bool
	err := s.db.QueryRow(r.Context(), "SELECT id,password_hash,email_verified_at IS NOT NULL FROM users WHERE lower(email)=$1", v.Email).Scan(&id, &hash, &verified)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		failed(w, err)
		return
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(v.Password)) != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}
	if !verified {
		http.Error(w, "Verify your email before signing in", http.StatusForbidden)
		return
	}
	t := token()
	_, err = s.db.Exec(r.Context(), "INSERT INTO user_sessions(token_hash,user_id,expires_at) VALUES($1,$2,now()+interval '7 days')", digest(t), id)
	if err != nil {
		failed(w, err)
		return
	}
	http.SetCookie(w, cookie(t, 7*86400))
	w.WriteHeader(http.StatusNoContent)
}

func (s service) me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c, err := r.Cookie("sender_session")
	if err != nil {
		http.Error(w, "Sign in required", http.StatusUnauthorized)
		return
	}
	var u user
	err = s.db.QueryRow(r.Context(), "SELECT u.name,u.email FROM users u JOIN user_sessions s ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now()", digest(c.Value)).Scan(&u.Name, &u.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Sign in required", http.StatusUnauthorized)
		return
	}
	if err != nil {
		failed(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

func (s service) logout(w http.ResponseWriter, r *http.Request) {
	if _, ok := input(w, r); !ok {
		return
	}
	if c, err := r.Cookie("sender_session"); err == nil {
		if _, err = s.db.Exec(r.Context(), "DELETE FROM user_sessions WHERE token_hash=$1", digest(c.Value)); err != nil {
			failed(w, err)
			return
		}
	}
	http.SetCookie(w, cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}
