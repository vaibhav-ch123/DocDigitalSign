package documents

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"docdigitalsign/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type service struct{ db *pgxpool.Pool }

func Routes(mux *http.ServeMux, db *pgxpool.Pool) {
	s := service{db}
	mux.HandleFunc("POST /api/documents", auth.RequireSender(db, s.upload))
	mux.HandleFunc("GET /api/documents", auth.RequireSender(db, s.list))
	mux.HandleFunc("GET /api/documents/{id}/{kind}", auth.RequireSender(db, s.file))
	mux.HandleFunc("GET /api/documents/{id}/editor", auth.RequireSender(db, s.readEditor))
	mux.HandleFunc("PUT /api/documents/{id}/editor", auth.RequireSender(db, s.saveEditor))
}

type document struct {
	ID      int64     `json:"id"`
	Title   string    `json:"title"`
	Status  string    `json:"status"`
	Created time.Time `json:"createdAt"`
	Pages   int       `json:"pages"`
	Size    int64     `json:"sizeBytes"`
}

func failure(w http.ResponseWriter, err error) {
	log.Printf("document operation failed: %T", err)
	http.Error(w, "Document service unavailable", http.StatusServiceUnavailable)
}

func (s service) list(w http.ResponseWriter, r *http.Request, owner int64) {
	rows, err := s.db.Query(r.Context(), `SELECT d.id,d.title,d.status,d.created_at,f.page_count,f.size_bytes
 FROM documents d JOIN document_files f ON f.document_id=d.id AND f.kind='original'
 WHERE d.owner_id=$1 AND strpos(lower(d.title),lower($2))>0 ORDER BY d.created_at DESC,d.id DESC`, owner, strings.TrimSpace(r.URL.Query().Get("q")))
	if err != nil {
		failure(w, err)
		return
	}
	defer rows.Close()
	docs := []document{}
	for rows.Next() {
		var d document
		if err := rows.Scan(&d.ID, &d.Title, &d.Status, &d.Created, &d.Pages, &d.Size); err != nil {
			failure(w, err)
			return
		}
		docs = append(docs, d)
	}
	if err := rows.Err(); err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(docs)
}

func (s service) file(w http.ResponseWriter, r *http.Request, owner int64) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	kind := r.PathValue("kind")
	if kind != "original" && kind != "completed" {
		http.NotFound(w, r)
		return
	}
	var name string
	var data, expected []byte
	var created time.Time
	err = s.db.QueryRow(r.Context(), `SELECT f.original_filename,b.contents,f.sha256,f.created_at
 FROM documents d JOIN document_files f ON f.document_id=d.id AND f.kind=$3
 JOIN document_file_contents b ON b.file_id=f.id WHERE d.id=$1 AND d.owner_id=$2 AND ($3<>'completed' OR d.status='completed')`, id, owner, kind).Scan(&name, &data, &expected, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	actual := sha256.Sum256(data)
	if !bytes.Equal(actual[:], expected) {
		http.Error(w, "Document integrity check failed", 500)
		return
	}
	w.Header().Set("ETag", fmt.Sprintf("\"%x\"", actual))
	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": name}))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'self'")
	http.ServeContent(w, r, name, created, bytes.NewReader(data))
}
