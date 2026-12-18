// Package backups stores verified archives outside managed instance trees.
package backups

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/importer"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/klauspost/compress/zstd"
	"golang.org/x/sys/unix"
)

type Format string

const (
	ZIP     Format = "zip"
	TARZSTD Format = "tar.zst"
)

const manifestLimit = 32 << 20

type Manifest struct {
	Version   int              `json:"version"`
	ID        string           `json:"id"`
	CreatedAt time.Time        `json:"created_at"`
	Bytes     int64            `json:"bytes"`
	Selection Selection        `json:"selection,omitempty"`
	Entries   []importer.Entry `json:"entries"`
}

type Selection struct {
	Include []string `json:"include,omitempty"`
	Exclude []string `json:"exclude,omitempty"`
}

func (s Selection) Selective() bool {
	return len(s.Include) > 0 || len(s.Exclude) > 0
}

func (s Selection) Normalize() (Selection, error) {
	return normalizeSelection(s)
}

func normalizeSelection(selection Selection) (Selection, error) {
	if len(selection.Include)+len(selection.Exclude) > 256 {
		return Selection{}, errors.New("backup selection may contain at most 256 paths")
	}
	totalPathBytes := 0
	normalize := func(paths []string) ([]string, error) {
		seen := make(map[string]bool, len(paths))
		out := append([]string(nil), paths...)
		for _, name := range out {
			totalPathBytes += len(name)
			if totalPathBytes > 64<<10 {
				return nil, errors.New("backup selection paths exceed the 64 KiB total limit")
			}
			if files.ValidatePath(name) != nil || name == "." || path.Clean(name) != name {
				return nil, fmt.Errorf("unsafe backup selection path %q", name)
			}
			for _, part := range strings.Split(name, "/") {
				if strings.HasPrefix(strings.ToLower(part), ".nesc-") {
					return nil, errors.New("backup selection cannot include reserved internal paths")
				}
			}
			if seen[name] {
				return nil, fmt.Errorf("backup selection repeats path %q", name)
			}
			seen[name] = true
		}
		sort.Strings(out)
		return out, nil
	}
	var err error
	selection.Include, err = normalize(selection.Include)
	if err != nil {
		return Selection{}, err
	}
	selection.Exclude, err = normalize(selection.Exclude)
	if err != nil {
		return Selection{}, err
	}
	for _, included := range selection.Include {
		for _, excluded := range selection.Exclude {
			if included == excluded || strings.HasPrefix(included, excluded+"/") {
				return Selection{}, fmt.Errorf("backup selection excludes included path %q", included)
			}
		}
	}
	return selection, nil
}

func within(name, root string) bool {
	return name == root || strings.HasPrefix(name, root+"/")
}

func (s Selection) Covers(name string) bool {
	if withinAny(name, s.Exclude) {
		return false
	}
	if len(s.Include) == 0 {
		return true
	}
	for _, root := range s.Include {
		if within(name, root) {
			return true
		}
	}
	return false
}

func (s Selection) ArchiveEntry(name string) bool {
	if s.Covers(name) {
		return true
	}
	for _, root := range s.Include {
		if strings.HasPrefix(root, name+"/") {
			return true
		}
	}
	return false
}

func withinAny(name string, roots []string) bool {
	for _, root := range roots {
		if within(name, root) {
			return true
		}
	}
	return false
}

type Backup struct {
	ID             string    `json:"id"`
	Format         Format    `json:"format"`
	CreatedAt      time.Time `json:"created_at"`
	Bytes          int64     `json:"bytes"`
	ArchiveSHA256  string    `json:"archive_sha256"`
	ManifestSHA256 string    `json:"manifest_sha256"`
}

func extension(format Format) (string, error) {
	switch format {
	case ZIP:
		return ".zip", nil
	case TARZSTD:
		return ".tar.zst", nil
	default:
		return "", errors.New("unsupported backup format")
	}
}

// Create requires a stopped instance, or an externally coordinated consistent
// snapshot. It never claims that a running directory scan is an online backup.
func Create(ctx context.Context, source, storage *os.Root, format Format, progress files.Progress) (Backup, error) {
	return CreateSelected(ctx, source, storage, format, Selection{}, progress)
}

// CreateSelected stores only the selected paths and their required parent directories.
func CreateSelected(ctx context.Context, source, storage *os.Root, format Format, selection Selection, progress files.Progress) (Backup, error) {
	if err := files.DisjointRoots(source, storage); err != nil {
		return Backup{}, err
	}
	selection, err := normalizeSelection(selection)
	if err != nil {
		return Backup{}, err
	}
	for _, name := range selection.Include {
		if _, err := files.Check(source, name); err != nil {
			return Backup{}, fmt.Errorf("included backup path %q is missing or unsafe: %w", name, err)
		}
	}
	return createArchive(ctx, storage, format, selection, progress, func(visit captureEntry) error {
		return files.Walk(ctx, source, ".", func(name string, info fs.FileInfo) error {
			if name == "." || !selection.ArchiveEntry(name) {
				return nil
			}
			if info.IsDir() {
				return visit(name, 0, true, nil)
			}
			in, err := files.OpenRegular(source, name)
			if err != nil {
				return err
			}
			err = visit(name, info.Size(), false, in)
			after, statErr := in.Stat()
			if err = errors.Join(err, statErr, in.Close()); err != nil {
				return err
			}
			if after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
				return errors.New("source file changed during backup")
			}
			return nil
		})
	})
}

type captureEntry func(name string, size int64, directory bool, data io.Reader) error

func createArchive(ctx context.Context, storage *os.Root, format Format, selection Selection, progress files.Progress, walk func(captureEntry) error) (Backup, error) {
	ext, err := extension(format)
	if err != nil {
		return Backup{}, err
	}
	b := Backup{ID: model.NewID(), Format: format, CreatedAt: time.Now().UTC()}
	tmp := ".nesc-backup-" + b.ID
	f, err := storage.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return Backup{}, err
	}
	defer storage.Remove(tmp)
	hash := sha256.New()
	out := &archiveLimit{out: io.MultiWriter(f, hash), remaining: 32 << 30}
	var completed int64
	report := func(n int64) {
		if progress != nil {
			progress(completed + n)
		}
	}
	var add func(string, int64, bool, io.Reader) error
	var closeArchive func() error
	if format == ZIP {
		zw := zip.NewWriter(out)
		add = func(name string, size int64, dir bool, src io.Reader) error {
			h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: b.CreatedAt}
			h.SetMode(0600)
			if dir {
				h.Name += "/"
				h.SetMode(os.ModeDir | 0700)
			}
			w, err := zw.CreateHeader(h)
			if err != nil || dir {
				return err
			}
			n, err := files.Copy(ctx, w, src, size, report)
			completed += n
			if err == nil && n != size {
				err = errors.New("source file changed during backup")
			}
			return err
		}
		closeArchive = zw.Close
	} else {
		zw, err := zstd.NewWriter(out, zstd.WithEncoderConcurrency(1), zstd.WithWindowSize(1<<20))
		if err != nil {
			f.Close()
			return Backup{}, err
		}
		tw := tar.NewWriter(zw)
		add = func(name string, size int64, dir bool, src io.Reader) error {
			h := &tar.Header{Name: name, Size: size, Mode: 0600, Typeflag: tar.TypeReg, ModTime: b.CreatedAt}
			if dir {
				h.Name += "/"
				h.Typeflag, h.Mode = tar.TypeDir, 0700
			}
			if err := tw.WriteHeader(h); err != nil || dir {
				return err
			}
			n, err := files.Copy(ctx, tw, src, size, report)
			completed += n
			if err == nil && n != size {
				err = errors.New("source file changed during backup")
			}
			return err
		}
		closeArchive = func() error { return errors.Join(tw.Close(), zw.Close()) }
	}
	m := Manifest{Version: 1, ID: b.ID, CreatedAt: b.CreatedAt, Selection: selection, Entries: []importer.Entry{}}
	included := make(map[string]bool, len(selection.Include))
	err = add("data", 0, true, nil)
	if err == nil {
		err = walk(func(name string, size int64, directory bool, src io.Reader) error {
			if selection.Covers(name) {
				included[name] = true
			}
			if len(m.Entries) >= 99998 || size < 0 || size > 32<<30 || (!directory && size > (128<<30)-m.Bytes) {
				return files.ErrTooLarge
			}
			e := importer.Entry{Path: name, Directory: directory}
			if directory {
				if err := add("data/"+name, 0, true, nil); err != nil {
					return err
				}
			} else {
				h := sha256.New()
				if err := add("data/"+name, size, false, io.TeeReader(src, h)); err != nil {
					return err
				}
				e.Size, e.SHA256 = size, hex.EncodeToString(h.Sum(nil))
				m.Bytes += size
			}
			m.Entries = append(m.Entries, e)
			return nil
		})
	}
	if err == nil {
		for _, name := range selection.Include {
			if !included[name] {
				err = fmt.Errorf("included backup path %q was not captured", name)
				break
			}
		}
	}
	var raw []byte
	if err == nil {
		raw, err = json.Marshal(m)
	}
	if err == nil && len(raw) > manifestLimit {
		err = files.ErrTooLarge
	}
	if err == nil {
		err = add("manifest.json", int64(len(raw)), false, bytes.NewReader(raw))
	}
	err = errors.Join(err, closeArchive())
	if err == nil {
		err = f.Sync()
	}
	info, statErr := f.Stat()
	err = errors.Join(err, statErr, f.Close())
	if err != nil {
		return Backup{}, err
	}
	if info.Size() > 32<<30 {
		return Backup{}, files.ErrTooLarge
	}
	if err = ctx.Err(); err != nil {
		return Backup{}, err
	}
	b.Bytes, b.ArchiveSHA256 = info.Size(), hex.EncodeToString(hash.Sum(nil))
	mhash := sha256.Sum256(raw)
	b.ManifestSHA256 = hex.EncodeToString(mhash[:])
	archive, err := storage.OpenFile(tmp, os.O_RDONLY|unix.O_NOFOLLOW, 0)
	if err != nil {
		return Backup{}, err
	}
	_, verifyErr := verifyArchive(ctx, archive, b, nil)
	err = errors.Join(verifyErr, archive.Close())
	if err != nil {
		return Backup{}, fmt.Errorf("backup verification failed: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return Backup{}, err
	}
	if err = files.RenameNoReplace(storage, tmp, b.ID+ext); err != nil {
		return Backup{}, err
	}
	if err = writeJSON(storage, b.ID+".json", b); err != nil {
		return Backup{}, fmt.Errorf("archive retained as %s%s without a complete catalog entry: %w", b.ID, ext, err)
	}
	return b, nil
}

type archiveLimit struct {
	out       io.Writer
	remaining int64
}

func (w *archiveLimit) Write(p []byte) (int, error) {
	if int64(len(p)) > w.remaining {
		return 0, files.ErrTooLarge
	}
	n, err := w.out.Write(p)
	w.remaining -= int64(n)
	return n, err
}

func writeJSON(root *os.Root, name string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	tmp := ".nesc-json-" + model.NewID()
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	_, err = f.Write(raw)
	if err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	if err = files.RenameNoReplace(root, tmp, name); err != nil {
		return err
	}
	return syncRoot(root)
}

func syncRoot(root *os.Root) error {
	f, err := root.OpenFile(".", os.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

func decodeJSON(r io.Reader, maxBytes int64, out any) error {
	raw, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return err
	}
	if int64(len(raw)) > maxBytes {
		return files.ErrTooLarge
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err = d.Decode(out); err != nil {
		return err
	}
	if err = d.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after JSON object")
	}
	return nil
}

func metadata(root *os.Root, id string) (Backup, error) {
	if !model.ValidID(id) {
		return Backup{}, files.ErrUnsafePath
	}
	f, err := files.OpenRegular(root, id+".json")
	if err != nil {
		return Backup{}, err
	}
	defer f.Close()
	var b Backup
	if err = decodeJSON(f, 4096, &b); err != nil {
		return Backup{}, err
	}
	_, err = extension(b.Format)
	if err != nil || b.ID != id || b.Bytes <= 0 || !digest(b.ArchiveSHA256) || !digest(b.ManifestSHA256) || b.CreatedAt.IsZero() {
		return Backup{}, errors.New("invalid backup catalog entry")
	}
	return b, nil
}

func digest(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == sha256.Size && s == strings.ToLower(s)
}

func List(ctx context.Context, root *os.Root) ([]Backup, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	result := []Backup{}
	for {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		names, readErr := dir.Readdirnames(256)
		for _, name := range names {
			id := strings.TrimSuffix(name, ".json")
			if name == id || !model.ValidID(id) {
				continue
			}
			b, err := metadata(root, id)
			if err != nil {
				return nil, err
			}
			result = append(result, b)
			if len(result) > 100000 {
				return nil, files.ErrTooLarge
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	return result, nil
}

// Open returns a seekable file suitable for http.ServeContent and range requests.
func Open(root *os.Root, id string) (*os.File, Backup, error) {
	b, err := metadata(root, id)
	if err != nil {
		return nil, Backup{}, err
	}
	ext, _ := extension(b.Format)
	f, err := files.OpenRegular(root, id+ext)
	if err != nil {
		return nil, Backup{}, err
	}
	info, err := f.Stat()
	if err != nil || info.Size() != b.Bytes {
		f.Close()
		return nil, Backup{}, errors.New("backup archive size differs from catalog")
	}
	return f, b, nil
}

func Verify(ctx context.Context, root *os.Root, id string, progress files.Progress) (Manifest, error) {
	f, b, err := Open(root, id)
	if err != nil {
		return Manifest{}, err
	}
	defer f.Close()
	return verifyArchive(ctx, f, b, progress)
}

func verifyArchive(ctx context.Context, f *os.File, b Backup, progress files.Progress) (Manifest, error) {
	h := sha256.New()
	n, err := files.Copy(ctx, h, f, b.Bytes, nil)
	if err != nil {
		return Manifest{}, err
	}
	if n != b.Bytes || hex.EncodeToString(h.Sum(nil)) != b.ArchiveSHA256 {
		return Manifest{}, errors.New("backup archive checksum mismatch")
	}
	p, err := importer.Inspect(ctx, f, importer.Format(b.Format), importer.Limits{}, progress)
	if err != nil {
		return Manifest{}, err
	}
	raw, err := readManifest(ctx, f, b)
	if err != nil {
		return Manifest{}, err
	}
	mh := sha256.Sum256(raw)
	if hex.EncodeToString(mh[:]) != b.ManifestSHA256 {
		return Manifest{}, errors.New("backup manifest checksum mismatch")
	}
	var m Manifest
	if err = decodeJSON(bytes.NewReader(raw), manifestLimit, &m); err != nil {
		return Manifest{}, err
	}
	if m.ID != b.ID || !m.CreatedAt.Equal(b.CreatedAt) {
		return Manifest{}, errors.New("backup manifest identity mismatch")
	}
	if err = match(m, p); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func match(m Manifest, p importer.Preview) error {
	if m.Version != 1 || !model.ValidID(m.ID) || m.Bytes < 0 || len(m.Entries) > 99998 {
		return errors.New("invalid backup manifest")
	}
	selection, err := normalizeSelection(m.Selection)
	if err != nil || !slices.Equal(selection.Include, m.Selection.Include) || !slices.Equal(selection.Exclude, m.Selection.Exclude) {
		return errors.New("invalid backup path selection")
	}
	expected := make(map[string]importer.Entry, len(m.Entries))
	manifestPaths := make(map[string]bool, len(m.Entries))
	var total int64
	for _, e := range m.Entries {
		if err := files.ValidatePath(e.Path); err != nil || e.Path == "." {
			return errors.New("invalid manifest path")
		}
		if !m.Selection.ArchiveEntry(e.Path) {
			return fmt.Errorf("backup manifest contains an unselected path: %q", e.Path)
		}
		if _, exists := expected[e.Path]; exists || e.Size < 0 || e.Size > (128<<30)-total || (!e.Directory && !digest(e.SHA256)) || (e.Directory && (e.Size != 0 || e.SHA256 != "")) {
			return errors.New("invalid manifest entry")
		}
		expected[e.Path] = e
		manifestPaths[e.Path] = true
		total += e.Size
	}
	for _, name := range m.Selection.Include {
		if !manifestPaths[name] {
			return fmt.Errorf("backup manifest is missing selected path %q", name)
		}
	}
	if total != m.Bytes {
		return errors.New("manifest byte total mismatch")
	}
	root, manifest := false, false
	for _, actual := range p.Entries {
		switch actual.Path {
		case "data":
			if !actual.Directory || root {
				return errors.New("invalid backup data root")
			}
			root = true
		case "manifest.json":
			if actual.Directory || manifest || actual.Size > manifestLimit {
				return errors.New("invalid backup manifest file")
			}
			manifest = true
		default:
			if !strings.HasPrefix(actual.Path, "data/") {
				return errors.New("unexpected file outside backup data root")
			}
			actual.Path = strings.TrimPrefix(actual.Path, "data/")
			entry, exists := expected[actual.Path]
			if !exists || entry != actual {
				return fmt.Errorf("backup data does not match manifest: %q", actual.Path)
			}
			delete(expected, actual.Path)
		}
	}
	if !root || !manifest || len(expected) != 0 {
		return errors.New("backup is missing required manifest entries")
	}
	return nil
}

func readManifest(ctx context.Context, f *os.File, b Backup) ([]byte, error) {
	var src io.Reader
	var closer io.Closer
	if b.Format == ZIP {
		zr, err := zip.NewReader(f, b.Bytes)
		if err != nil {
			return nil, err
		}
		for _, e := range zr.File {
			if e.Name == "manifest.json" {
				r, err := e.Open()
				if err != nil {
					return nil, err
				}
				src, closer = r, r
				break
			}
		}
	} else {
		z, err := zstd.NewReader(io.NewSectionReader(f, 0, b.Bytes), zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(64<<20))
		if err != nil {
			return nil, err
		}
		defer z.Close()
		tr := tar.NewReader(z)
		for {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			h, err := tr.Next()
			if err != nil {
				return nil, err
			}
			if h.Name == "manifest.json" {
				src = tr
				break
			}
			if _, err = files.Copy(ctx, io.Discard, tr, h.Size, nil); err != nil {
				return nil, err
			}
		}
	}
	if src == nil {
		return nil, errors.New("backup manifest not found")
	}
	if closer != nil {
		defer closer.Close()
	}
	var raw bytes.Buffer
	_, err := files.Copy(ctx, &raw, src, manifestLimit, nil)
	return raw.Bytes(), err
}
