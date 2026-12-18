package servicehelper

import (
	"archive/tar"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"golang.org/x/sys/unix"
)

func launchBackupCapture(ctx context.Context, p policy, id string, input io.Reader, output io.Writer) error {
	m, err := loadManifest(p, id)
	if err != nil {
		return err
	}
	if m.Instance.Adopted {
		return errors.New("backup capture is only for managed instances")
	}
	panel, err := lookupAccount(p.PanelUser)
	if err != nil || m.UID == panel.uid {
		return errors.New("backup capture requires distinct panel and instance users")
	}
	root, err := dataDir(m.Instance.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	dev, ino, err := identity(root)
	if err != nil || dev != m.Device || ino != m.Inode {
		return errors.New("backup capture root differs from its registration")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, controlPath, "backup-capture-worker", strconv.FormatUint(uint64(panel.uid), 10))
	cmd.Dir, cmd.Env = "/", []string{"PATH=/usr/bin:/bin", "LANG=C"}
	cmd.Stdin, cmd.Stdout = input, output
	cmd.ExtraFiles = []*os.File{root}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{Uid: m.UID, Gid: m.GID, Groups: []uint32{}},
		Pdeathsig:  syscall.SIGKILL,
	}
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Run(); err != nil {
		return errors.New("instance backup reader failed or timed out")
	}
	return nil
}

// BackupCaptureWorker only uses an inherited directory descriptor.
func BackupCaptureWorker(args []string, input io.Reader, output io.Writer) error {
	if len(args) != 1 || os.Getuid() == 0 || os.Geteuid() != os.Getuid() || os.Getegid() == 0 {
		return errors.New("invalid backup reader identity")
	}
	panel, err := strconv.ParseUint(args[0], 10, 32)
	if err != nil || panel == 0 || panel == uint64(os.Getuid()) {
		return errors.New("invalid panel identity")
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	root := os.NewFile(3, "registered instance")
	defer root.Close()
	const inputLimit = 512 << 10
	raw, err := io.ReadAll(io.LimitReader(input, inputLimit+1))
	if err != nil || len(raw) > inputLimit {
		return errors.New("invalid backup capture selection")
	}
	var selection backups.Selection
	if err := json.Unmarshal(raw, &selection); err != nil {
		return err
	}
	selection, err = selection.Normalize()
	if err != nil {
		return err
	}
	return streamCapturedTree(root, output, selection, uint32(panel), uint32(os.Getuid()))
}

type capturedTree struct {
	root         *os.File
	writer       *tar.Writer
	selection    backups.Selection
	panel, owner uint32
	count        int
	bytes        int64
}

func streamCapturedTree(root *os.File, out io.Writer, selection backups.Selection, panel, owner uint32) error {
	tree := capturedTree{root: root, writer: tar.NewWriter(out), selection: selection, panel: panel, owner: owner}
	if err := tree.walk(".", 0); err != nil {
		return err
	}
	if err := tree.writer.WriteHeader(&tar.Header{Name: backups.CaptureEnd, Mode: 0600}); err != nil {
		return err
	}
	return tree.writer.Close()
}

func (t *capturedTree) walk(name string, depth int) error {
	if t.count >= 99998 || depth > 128 {
		return files.ErrTooLarge
	}
	f, st, err := openCaptureEntry(t.root, name, t.panel, t.owner)
	if err != nil {
		return err
	}
	defer f.Close()
	isDir := st.Mode&unix.S_IFMT == unix.S_IFDIR
	if name != "." {
		t.count++
		if err := t.writeEntry(f, name, st, isDir); err != nil {
			return err
		}
	}
	if !isDir {
		return nil
	}
	for {
		names, err := f.Readdirnames(256)
		for _, leaf := range names {
			if strings.HasPrefix(strings.ToLower(leaf), ".nesc-") {
				continue
			}
			child := path.Join(name, leaf)
			if t.selection.ArchiveEntry(child) {
				if err := t.walk(child, depth+1); err != nil {
					return err
				}
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func openCaptureEntry(root *os.File, name string, panel, owner uint32) (*os.File, unix.Stat_t, error) {
	var st unix.Stat_t
	if err := files.ValidatePath(name); err != nil {
		return nil, st, err
	}
	fd, err := unix.Openat2(int(root.Fd()), name, &unix.OpenHow{
		Flags:   unix.O_PATH | unix.O_CLOEXEC,
		Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS | unix.RESOLVE_NO_XDEV,
	})
	if err != nil {
		return nil, st, err
	}
	defer unix.Close(fd)
	if err := unix.Fstat(fd, &st); err != nil {
		return nil, st, err
	}
	if !validManagedEntry(&st, panel, owner) {
		return nil, st, errors.New("unsafe owner or type in backup capture")
	}
	// Reopen the validated inode as the instance user, never the mutable pathname.
	in, err := os.Open("/proc/self/fd/" + strconv.Itoa(fd))
	return in, st, err
}

func (t *capturedTree) writeEntry(f *os.File, name string, st unix.Stat_t, directory bool) error {
	if directory {
		return t.writer.WriteHeader(&tar.Header{Name: name, Mode: 0700, Typeflag: tar.TypeDir})
	}
	if st.Size < 0 || st.Size > 32<<30 || st.Size > (128<<30)-t.bytes {
		return files.ErrTooLarge
	}
	t.bytes += st.Size
	if err := t.writer.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: st.Size}); err != nil {
		return err
	}
	if _, err := io.CopyN(t.writer, f, st.Size); err != nil {
		return err
	}
	var after unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &after); err != nil {
		return err
	}
	if after.Size != st.Size || after.Mtim != st.Mtim || after.Ctim != st.Ctim || after.Nlink != 1 {
		return errors.New("source file changed during backup capture")
	}
	return nil
}
