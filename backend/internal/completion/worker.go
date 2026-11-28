// Package completion turns signed requests into private, flattened PDF files.
package completion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"docdigitalsign/internal/pdfmodel"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Run(ctx context.Context, db *pgxpool.Pool) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := next(ctx, db); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				log.Printf("PDF completion: %v", err)
			}
		}
	}
}

func next(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id int64
	err = tx.QueryRow(ctx, `SELECT id FROM documents WHERE status='signed' AND (finalization_retry_at IS NULL OR finalization_retry_at<=now()) ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id)
	if err != nil {
		return err
	}
	// Keep the claim while rolling back any partially written file or history.
	err = pgx.BeginFunc(ctx, tx, func(work pgx.Tx) error {
		return finalize(ctx, work, id)
	})
	if err != nil {
		cause := err
		if _, err = tx.Exec(ctx, "UPDATE documents SET finalization_retry_at=now()+interval '1 minute' WHERE id=$1", id); err != nil {
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
		return fmt.Errorf("document %d will retry: %w", id, cause)
	}
	return tx.Commit(ctx)
}

func finalize(ctx context.Context, tx pgx.Tx, id int64) error {
	var original, digest []byte
	var filename string
	var pages int
	err := tx.QueryRow(ctx, `SELECT b.contents,f.sha256,f.original_filename,f.page_count FROM document_files f JOIN document_file_contents b ON b.file_id=f.id WHERE document_id=$1 AND kind='original'`, id).Scan(&original, &digest, &filename, &pages)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT f.page_number,f.x,f.y,f.width,f.height,f.field_type,f.text_value,f.checked_value,i.png FROM document_fields f LEFT JOIN signature_images i ON i.storage_key=f.signature_storage_key WHERE document_id=$1 AND submitted_at IS NOT NULL ORDER BY page_number,f.id`, id)
	if err != nil {
		return err
	}
	fields, err := pgx.CollectRows(rows, pgx.RowToStructByPos[pdfmodel.Field])
	if err != nil {
		return err
	}
	actual := sha256.Sum256(original)
	if !bytes.Equal(actual[:], digest) {
		return errors.New("original SHA-256 mismatch")
	}
	renderCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	final, err := render(renderCtx, original, fields)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(final)
	name := strings.TrimSuffix(filename, filepath.Ext(filename)) + "-signed.pdf"
	var fileID int64
	err = tx.QueryRow(ctx, `INSERT INTO document_files(document_id,kind,storage_key,original_filename,size_bytes,page_count,sha256) VALUES($1,'completed',$2,$3,$4,$5,$6) RETURNING id`, id, fmt.Sprintf("completed/%d", id), name, len(final), pages, sum[:]).Scan(&fileID)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO document_file_contents(file_id,contents) VALUES($1,$2)", fileID, final); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "UPDATE documents SET status='completed',completed_at=now(),finalization_retry_at=NULL WHERE id=$1", id); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO document_events(document_id,event_type) VALUES($1,'completed')", id); err != nil {
		return err
	}
	return nil
}
