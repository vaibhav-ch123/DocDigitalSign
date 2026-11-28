package auth

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RequireSender(db *pgxpool.Pool, next func(http.ResponseWriter, *http.Request, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		cookie, err := r.Cookie("sender_session")
		if err != nil {
			http.Error(w, "Sign in required", 401)
			return
		}
		var owner int64
		err = db.QueryRow(r.Context(), "SELECT user_id FROM user_sessions WHERE token_hash=$1 AND expires_at>now()", digest(cookie.Value)).Scan(&owner)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Sign in required", 401)
			return
		}
		if err != nil {
			failed(w, err)
			return
		}
		next(w, r, owner)
	}
}
