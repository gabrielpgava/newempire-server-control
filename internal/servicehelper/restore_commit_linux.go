//go:build linux

package servicehelper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"golang.org/x/sys/unix"
)

func launchRestoreCommit(ctx context.Context, p policy, r runner, id, stageID string, stdout io.Writer) error {
	if !model.ValidID(stageID) {
		return errors.New("restore-commit requires a 32-character lowercase hexadecimal stage ID")
	}
	lock, err := lockRegistry()
	if err != nil {
		return err
	}
	defer lock.Close()

	m, err := loadManifest(p, id)
	if err != nil {
		return err
	}
	if m.Instance.Adopted {
		return errors.New("restore-commit is only for managed instances")
	}
	if m.Instance.Root != filepath.Join(p.ManagedRoot, m.Instance.ID) {
		return errors.New("managed instance root must match managed_root/ID")
	}
	if err := checkExecutable(systemctl); err != nil {
		return err
	}
	if err := proveStopped(ctx, r, id, m.UID, false); err != nil {
		return err
	}
	panel, err := lookupAccount(p.PanelUser)
	if err != nil || panel.uid == m.UID {
		return errors.New("restore-commit requires distinct panel and instance users")
	}
	if err := validateRestoreCommitInputs(ctx, p, m, panel, stageID); err != nil {
		return err
	}
	return executeRestoreCommit(ctx, p, m, panel, stageID, stdout)
}

func validateRestoreCommitInputs(ctx context.Context, p policy, m manifest, panel account, stageID string) error {
	trustedParent, err := trustedDir(p.ManagedRoot)
	if err != nil {
		return err
	}
	defer trustedParent.Close()
	parentDev, _, err := identity(trustedParent)
	if err != nil {
		return err
	}
	if err := verifyCurrentManagedTarget(m, parentDev); err != nil {
		return err
	}
	stageData, err := openValidatedRestoreStageData(trustedParent, panel, parentDev, stageID)
	if err != nil {
		return err
	}
	defer stageData.Close()
	return prepareManaged(ctx, stageData, panel.uid, panel.uid, m.GID, false)
}

func verifyCurrentManagedTarget(m manifest, parentDev uint64) error {
	currentRoot, err := dataDir(m.Instance.Root)
	if err != nil {
		return err
	}
	defer currentRoot.Close()
	dev, ino, err := identity(currentRoot)
	if err != nil || dev != m.Device || ino != m.Inode || dev != parentDev {
		return errors.New("restore target root differs from its registration or parent filesystem")
	}
	return nil
}

func openValidatedRestoreStageData(trustedParent *os.File, panel account, parentDev uint64, stageID string) (*os.File, error) {
	staging, err := openPanelOwnedDir(trustedParent, ".nesc-staging", panel.uid, parentDev, true)
	if err != nil {
		return nil, err
	}
	defer staging.Close()

	outer, err := openPanelOwnedDir(staging, ".nesc-restore-"+stageID, panel.uid, parentDev, false)
	if err != nil {
		return nil, err
	}
	defer outer.Close()

	return openPanelOwnedDir(outer, "data", panel.uid, parentDev, false)
}

func openPanelOwnedDir(parent *os.File, name string, panelUID uint32, expectedDev uint64, requirePrivate bool) (*os.File, error) {
	fd, err := unix.Openat(int(parent.Fd()), name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, fmt.Errorf("restore staging directory %s is unavailable or unsafe: %w", name, err)
	}
	f := os.NewFile(uintptr(fd), name)
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		f.Close()
		return nil, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Uid != panelUID || uint64(st.Dev) != expectedDev || (requirePrivate && st.Mode&0077 != 0) {
		f.Close()
		return nil, fmt.Errorf("restore staging directory %s has unsafe owner, permissions, or filesystem", name)
	}
	return f, nil
}

func executeRestoreCommit(ctx context.Context, p policy, m manifest, panel account, stageID string, stdout io.Writer) error {
	parentRoot, err := os.OpenRoot(p.ManagedRoot)
	if err != nil {
		return err
	}
	defer parentRoot.Close()

	stageRel := ".nesc-staging/.nesc-restore-" + stageID + "/data"
	result, commitErr := backups.CommitRestore(ctx, parentRoot, filepath.Base(m.Instance.Root), stageRel)
	if commitErr == nil || result.Recovery != "" || result.Journal != "" || result.Installed {
		encoded, marshalErr := json.Marshal(result)
		if marshalErr != nil {
			return errors.Join(commitErr, marshalErr)
		}
		if _, writeErr := stdout.Write(append(encoded, '\n')); writeErr != nil {
			return errors.Join(commitErr, writeErr)
		}
	}
	if commitErr != nil {
		return commitErr
	}
	newRoot, err := dataDir(m.Instance.Root)
	if err != nil {
		return err
	}
	defer newRoot.Close()
	newDev, newIno, err := identity(newRoot)
	if err != nil {
		return err
	}
	updated, err := prepareManagedInstance(ctx, newRoot, m, panel, newDev, newIno)
	if err != nil {
		return err
	}
	return savePreparedIdentity(updated)
}
