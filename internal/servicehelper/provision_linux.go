//go:build linux

package servicehelper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/syslog"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"golang.org/x/sys/unix"
)

func canAccess(mode, uid, gid uint32, a account, want uint32) bool {
	bits := mode & 7
	if uid == a.uid {
		bits = (mode >> 6) & 7
	} else if a.groups[gid] {
		bits = (mode >> 3) & 7
	}
	return bits&want == want
}

func checkTree(ctx context.Context, path string, panel, mc account) error {
	r, err := dataDir(path)
	if err != nil {
		return err
	}
	defer r.Close()
	return walkDataTree(ctx, r, func(f *os.File, st *unix.Stat_t) error {
		kind := st.Mode & unix.S_IFMT
		if kind != unix.S_IFDIR && kind != unix.S_IFREG || kind == unix.S_IFREG && st.Nlink != 1 {
			return errors.New("adopted tree contains links or special files; ownership was not changed")
		}
		want := uint32(6)
		if kind == unix.S_IFDIR {
			want = 7
		}
		acl, err := readAccessACL(f)
		if err != nil {
			return err
		}
		if !canAccessACL(st, acl, panel, want) || !canAccessACL(st, acl, mc, want) {
			return errors.New("instance permissions do not grant panel and dedicated Minecraft user read/write access; prepare permissions explicitly")
		}
		return nil
	})
}

func ensureAccount(ctx context.Context, r runner, p policy, id string) (account, account, error) {
	panel, err := lookupAccount(p.PanelUser)
	if err != nil {
		return account{}, account{}, err
	}
	return ensureInstanceAccount(ctx, r, p, accountName(id), panel)
}

func ensureInstanceAccount(ctx context.Context, r runner, p policy, name string, panel account) (account, account, error) {
	if err := ensureAccountGroup(ctx, r, name); err != nil {
		return account{}, account{}, err
	}
	if err := ensureAccountUser(ctx, r, name); err != nil {
		return account{}, account{}, err
	}
	return verifyInstanceAccount(ctx, r, p, name, panel)
}

func verifyInstanceAccount(ctx context.Context, r runner, p policy, name string, panel account) (account, account, error) {
	mc, err := lookupAccount(name)
	if err != nil {
		return account{}, account{}, err
	}
	if err := verifyDedicatedAccount(name, panel, mc); err != nil {
		return account{}, account{}, err
	}
	panel, err = ensurePanelGroupMembership(ctx, r, p.PanelUser, name, panel, mc)
	if err != nil {
		return account{}, account{}, err
	}
	return panel, mc, nil
}

func ensureAccountGroup(ctx context.Context, r runner, name string) error {
	if _, err := user.LookupGroup(name); err == nil {
		return nil
	} else {
		var unknown user.UnknownGroupError
		if !errors.As(err, &unknown) {
			return err
		}
		if err := checkExecutable("/usr/sbin/groupadd"); err != nil {
			return err
		}
		if _, err := r.run(ctx, "/usr/sbin/groupadd", nil, "--system", name); err != nil {
			return err
		}
	}
	return nil
}

func ensureAccountUser(ctx context.Context, r runner, name string) error {
	if _, err := user.Lookup(name); err == nil {
		return nil
	} else {
		var unknown user.UnknownUserError
		if !errors.As(err, &unknown) {
			return err
		}
		if err := checkExecutable("/usr/sbin/useradd"); err != nil {
			return err
		}
		if _, err := r.run(ctx, "/usr/sbin/useradd", nil, "--system", "--gid", name, "--no-create-home", "--home-dir", "/nonexistent", "--shell", "/usr/sbin/nologin", name); err != nil {
			return err
		}
	}
	return nil
}

func verifyDedicatedAccount(name string, panel, mc account) error {
	u, err := user.Lookup(name)
	if err != nil || u.HomeDir != "/nonexistent" {
		return errors.New("existing instance account is not a dedicated service account")
	}
	group, err := user.LookupGroup(name)
	if err != nil || !validDedicatedAccountGroup(panel, mc, group.Gid) {
		return errors.New("dedicated instance account has unexpected identity or supplementary groups")
	}
	return nil
}

func validDedicatedAccountGroup(panel, mc account, groupID string) bool {
	return groupID == strconv.FormatUint(uint64(mc.gid), 10) && mc.uid != panel.uid && len(mc.groups) == 1
}

func ensurePanelGroupMembership(ctx context.Context, r runner, panelUser, instanceGroup string, panel, mc account) (account, error) {
	if panel.groups[mc.gid] {
		return panel, nil
	}
	if err := addPanelToInstanceGroup(ctx, r, panelUser, instanceGroup); err != nil {
		return account{}, err
	}
	return reloadPanelGroupMembership(panelUser, mc)
}

func addPanelToInstanceGroup(ctx context.Context, r runner, panelUser, instanceGroup string) error {
	if err := checkExecutable("/usr/sbin/usermod"); err != nil {
		return err
	}
	_, err := r.run(ctx, "/usr/sbin/usermod", nil, "--append", "--groups", instanceGroup, panelUser)
	return err
}

func reloadPanelGroupMembership(panelUser string, mc account) (account, error) {
	panel, err := lookupAccount(panelUser)
	if err != nil {
		return account{}, err
	}
	if !panel.groups[mc.gid] {
		return account{}, errors.New("panel group membership did not update; check the host account provider")
	}
	return panel, nil
}

func checkConflicts(i model.Instance, who *account) error {
	return checkConflictsAt(i, who, manifestDir)
}

func checkConflictsAt(i model.Instance, who *account, directory string) error {
	dir, err := trustedDir(directory)
	if err != nil {
		return err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	return checkConflictEntries(i, who, directory, entries)
}

func checkConflictEntries(i model.Instance, who *account, directory string, entries []os.DirEntry) error {
	for _, entry := range entries {
		if isPreparedManifest(entry.Name()) {
			continue
		}
		if entry.IsDir() {
			return errors.New("unexpected directory in instance manifest store")
		}
		b, err := readTrusted(filepath.Join(directory, entry.Name()))
		if err != nil {
			return err
		}
		if err := rejectManifestConflict(i, who, entry.Name(), b); err != nil {
			return err
		}
	}
	return nil
}

func isPreparedManifest(name string) bool {
	return strings.HasPrefix(name, ".prepared-") && model.ValidID(strings.TrimPrefix(name, ".prepared-"))
}

func rejectManifestConflict(instance model.Instance, who *account, name string, data []byte) error {
	var existing manifest
	if err := decode(bytes.NewReader(data), &existing); err != nil {
		return err
	}
	other := existing.Instance
	if !model.ValidID(other.ID) || name != other.ID+".json" {
		return errors.New("invalid entry in instance manifest store")
	}
	if other.ID == instance.ID {
		return validateSameInstanceRegistration(instance, who, other)
	}
	return validateDifferentInstanceRegistration(instance, who, existing)
}

func validateSameInstanceRegistration(instance model.Instance, who *account, other model.Instance) error {
	if who != nil {
		return nil
	}
	old, _ := json.Marshal(other)
	next, _ := json.Marshal(instance)
	if !bytes.Equal(old, next) {
		return errors.New("instance already registered differently; stop and review it offline")
	}
	return nil
}

func validateDifferentInstanceRegistration(instance model.Instance, who *account, existing manifest) error {
	other := existing.Instance
	if who != nil && (existing.UID == who.uid || existing.GID == who.gid) {
		return errors.New("instance account/group identity conflicts with a registered instance")
	}
	if accountName(other.ID) == accountName(instance.ID) {
		return errors.New("instance account prefix collision; choose a new instance ID")
	}
	if instanceRootsOrPortsConflict(instance, other) {
		return errors.New("instance data root or TCP ports conflict with a registered instance")
	}
	return nil
}

func instanceRootsOrPortsConflict(instance, other model.Instance) bool {
	return within(instance.Root, other.Root) || within(other.Root, instance.Root) ||
		instance.Port == other.Port || instance.Port == other.RCONPort ||
		instance.RCONPort == other.Port || instance.RCONPort == other.RCONPort
}

func installPlatform(ctx context.Context, stdin io.Reader) (result error) {
	if err := independentRoot(); err != nil {
		return err
	}
	return provisionPlatform(ctx, stdin, request{op: "provision"})
}

func provisionPlatform(ctx context.Context, stdin io.Reader, req request) error {
	if err := rootOnly(); err != nil {
		return err
	}
	p, err := loadPolicy()
	if err != nil {
		return err
	}
	return provisionWithPolicy(ctx, p, stdin, req)
}

func provisionWithPolicy(ctx context.Context, p policy, stdin io.Reader, req request) error {
	instance, err := decodeProvisionRequest(p, stdin, req)
	if err != nil {
		return err
	}
	if err := validateProvisionPrerequisites(p, instance); err != nil {
		return err
	}
	return provisionAfterPrerequisites(ctx, p, req, instance)
}

func provisionAfterPrerequisites(ctx context.Context, p policy, req request, instance model.Instance) error {
	lock, err := lockRegistry()
	if err != nil {
		return err
	}
	defer lock.Close()
	r := processRunner{}
	return provisionUnderRegistryLock(ctx, r, p, req, instance)
}

func provisionUnderRegistryLock(ctx context.Context, r runner, p policy, req request, instance model.Instance) error {
	if err := validateProvisionRegistration(ctx, r, p, instance, req.op); err != nil {
		return err
	}
	journal, err := syslog.New(syslog.LOG_AUTHPRIV|syslog.LOG_NOTICE, "new-empire-runtime")
	if err != nil {
		return errors.New("privileged audit socket unavailable; refusing registration")
	}
	defer journal.Close()
	return auditProvisionRegistration(journal, instance.ID, func() error {
		return provisionRegistration(ctx, r, p, req, instance)
	})
}

func decodeProvisionRequest(p policy, stdin io.Reader, req request) (model.Instance, error) {
	var instance model.Instance
	if err := decode(stdin, &instance); err != nil {
		return model.Instance{}, err
	}
	if err := validateInstance(p, instance); err != nil {
		return model.Instance{}, err
	}
	if req.op == "reconfigure" && instance.ID != req.id {
		return model.Instance{}, errors.New("reconfiguration ID differs from its registered instance")
	}
	return instance, nil
}

func validateProvisionPrerequisites(p policy, instance model.Instance) error {
	return validateProvisionPrerequisitesWith(p, instance, checkExecutable, trustedDir)
}

func validateProvisionPrerequisitesWith(p policy, instance model.Instance, checkExecutable func(string) error, openTrustedDir func(string) (*os.File, error)) error {
	if err := checkExecutable(instance.JavaPath); err != nil {
		return err
	}
	if err := checkExecutable(controlPath); err != nil {
		return err
	}
	if err := checkExecutable(systemctl); err != nil {
		return err
	}
	for _, root := range append([]string{p.ManagedRoot}, p.AdoptRoots...) {
		f, err := openTrustedDir(root)
		if err != nil {
			return err
		}
		f.Close()
	}
	return nil
}

func validateProvisionRegistration(ctx context.Context, r runner, p policy, instance model.Instance, operation string) error {
	if operation == "reconfigure" {
		return checkReconfiguration(ctx, r, p, instance)
	}
	return checkConflicts(instance, nil)
}

func auditProvisionRegistration(journal runtimeAuditLogger, id string, operation func() error) (result error) {
	if err := journal.Notice("requested registration " + id); err != nil {
		return err
	}
	defer func() {
		outcome := "succeeded"
		if result != nil {
			outcome = "failed " + safeDiagnostic(result)
		}
		_ = journal.Notice(outcome + " registration " + id)
	}()
	return operation()
}

func provisionRegistration(ctx context.Context, r runner, p policy, req request, instance model.Instance) error {
	panel, mc, err := ensureAccount(ctx, r, p, instance.ID)
	if err != nil {
		return err
	}
	if err := checkConflicts(instance, &mc); err != nil {
		return err
	}
	m, err := prepareProvisionedManifestAt(ctx, r, p, instance, panel, mc, unitDir)
	if err != nil {
		return err
	}
	return persistProvisionedManifest(ctx, r, req, m)
}

func prepareProvisionedManifestAt(ctx context.Context, r runner, p policy, instance model.Instance, panel, mc account, unitDirectory string) (manifest, error) {
	root, err := provisionDataRoot(instance, panel, mc)
	if err != nil {
		return manifest{}, err
	}
	defer root.Close()
	dev, ino, err := identity(root)
	if err != nil {
		return manifest{}, err
	}
	m := manifest{Instance: instance, Device: dev, Inode: ino, UID: mc.uid, GID: mc.gid}
	if err := requireProvisionUnitStopped(ctx, r, instance.ID, mc.uid, filepath.Join(unitDirectory, unitName(instance.ID))); err != nil {
		return manifest{}, err
	}
	if err := noInstanceProcesses(mc.uid); err != nil {
		return manifest{}, err
	}
	return prepareInstance(ctx, p, m)
}

func provisionDataRoot(instance model.Instance, panel, mc account) (*os.File, error) {
	if instance.Adopted {
		return dataDir(instance.Root)
	}
	root, err := ensureManagedRoot(instance.Root, panel.uid, mc.gid)
	if err != nil {
		return nil, err
	}
	parentDir := filepath.Dir(instance.Root)
	for _, workspace := range []string{".nesc-staging", ".nesc-recovery-" + instance.ID} {
		if err := ensurePanelManagedDir(parentDir, workspace, panel.uid, panel.gid); err != nil {
			root.Close()
			return nil, err
		}
	}
	return root, nil
}

func requireProvisionUnitStopped(ctx context.Context, r runner, id string, uid uint32, unitPath string) error {
	f, err := trustedFile(unitPath)
	if err == nil {
		f.Close()
		return proveStopped(ctx, r, id, uid, false)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func persistProvisionedManifest(ctx context.Context, r runner, req request, m manifest) error {
	return persistProvisionedManifestAt(ctx, r, req, m, unitDir, manifestDir)
}

func persistProvisionedManifestAt(ctx context.Context, r runner, req request, m manifest, unitDirectory, manifestDirectory string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	unitPath := filepath.Join(unitDirectory, unitName(m.Instance.ID))
	manifestPath := filepath.Join(manifestDirectory, m.Instance.ID+".json")
	if req.op == "reconfigure" {
		if err := atomicWriteTrusted(unitPath, renderUnit(m.Instance), 0644); err != nil {
			return err
		}
		if err := atomicWriteTrusted(manifestPath, data, 0600); err != nil {
			return err
		}
	} else {
		if err := writeExclusive(unitPath, renderUnit(m.Instance), 0644); err != nil {
			return err
		}
		if err := writeExclusive(manifestPath, data, 0600); err != nil {
			return err
		}
	}
	_, err = r.run(ctx, systemctl, nil, "daemon-reload")
	if err != nil || req.op != "reconfigure" || m.Instance.AutoStart {
		return err
	}
	_, err = r.run(ctx, systemctl, nil, "disable", unitName(m.Instance.ID))
	return err
}

func unchangedIdentity(before, after model.Instance) bool {
	return before.ID == after.ID && before.Root == after.Root && before.Port == after.Port && before.RCONPort == after.RCONPort && before.Adopted == after.Adopted && before.CreatedAt.Equal(after.CreatedAt)
}

func checkReconfiguration(ctx context.Context, r runner, p policy, instance model.Instance) error {
	m, err := loadManifest(p, instance.ID)
	if err != nil {
		return err
	}
	return validateReconfiguration(ctx, r, m, instance)
}

func validateReconfiguration(ctx context.Context, r runner, m manifest, instance model.Instance) error {
	if err := validateReconfigurationIdentity(m.Instance, instance); err != nil {
		return err
	}
	if instance.Adopted {
		if err := verifyAdoptedRootIdentity(instance.Root, m); err != nil {
			return err
		}
	}
	return requireReconfigurationStopped(ctx, r, instance.ID)
}

func validateReconfigurationIdentity(before, after model.Instance) error {
	if !unchangedIdentity(before, after) {
		return errors.New("reconfiguration cannot change ID, root, ports, adoption mode, or creation identity")
	}
	return nil
}

func verifyAdoptedRootIdentity(path string, m manifest) error {
	root, err := dataDir(path)
	if err != nil {
		return err
	}
	dev, ino, err := identity(root)
	root.Close()
	if err != nil || dev != m.Device || ino != m.Inode {
		return errors.New("adopted directory identity changed; independent root review is required")
	}
	return nil
}

func requireReconfigurationStopped(ctx context.Context, r runner, id string) error {
	state, err := r.run(ctx, systemctl, nil, "show", "--property=ActiveState", "--value", unitName(id))
	if err != nil || string(state) != "inactive\n" && string(state) != "failed\n" {
		return errors.New("reconfiguration requires a proven stopped unit")
	}
	pid, err := r.run(ctx, systemctl, nil, "show", "--property=MainPID", "--value", unitName(id))
	if err != nil || string(pid) != "0\n" {
		return errors.New("reconfiguration requires no running Minecraft process")
	}
	return nil
}
