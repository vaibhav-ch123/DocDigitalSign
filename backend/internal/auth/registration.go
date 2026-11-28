package auth

import (
	"context"
	"docdigitalsign/internal/mailer"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s service) register(w http.ResponseWriter, r *http.Request) {
	v, ok := input(w, r)
	if !ok {
		return
	}
	addr, err := mail.ParseAddress(v.Email)
	if err != nil || addr.Address != v.Email || strings.ContainsAny(v.Email, " \t\r\n") || v.Name == "" || len(v.Password) < 8 || len(v.Password) > 72 {
		http.Error(w, "Enter a name, valid email and password of 8–72 bytes", http.StatusBadRequest)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(v.Password), bcrypt.DefaultCost)
	if err != nil {
		failed(w, err)
		return
	}
	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		failed(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var id int64
	err = tx.QueryRow(ctx, "INSERT INTO users(name,email,password_hash) VALUES($1,$2,$3) ON CONFLICT DO NOTHING RETURNING id", v.Name, v.Email, string(hash)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if err != nil {
		failed(w, err)
		return
	}
	if err = issueVerification(ctx, tx, id, v.Email); err != nil {
		failed(w, err)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		failed(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func issueVerification(ctx context.Context, tx pgx.Tx, id int64, email string) error {
	t := token()
	_, err := tx.Exec(ctx, "INSERT INTO email_verification_tokens(user_id,token_hash,expires_at) VALUES($1,$2,now()+interval '24 hours')", id, digest(t))
	if err != nil {
		return err
	}
	link := os.Getenv("PUBLIC_URL") + "/verify#" + t
	message := "From: DocDigitalSign <accounts@docdigitalsign.test>\r\nTo: " + email + "\r\nSubject: Verify your DocDigitalSign email\r\n\r\nOpen this link to verify your email within 24 hours:\r\n" + link + "\r\n"
	return mailer.Send(email, message)
}

func (s service) resendVerification(w http.ResponseWriter, r *http.Request) {
	v, ok := input(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		failed(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var id int64
	err = tx.QueryRow(ctx, "SELECT id FROM users WHERE lower(email)=$1 AND email_verified_at IS NULL FOR UPDATE", v.Email).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if err != nil {
		failed(w, err)
		return
	}
	var recent bool
	err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM email_verification_tokens WHERE user_id=$1 AND created_at > now()-interval '1 minute')", id).Scan(&recent)
	if err != nil {
		failed(w, err)
		return
	}
	if recent {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if _, err = tx.Exec(ctx, "DELETE FROM email_verification_tokens WHERE user_id=$1 AND used_at IS NULL", id); err != nil {
		failed(w, err)
		return
	}
	if err = issueVerification(ctx, tx, id, v.Email); err != nil {
		log.Printf("verification resend failed: %T", err)
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		failed(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (s service) verify(w http.ResponseWriter, r *http.Request) {
	v, ok := input(w, r)
	if !ok {
		return
	}
	tag, err := s.db.Exec(r.Context(), `WITH account AS (
 SELECT u.id FROM users u JOIN email_verification_tokens t ON t.user_id=u.id
 WHERE t.token_hash=$1 AND u.email_verified_at IS NULL FOR UPDATE OF u
), used AS (UPDATE email_verification_tokens SET used_at=now() WHERE user_id IN (SELECT id FROM account) AND token_hash=$1 AND used_at IS NULL AND expires_at>now() RETURNING user_id)
 UPDATE users SET email_verified_at=coalesce(email_verified_at,now()) FROM used WHERE users.id=used.user_id`, digest(v.Token))
	if err != nil {
		failed(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "Link expired or already used", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
