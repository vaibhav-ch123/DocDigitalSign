package signing

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"docdigitalsign/internal/auth"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"mime"
	"net/http"
	"strconv"
)

type service struct{ db *pgxpool.Pool }
type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }
func invalid(msg string) error  { return problem{400, msg} }

var closed = problem{410, "This signing request is closed or the invitation has expired."}

type action func(context.Context, pgx.Tx, *http.Request, int64) (any, error)
type pdfData []byte
type challenge struct {
	ID     int64        `json:"id"`
	Cookie *http.Cookie `json:"-"`
}

func Routes(m *http.ServeMux, db *pgxpool.Pool) {
	s := service{db}
	for path, fn := range map[string]action{
		"POST /api/documents/{id}/send": send, "GET /api/documents/{id}/progress": progress,
		"POST /api/documents/{id}/void": voidRequest, "POST /api/documents/{id}/recipients/{recipient}/resend": resend,
	} {
		m.HandleFunc(path, auth.RequireSender(db, s.handle(fn)))
	}
	for path, fn := range map[string]action{
		"POST /api/signing/open": openLink, "POST /api/signing/{id}/verify": verify,
		"GET /api/signing/{id}/review": review, "GET /api/signing/{id}/pdf": pdf,
		"POST /api/signing/{id}/submit": submit, "POST /api/signing/{id}/decline": decline,
	} {
		handler := s.handle(fn)
		m.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) { handler(w, r, 0) })
	}
	go s.work(context.Background())
}
func (s service) handle(fn action) func(http.ResponseWriter, *http.Request, int64) {
	return func(w http.ResponseWriter, r *http.Request, owner int64) {
		ctx := r.Context()
		w.Header().Set("Cache-Control", "private, no-store")
		if r.Method == http.MethodPost {
			mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if mediaType != "application/json" {
				http.Error(w, "JSON required", http.StatusUnsupportedMediaType)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		tx, err := s.db.Begin(ctx)
		var result any
		if err == nil {
			defer tx.Rollback(ctx)
			result, err = fn(ctx, tx, r, owner)
			if err == nil {
				err = tx.Commit(ctx)
			}
		}
		if err != nil {
			var p problem
			switch {
			case errors.As(err, &p):
				http.Error(w, p.message, p.status)
			case errors.Is(err, pgx.ErrNoRows):
				http.Error(w, "Request unavailable", 404)
			default:
				log.Printf("signing request failed: %T", err)
				http.Error(w, "Signing service unavailable", 503)
			}
			return
		}
		switch v := result.(type) {
		case problem:
			http.Error(w, v.message, v.status)
			return // committed verification attempt
		case challenge:
			http.SetCookie(w, v.Cookie)
		case pdfData:
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Write(v)
			return
		case nil:
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
func read(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return invalid("Invalid request body")
	}
	return nil
}
func hash(s string) []byte { v := sha256.Sum256([]byte(s)); return v[:] }
func token() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func number(r *http.Request, key string) int64 {
	i, _ := strconv.ParseInt(r.PathValue(key), 10, 64)
	return i
}
func event(ctx context.Context, tx pgx.Tx, doc int64, recipient, owner any, name string) error {
	_, err := tx.Exec(ctx, "INSERT INTO document_events(document_id,recipient_id,actor_user_id,event_type) VALUES($1,$2,$3,$4)", doc, recipient, owner, name)
	return err
}
