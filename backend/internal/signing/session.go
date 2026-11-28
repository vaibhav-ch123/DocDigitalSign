package signing

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type access struct {
	doc, rid         int64
	verified, active bool
	recipientStatus  string
}

func lockDocument(ctx context.Context, tx pgx.Tx, id int64) error {
	var found int64
	return tx.QueryRow(ctx, "SELECT id FROM documents WHERE id=$1 FOR UPDATE", id).Scan(&found)
}
func openLink(ctx context.Context, tx pgx.Tx, r *http.Request, _ int64) (any, error) {
	var v struct{ Token string }
	if err := read(r, &v); err != nil {
		return nil, err
	}
	var doc, link int64
	var to string
	var cooldown bool
	err := tx.QueryRow(ctx, `SELECT r.document_id FROM signing_links l JOIN recipients r ON r.id=l.recipient_id WHERE l.token_hash=$1`, hash(v.Token)).Scan(&doc)
	if err != nil {
		return nil, err
	}
	if err = lockDocument(ctx, tx, doc); err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `SELECT l.id,r.email,coalesce(l.last_challenge_at>now()-interval '1 minute',false) FROM signing_links l JOIN recipients r ON r.id=l.recipient_id JOIN documents d ON d.id=r.document_id
 WHERE l.token_hash=$1 AND l.revoked_at IS NULL AND l.expires_at>clock_timestamp() AND r.status IN ('sent','viewed') AND d.status IN ('sent','viewed') AND (d.expires_at IS NULL OR d.expires_at>clock_timestamp())`, hash(v.Token)).Scan(&link, &to, &cooldown)
	if err != nil {
		return nil, err
	}
	if cooldown {
		return nil, problem{429, "Wait one minute before requesting another code."}
	}
	raw := token()
	var sid int64
	err = tx.QueryRow(ctx, `INSERT INTO signing_sessions(signing_link_id,session_token_hash,expires_at) SELECT id,$2,least(expires_at,now()+interval '30 minutes') FROM signing_links WHERE id=$1 RETURNING id`, link, hash(raw)).Scan(&sid)
	if err != nil {
		return nil, err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return nil, err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	if _, err = tx.Exec(ctx, `INSERT INTO signing_email_codes(session_id,code_digest,expires_at) VALUES($1,$2,now()+interval '10 minutes')`, sid, codeHash(raw, code)); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, "UPDATE signing_links SET last_challenge_at=now() WHERE id=$1", link); err != nil {
		return nil, err
	}
	if err = email(to, "Your signing verification code", "Your verification code is "+code+". It expires in 10 minutes."); err != nil {
		return nil, err
	}
	return challenge{sid, &http.Cookie{Name: "signer_session", Value: raw, Path: "/api/signing/" + strconv.FormatInt(sid, 10), MaxAge: 1800, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: strings.HasPrefix(os.Getenv("PUBLIC_URL"), "https://")}}, nil
}
func codeHash(raw, code string) []byte {
	m := hmac.New(sha256.New, []byte(raw))
	m.Write([]byte(code))
	return m.Sum(nil)
}
func session(ctx context.Context, tx pgx.Tx, r *http.Request, needsVerified, allowSubmitted bool) (access, error) {
	var a access
	c, err := r.Cookie("signer_session")
	if err != nil {
		return a, problem{401, "Open your invitation to start a signing session."}
	}
	id := number(r, "id")
	err = tx.QueryRow(ctx, `SELECT r.document_id FROM signing_sessions s JOIN signing_links l ON l.id=s.signing_link_id JOIN recipients r ON r.id=l.recipient_id WHERE s.id=$1 AND s.session_token_hash=$2`, id, hash(c.Value)).Scan(&a.doc)
	if err != nil {
		return a, err
	}
	if err = lockDocument(ctx, tx, a.doc); err != nil {
		return a, err
	}
	err = tx.QueryRow(ctx, `SELECT r.id,r.status,s.email_verified_at IS NOT NULL,d.status IN ('sent','viewed') AND (d.expires_at IS NULL OR d.expires_at>clock_timestamp())
 FROM signing_sessions s JOIN signing_links l ON l.id=s.signing_link_id JOIN recipients r ON r.id=l.recipient_id JOIN documents d ON d.id=r.document_id
 WHERE s.id=$1 AND s.expires_at>clock_timestamp() AND l.expires_at>clock_timestamp() AND l.revoked_at IS NULL`, id).Scan(&a.rid, &a.recipientStatus, &a.verified, &a.active)
	if err != nil {
		return a, err
	}
	if needsVerified && !a.verified {
		return a, problem{403, "Verify your email code first."}
	}
	if allowSubmitted && a.verified && a.recipientStatus == "signed" {
		return a, nil
	}
	if !a.active || (a.recipientStatus != "sent" && a.recipientStatus != "viewed") {
		return a, closed
	}
	return a, nil
}
func verify(ctx context.Context, tx pgx.Tx, r *http.Request, _ int64) (any, error) {
	a, err := session(ctx, tx, r, false, false)
	if err != nil {
		return nil, err
	}
	if a.verified {
		return nil, nil
	}
	var v struct{ Code string }
	if err = read(r, &v); err != nil {
		return nil, err
	}
	sid := number(r, "id")
	var digest []byte
	err = tx.QueryRow(ctx, `UPDATE signing_email_codes SET attempt_count=attempt_count+1 WHERE session_id=$1 AND expires_at>clock_timestamp() AND used_at IS NULL AND attempt_count<5 RETURNING code_digest`, sid).Scan(&digest)
	if err == pgx.ErrNoRows {
		return nil, invalid("Code expired or attempts exhausted. Reopen the invitation for a new code.")
	}
	if err != nil {
		return nil, err
	}
	c, _ := r.Cookie("signer_session")
	if !hmac.Equal(digest, codeHash(c.Value, v.Code)) {
		return problem{400, "Incorrect verification code."}, nil
	}
	if _, err = tx.Exec(ctx, "UPDATE signing_email_codes SET used_at=now() WHERE session_id=$1", sid); err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, "UPDATE signing_sessions SET email_verified_at=now() WHERE id=$1", sid)
	return nil, err
}
func review(ctx context.Context, tx pgx.Tx, r *http.Request, _ int64) (any, error) {
	a, err := session(ctx, tx, r, true, false)
	if err != nil {
		return nil, err
	}
	if a.recipientStatus == "sent" {
		if _, err = tx.Exec(ctx, "UPDATE recipients SET status='viewed',first_viewed_at=now() WHERE id=$1", a.rid); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, "UPDATE documents SET status='viewed' WHERE id=$1", a.doc); err != nil {
			return nil, err
		}
		if err = event(ctx, tx, a.doc, a.rid, nil, "viewed"); err != nil {
			return nil, err
		}
	}
	var data json.RawMessage
	err = tx.QueryRow(ctx, `SELECT json_build_object('title',d.title,'pages',pdf.page_count,'name',r.name,'email',r.email,'fields',(SELECT json_agg(json_build_object('id',id,'type',field_type,'page',page_number,'x',x,'y',y,'width',width,'height',height,'required',required) ORDER BY page_number,y,x,id) FROM document_fields WHERE recipient_id=r.id))
 FROM recipients r JOIN documents d ON d.id=r.document_id JOIN document_files pdf ON pdf.document_id=d.id AND pdf.kind='original' WHERE r.id=$1`, a.rid).Scan(&data)
	return data, err
}
func pdf(ctx context.Context, tx pgx.Tx, r *http.Request, _ int64) (any, error) {
	a, err := session(ctx, tx, r, true, false)
	if err != nil {
		return nil, err
	}
	var content, digest []byte
	err = tx.QueryRow(ctx, `SELECT b.contents,f.sha256 FROM document_files f JOIN document_file_contents b ON b.file_id=f.id WHERE f.document_id=$1 AND f.kind='original'`, a.doc).Scan(&content, &digest)
	if err != nil {
		return nil, err
	}
	actual := sha256.Sum256(content)
	if !bytes.Equal(actual[:], digest) {
		return nil, problem{500, "Document integrity check failed"}
	}
	return pdfData(content), nil
}
func decline(ctx context.Context, tx pgx.Tx, r *http.Request, _ int64) (any, error) {
	a, err := session(ctx, tx, r, true, false)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, "UPDATE recipients SET status='declined',declined_at=now() WHERE id=$1", a.rid); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, "UPDATE documents SET status='declined' WHERE id=$1", a.doc); err != nil {
		return nil, err
	}
	return nil, event(ctx, tx, a.doc, a.rid, nil, "declined")
}
