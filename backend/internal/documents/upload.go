package documents

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const maxPDF = 10 << 20

// qpdf checks the file structure before the page count is trusted.
func inspectPDF(ctx context.Context, data []byte) (int, error) {
	file, err := os.CreateTemp("", "document-*.pdf")
	if err != nil {
		return 0, err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closeErr := file.Close()
	if err != nil {
		return 0, err
	}
	if closeErr != nil {
		return 0, closeErr
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "qpdf", "--check", file.Name()).Run(); err != nil {
		return 0, err
	}
	// Even a PDF with an empty user password can be encrypted.
	err = exec.CommandContext(ctx, "qpdf", "--is-encrypted", file.Name()).Run()
	var exit *exec.ExitError
	if err == nil {
		return 0, errors.New("encrypted PDF")
	}
	if !errors.As(err, &exit) || exit.ExitCode() != 2 {
		return 0, err
	}
	out, err := exec.CommandContext(ctx, "qpdf", "--show-npages", file.Name()).Output()
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(out)))
}

func (s service) upload(w http.ResponseWriter, r *http.Request, owner int64) {
	// A custom header requires a same-origin request or an explicitly allowed CORS preflight.
	if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
		http.Error(w, "Missing upload request header", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPDF+(1<<20))
	if err := r.ParseMultipartForm(maxPDF); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			http.Error(w, "PDF exceeds 10 MiB", 413)
		} else {
			http.Error(w, "Invalid upload", 400)
		}
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Choose a PDF", 400)
		return
	}
	defer file.Close()
	if header.Size > maxPDF {
		http.Error(w, "PDF exceeds 10 MiB", 413)
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		failure(w, err)
		return
	}
	name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	title := strings.TrimSpace(r.PostFormValue("title"))
	if title == "" {
		title = strings.TrimSpace(strings.TrimSuffix(name, filepath.Ext(name)))
	}
	if title == "" || utf8.RuneCountInString(title) > 255 || strings.ContainsRune(title, 0) {
		http.Error(w, "Use a title of 1–255 characters", 400)
		return
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		http.Error(w, "Choose a valid PDF", 400)
		return
	}
	pages, err := inspectPDF(r.Context(), data)
	if err != nil || pages < 1 {
		http.Error(w, "Choose a valid, unencrypted PDF", 400)
		return
	}
	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var id, fileID int64
	err = tx.QueryRow(ctx, "INSERT INTO documents(owner_id,title) VALUES($1,$2) RETURNING id", owner, title).Scan(&id)
	if err != nil {
		failure(w, err)
		return
	}
	hash := sha256.Sum256(data)
	err = tx.QueryRow(ctx, `INSERT INTO document_files(document_id,kind,storage_key,original_filename,size_bytes,page_count,sha256)
 VALUES($1,'original',$2,$3,$4,$5,$6) RETURNING id`, id, fmt.Sprintf("original/%s", rand.Text()), name, len(data), pages, hash[:]).Scan(&fileID)
	if err != nil {
		failure(w, err)
		return
	}
	if _, err = tx.Exec(ctx, "INSERT INTO document_file_contents(file_id,contents) VALUES($1,$2)", fileID, data); err != nil {
		failure(w, err)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}
