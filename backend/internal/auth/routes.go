package auth

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type service struct{ db *pgxpool.Pool }
type user struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
type credentials struct{ Name, Email, Password, Token string }

func Routes(m *http.ServeMux, db *pgxpool.Pool) {
	s := service{db}
	m.HandleFunc("POST /api/register", s.register)
	m.HandleFunc("POST /api/resend-verification", s.resendVerification)
	m.HandleFunc("POST /api/verify", s.verify)
	m.HandleFunc("POST /api/login", s.login)
	m.HandleFunc("POST /api/logout", s.logout)
	m.HandleFunc("GET /api/me", s.me)
}

func input(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var v credentials
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		http.Error(w, "JSON required", http.StatusUnsupportedMediaType)
		return v, false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&v); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return v, false
	}
	v.Email = strings.ToLower(strings.TrimSpace(v.Email))
	v.Name = strings.TrimSpace(v.Name)
	return v, true
}

func failed(w http.ResponseWriter, err error) {
	log.Printf("account operation: %T", err)
	http.Error(w, "Account service unavailable", http.StatusServiceUnavailable)
}
