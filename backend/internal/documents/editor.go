package documents

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type placement struct {
	Type     string  `json:"type"`
	Page     int     `json:"page"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
	Required bool    `json:"required"`
}
type signer struct {
	Name   string      `json:"name"`
	Email  string      `json:"email"`
	Fields []placement `json:"fields"`
}
type draftLayout struct {
	Version    int64      `json:"version"`
	ExpiresAt  *time.Time `json:"expiresAt"`
	Recipients []signer   `json:"recipients"`
}

// A single statement reads the document and its entire layout at one revision.
func (s service) readEditor(w http.ResponseWriter, r *http.Request, owner int64) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var data []byte
	err = s.db.QueryRow(r.Context(), `SELECT json_build_object('title',d.title,'pages',pdf.page_count,'status',d.status,
 'expiresAt',d.expires_at,'version',d.editor_version,'recipients',COALESCE((
 SELECT json_agg(json_build_object('name',r.name,'email',r.email,'fields',COALESCE((
 SELECT json_agg(json_build_object('type',f.field_type,'page',f.page_number,'x',f.x,'y',f.y,'width',f.width,'height',f.height,'required',f.required) ORDER BY f.id)
 FROM document_fields f WHERE f.recipient_id=r.id AND f.document_id=d.id),'[]'::json)) ORDER BY r.id)
 FROM recipients r WHERE r.document_id=d.id),'[]'::json))
 FROM documents d JOIN document_files pdf ON pdf.document_id=d.id AND pdf.kind='original'
 WHERE d.id=$1 AND d.owner_id=$2`, id, owner).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (layout *draftLayout) validate(pages int) string {
	if layout.Recipients == nil {
		return "Recipients must be a list"
	}
	if layout.ExpiresAt != nil && !layout.ExpiresAt.After(time.Now()) {
		return "Choose a future expiration"
	}
	emails := map[string]bool{}
	for i := range layout.Recipients {
		signer := &layout.Recipients[i]
		signer.Name = strings.TrimSpace(signer.Name)
		signer.Email = strings.TrimSpace(signer.Email)
		address, err := mail.ParseAddress(signer.Email)
		if signer.Name == "" || err != nil || address.Address != signer.Email {
			return "Each recipient needs a name and valid email"
		}
		key := strings.ToLower(signer.Email)
		if emails[key] {
			return "Use a distinct email for each recipient"
		}
		emails[key] = true
		for _, field := range signer.Fields {
			switch field.Type {
			case "signature", "initials", "name", "date", "email", "text", "checkbox":
			default:
				return "Unknown field type"
			}
			if field.Page < 1 || field.Page > pages || field.X < 0 || field.Y < 0 || field.Width <= 0 || field.Height <= 0 || field.X+field.Width > 1 || field.Y+field.Height > 1 {
				return "Fields must fit inside an existing PDF page"
			}
		}
	}
	return ""
}

func (s service) saveEditor(w http.ResponseWriter, r *http.Request, owner int64) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var layout draftLayout
	if err = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&layout); err != nil {
		http.Error(w, "Invalid draft layout", 400)
		return
	}
	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var status string
	var version int64
	var pages int
	err = tx.QueryRow(ctx, `SELECT d.status,d.editor_version,f.page_count FROM documents d
 JOIN document_files f ON f.document_id=d.id AND f.kind='original' WHERE d.id=$1 AND d.owner_id=$2 FOR UPDATE OF d`, id, owner).Scan(&status, &version, &pages)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	if status != "draft" {
		http.Error(w, "Only drafts can be edited", 409)
		return
	}
	if version != layout.Version {
		http.Error(w, "This draft changed. Reload before saving again.", 409)
		return
	}
	if msg := layout.validate(pages); msg != "" {
		http.Error(w, msg, 400)
		return
	}
	if _, err = tx.Exec(ctx, "DELETE FROM document_fields WHERE document_id=$1", id); err != nil {
		failure(w, err)
		return
	}
	if _, err = tx.Exec(ctx, "DELETE FROM recipients WHERE document_id=$1", id); err != nil {
		failure(w, err)
		return
	}
	for _, recipient := range layout.Recipients {
		var recipientID int64
		err = tx.QueryRow(ctx, "INSERT INTO recipients(document_id,name,email) VALUES($1,$2,$3) RETURNING id", id, recipient.Name, recipient.Email).Scan(&recipientID)
		if err != nil {
			failure(w, err)
			return
		}
		for _, f := range recipient.Fields {
			_, err = tx.Exec(ctx, `INSERT INTO document_fields(document_id,recipient_id,field_type,page_number,x,y,width,height,required)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, id, recipientID, f.Type, f.Page, f.X, f.Y, f.Width, f.Height, f.Required)
			if err != nil {
				failure(w, err)
				return
			}
		}
	}
	_, err = tx.Exec(ctx, "UPDATE documents SET expires_at=$1,editor_version=editor_version+1 WHERE id=$2", layout.ExpiresAt, id)
	if err != nil {
		failure(w, err)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int64{"version": version + 1})
}
