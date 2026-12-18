package backups

import (
	"archive/tar"
	"context"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/gabrielpgava/newempire-server-control/internal/files"
)

const CaptureEnd = ".nesc-capture-complete"

// CreateCaptured publishes only after the source stream and its producer succeed.
func CreateCaptured(ctx context.Context, storage *os.Root, format Format, selection Selection, progress files.Progress, capture func(func(io.Reader) error) error) (Backup, error) {
	selection, err := selection.Normalize()
	if err != nil {
		return Backup{}, err
	}
	return createArchive(ctx, storage, format, selection, progress, func(visit captureEntry) error {
		return capture(func(r io.Reader) error {
			return readCapture(ctx, r, selection, visit)
		})
	})
}

func readCapture(ctx context.Context, r io.Reader, selection Selection, visit captureEntry) error {
	tr := tar.NewReader(r)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, err := tr.Next()
		if err != nil {
			if err == io.EOF {
				return io.ErrUnexpectedEOF
			}
			return err
		}
		if h.Name == CaptureEnd && h.Typeflag == tar.TypeReg && h.Size == 0 {
			_, err := tr.Next()
			if err == io.EOF {
				return nil
			}
			return errors.New("invalid end of backup capture")
		}
		if !safeCaptureEntry(h, selection) {
			return errors.New("invalid entry in backup capture")
		}
		if err := visit(h.Name, h.Size, h.Typeflag == tar.TypeDir, tr); err != nil {
			return err
		}
	}
}

func safeCaptureEntry(h *tar.Header, selection Selection) bool {
	if files.ValidatePath(h.Name) != nil || h.Name == "." || !selection.ArchiveEntry(h.Name) {
		return false
	}
	for _, part := range strings.Split(h.Name, "/") {
		if strings.HasPrefix(strings.ToLower(part), ".nesc-") {
			return false
		}
	}
	return h.Typeflag == tar.TypeReg || (h.Typeflag == tar.TypeDir && h.Size == 0)
}
