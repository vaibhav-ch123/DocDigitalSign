package signing

import (
	"context"
	"docdigitalsign/internal/mailer"
	"errors"
	"github.com/jackc/pgx/v5"
	"log"
	"mime"
	"os"
	"strings"
	"time"
)

func email(to, subject, body string) error {
	return mailer.Send(to, "From: DocDigitalSign <accounts@docdigitalsign.test>\r\nTo: "+to+"\r\nSubject: "+mime.QEncoding.Encode("utf-8", subject)+"\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n"+body+"\r\n")
}
func (s service) work(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, err := s.db.Exec(ctx, `WITH expired AS (UPDATE documents SET status='expired' WHERE status IN ('sent','viewed') AND expires_at<=now() RETURNING id) INSERT INTO document_events(document_id,event_type) SELECT id,'expired' FROM expired`)
			if err == nil {
				err = s.deliver(ctx)
			}
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				log.Printf("signing delivery worker: %T", err)
			}
		}
	}
}

// Lock the document first, like resend and submit. Only the hash of a delivered link is retained.
func (s service) deliver(ctx context.Context) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var rid, doc int64
	var to, subject, message string
	err = tx.QueryRow(ctx, `SELECT r.id,d.id,r.email,d.email_subject,d.email_message FROM invitation_deliveries q JOIN recipients r ON r.id=q.recipient_id JOIN documents d ON d.id=r.document_id
 WHERE q.state IN ('queued','failed') AND q.attempts<5 AND q.retry_at<=now() AND r.status IN ('sent','viewed') AND d.status IN ('sent','viewed') AND (d.expires_at IS NULL OR d.expires_at>clock_timestamp()) ORDER BY q.retry_at,r.id LIMIT 1 FOR UPDATE OF d,q SKIP LOCKED`).Scan(&rid, &doc, &to, &subject, &message)
	if err != nil {
		return err
	}
	raw := token()
	_, err = tx.Exec(ctx, `INSERT INTO signing_links(recipient_id,token_hash,expires_at) SELECT $1,$2,least(coalesce(expires_at,now()+interval '7 days'),now()+interval '7 days') FROM documents WHERE id=$3`, rid, hash(raw), doc)
	if err != nil {
		return err
	}
	if err = email(to, subject, message+"\r\n\r\nReview and sign: "+strings.TrimRight(os.Getenv("PUBLIC_URL"), "/")+"/sign#"+raw); err != nil {
		if _, err = tx.Exec(ctx, "DELETE FROM signing_links WHERE token_hash=$1", hash(raw)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE invitation_deliveries SET state='failed',attempts=attempts+1,retry_at=now()+(attempts+1)*interval '30 seconds' WHERE recipient_id=$1`, rid)
	} else {
		_, err = tx.Exec(ctx, "UPDATE invitation_deliveries SET state='delivered' WHERE recipient_id=$1", rid)
		if err == nil {
			err = event(ctx, tx, doc, rid, nil, "invitation_delivered")
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
