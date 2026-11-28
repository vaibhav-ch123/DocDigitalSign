package signing

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
)

func send(ctx context.Context, tx pgx.Tx, r *http.Request, owner int64) (any, error) {
	var v struct {
		Version          int64
		Subject, Message string
	}
	if err := read(r, &v); err != nil {
		return nil, err
	}
	v.Subject = strings.TrimSpace(v.Subject)
	if v.Subject == "" || len(v.Subject) > 200 || strings.ContainsAny(v.Subject, "\r\n") || len(v.Message) > 10000 {
		return nil, invalid("Enter a subject of up to 200 bytes and a message of up to 10000 bytes")
	}
	id := number(r, "id")
	var version int64
	var status string
	var valid bool
	err := tx.QueryRow(ctx, "SELECT editor_version,status,expires_at IS NULL OR expires_at>clock_timestamp() FROM documents WHERE id=$1 AND owner_id=$2 FOR UPDATE", id, owner).Scan(&version, &status, &valid)
	if err != nil {
		return nil, err
	}
	if version != v.Version || status != "draft" {
		return nil, problem{409, "Draft changed. Reopen it before sending."}
	}
	if !valid {
		return nil, invalid("Choose a future expiration before sending")
	}
	var count, missing int
	err = tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE NOT EXISTS(SELECT 1 FROM document_fields f WHERE f.recipient_id=r.id)) FROM recipients r WHERE document_id=$1`, id).Scan(&count, &missing)
	if err != nil {
		return nil, err
	}
	if count == 0 || missing > 0 {
		return nil, invalid("Assign at least one field to every recipient before sending")
	}
	_, err = tx.Exec(ctx, `UPDATE documents SET status='sent',sent_at=now(),email_subject=$2,email_message=$3 WHERE id=$1`, id, v.Subject, v.Message)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `WITH invited AS (UPDATE recipients SET status='sent' WHERE document_id=$1 RETURNING id) INSERT INTO invitation_deliveries(recipient_id) SELECT id FROM invited`, id)
	if err != nil {
		return nil, err
	}
	return nil, event(ctx, tx, id, nil, owner, "sent")
}
func lockActive(ctx context.Context, tx pgx.Tx, id, owner int64) error {
	var active bool
	err := tx.QueryRow(ctx, `SELECT status IN ('sent','viewed') AND (expires_at IS NULL OR expires_at>clock_timestamp()) FROM documents WHERE id=$1 AND owner_id=$2 FOR UPDATE`, id, owner).Scan(&active)
	if err == nil && !active {
		return closed
	}
	return err
}
func voidRequest(ctx context.Context, tx pgx.Tx, r *http.Request, owner int64) (any, error) {
	id := number(r, "id")
	if err := lockActive(ctx, tx, id, owner); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, "UPDATE documents SET status='voided' WHERE id=$1", id); err != nil {
		return nil, err
	}
	return nil, event(ctx, tx, id, nil, owner, "voided")
}
func resend(ctx context.Context, tx pgx.Tx, r *http.Request, owner int64) (any, error) {
	id, rid := number(r, "id"), number(r, "recipient")
	if err := lockActive(ctx, tx, id, owner); err != nil {
		return nil, err
	}
	tag, err := tx.Exec(ctx, `UPDATE invitation_deliveries SET state='queued',attempts=0,retry_at=now() WHERE recipient_id=$1 AND EXISTS(SELECT 1 FROM recipients WHERE id=$1 AND document_id=$2 AND status IN ('sent','viewed'))`, rid, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, pgx.ErrNoRows
	}
	if _, err = tx.Exec(ctx, "UPDATE signing_links SET revoked_at=now() WHERE recipient_id=$1 AND revoked_at IS NULL", rid); err != nil {
		return nil, err
	}
	return nil, event(ctx, tx, id, rid, owner, "invitation_requeued")
}
func progress(ctx context.Context, tx pgx.Tx, r *http.Request, owner int64) (any, error) {
	var data json.RawMessage
	err := tx.QueryRow(ctx, `SELECT json_build_object('title',d.title,'status',d.status,'expiresAt',expires_at,'finalizationRetryAt',d.finalization_retry_at,
 'recipients',coalesce((SELECT json_agg(json_build_object('id',r.id,'name',r.name,'email',r.email,'status',r.status,'delivery',q.state) ORDER BY r.id) FROM recipients r LEFT JOIN invitation_deliveries q ON q.recipient_id=r.id WHERE r.document_id=d.id),'[]'),
 'events',coalesce((SELECT json_agg(json_build_object('type',e.event_type,'recipient',r.name,'at',e.occurred_at) ORDER BY e.id DESC) FROM document_events e LEFT JOIN recipients r ON r.id=e.recipient_id WHERE e.document_id=d.id),'[]'))
 FROM documents d WHERE d.id=$1 AND d.owner_id=$2`, number(r, "id"), owner).Scan(&data)
	return data, err
}
