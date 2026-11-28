package signing

import (
	"bytes"
	"context"
	"encoding/base64"
	"github.com/jackc/pgx/v5"
	"image"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

type assignment struct {
	ID       int64
	Type     string
	Required bool
}
type answer struct {
	Text, Method, Image string
	Checked             *bool
}
type values struct {
	text, method, key *string
	checked           *bool
	png               []byte
}

func normalizeImage(encoded string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) > 1<<20 {
		return nil, invalid("Choose a PNG or JPEG under 1 MiB")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 4000000 {
		return nil, invalid("Choose a valid image of up to four megapixels")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, invalid("Invalid signature image")
	}
	var out bytes.Buffer
	err = png.Encode(&out, img)
	return out.Bytes(), err
}
func validate(f assignment, a answer) (values, error) {
	var v values
	a.Text = strings.TrimSpace(a.Text)
	switch f.Type {
	case "checkbox":
		if a.Text != "" || a.Method != "" || a.Image != "" {
			return v, invalid("Invalid checkbox value")
		}
		if f.Required && (a.Checked == nil || !*a.Checked) {
			return v, invalid("Check every required checkbox")
		}
		v.checked = a.Checked
		return v, nil
	case "signature", "initials":
		if a.Checked != nil {
			return v, invalid("Invalid signature value")
		}
		if a.Method == "drawn" || a.Method == "uploaded" {
			if a.Text != "" {
				return v, invalid("Choose one signature method")
			}
			if a.Image == "" && !f.Required {
				return v, nil
			}
			img, err := normalizeImage(a.Image)
			if err != nil {
				return v, err
			}
			key := token()
			v.key, v.png, v.method = &key, img, &a.Method
			return v, nil
		}
		if a.Image != "" || (a.Method != "" && a.Method != "typed") || (a.Text != "" && a.Method != "typed") {
			return v, invalid("Choose a signature method")
		}
		if a.Text != "" {
			v.method = &a.Method
		}
	default:
		if a.Method != "" || a.Image != "" || a.Checked != nil {
			return v, invalid("Invalid field value")
		}
	}
	if a.Text == "" {
		if f.Required {
			return v, invalid("Fill in every required field")
		}
		return v, nil
	}
	if len(a.Text) > 4000 {
		return v, invalid("Field value is too long")
	}
	if f.Type == "email" {
		addr, err := mail.ParseAddress(a.Text)
		if err != nil || addr.Address != a.Text {
			return v, invalid("Enter a valid email")
		}
	}
	if f.Type == "date" {
		if _, err := time.Parse("2006-01-02", a.Text); err != nil {
			return v, invalid("Enter a valid date")
		}
	}
	v.text = &a.Text
	return v, nil
}
func submit(ctx context.Context, tx pgx.Tx, r *http.Request, _ int64) (any, error) {
	a, err := session(ctx, tx, r, true, true)
	if err != nil {
		return nil, err
	}
	if a.recipientStatus == "signed" {
		return nil, nil
	}
	var body struct {
		Answers map[int64]answer
		Consent bool
	}
	if err = read(r, &body); err != nil {
		return nil, err
	}
	if !body.Consent {
		return nil, invalid("Confirm your intent to sign")
	}
	rows, err := tx.Query(ctx, "SELECT id,field_type,required FROM document_fields WHERE recipient_id=$1", a.rid)
	if err != nil {
		return nil, err
	}
	fields, err := pgx.CollectRows(rows, pgx.RowToStructByPos[assignment])
	if err != nil {
		return nil, err
	}
	for _, f := range fields {
		v, err := validate(f, body.Answers[f.ID])
		if err != nil {
			return nil, err
		}
		delete(body.Answers, f.ID)
		if v.key != nil {
			if _, err = tx.Exec(ctx, "INSERT INTO signature_images(storage_key,png) VALUES($1,$2)", v.key, v.png); err != nil {
				return nil, err
			}
		}
		if v.text != nil || v.key != nil || v.checked != nil {
			_, err = tx.Exec(ctx, `UPDATE document_fields SET text_value=$2,checked_value=$3,signature_method=$4,signature_storage_key=$5,submitted_at=now() WHERE id=$1`, f.ID, v.text, v.checked, v.method, v.key)
			if err != nil {
				return nil, err
			}
		}
	}
	if len(body.Answers) > 0 {
		return nil, invalid("Unexpected field assignment")
	}
	if _, err = tx.Exec(ctx, "UPDATE recipients SET status='signed',signed_at=now() WHERE id=$1", a.rid); err != nil {
		return nil, err
	}
	if err = event(ctx, tx, a.doc, a.rid, nil, "recipient_signed"); err != nil {
		return nil, err
	}
	tag, err := tx.Exec(ctx, `UPDATE documents SET status='signed' WHERE id=$1 AND NOT EXISTS(SELECT 1 FROM recipients WHERE document_id=$1 AND status<>'signed')`, a.doc)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() > 0 {
		err = event(ctx, tx, a.doc, nil, nil, "signed")
	}
	return nil, err
}
