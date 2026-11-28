package completion

import (
	"bytes"
	"context"
	"docdigitalsign/internal/pdfmodel"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func render(ctx context.Context, original []byte, fields []pdfmodel.Field) ([]byte, error) {
	dir, err := os.MkdirTemp("", "docsign-final-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	source, target := filepath.Join(dir, "original.pdf"), filepath.Join(dir, "completed.pdf")
	if err = os.WriteFile(source, original, 0600); err != nil {
		return nil, err
	}
	input, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "renderpdf", source, target)
	cmd.Stdin = bytes.NewReader(input)
	if err = cmd.Run(); err != nil {
		return nil, fmt.Errorf("render PDF: %w", err)
	}
	if err = exec.CommandContext(ctx, "qpdf", "--check", target).Run(); err != nil {
		return nil, fmt.Errorf("validate completed PDF: %w", err)
	}
	return os.ReadFile(target)
}
