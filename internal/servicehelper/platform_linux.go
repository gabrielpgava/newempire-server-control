//go:build linux

package servicehelper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/syslog"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func rootOnly() error {
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		return errors.New("this command requires real and effective root privileges")
	}
	return nil
}

func independentRoot() error {
	if err := rootOnly(); err != nil {
		return err
	}
	if uid := os.Getenv("SUDO_UID"); uid != "" && uid != "0" {
		return errors.New("registration/protection requires an independent root administrator, not panel sudo")
	}
	return nil
}

type account struct {
	uid, gid uint32
	groups   map[uint32]bool
}

func lookupAccount(name string) (account, error) {
	u, err := user.Lookup(name)
	if err != nil {
		return account{}, err
	}
	uid, err := parseServiceAccountID(u.Uid, "service user must not be root")
	if err != nil {
		return account{}, err
	}
	gid, err := parseServiceAccountID(u.Gid, "service group must not be root")
	if err != nil {
		return account{}, err
	}
	groupIDs, err := u.GroupIds()
	if err != nil {
		return account{}, err
	}
	groups, err := serviceAccountGroups(groupIDs, gid)
	if err != nil {
		return account{}, err
	}
	return account{uid: uid, gid: gid, groups: groups}, nil
}

func parseServiceAccountID(value, unsafeMessage string) (uint32, error) {
	id, err := strconv.ParseUint(value, 10, 32)
	if err != nil || id == 0 {
		return 0, errors.New(unsafeMessage)
	}
	return uint32(id), nil
}

func serviceAccountGroups(ids []string, primary uint32) (map[uint32]bool, error) {
	groups := map[uint32]bool{primary: true}
	for _, id := range ids {
		group, err := strconv.ParseUint(id, 10, 32)
		if err != nil || group == 0 {
			return nil, errors.New("service account has an unsafe group")
		}
		groups[uint32(group)] = true
	}
	return groups, nil
}

func loadPolicy() (policy, error) {
	return loadPolicyFrom(configPath)
}

func loadPolicyFrom(path string) (policy, error) {
	b, err := readTrusted(path)
	if err != nil {
		return policy{}, err
	}
	return decodePolicy(b)
}

func decodePolicy(data []byte) (policy, error) {
	var p policy
	if err := decode(bytes.NewReader(data), &p); err != nil {
		return p, err
	}
	return p, p.validate()
}

func authorize(p policy, req request) error {
	if err := rootOnly(); err != nil {
		return err
	}
	if req.op == "protect" {
		return independentRoot()
	}
	panel, err := lookupAccount(p.PanelUser)
	if err != nil {
		return err
	}
	if uid := os.Getenv("SUDO_UID"); uid != "" && uid != "0" {
		if uid != strconv.FormatUint(uint64(panel.uid), 10) || os.Getenv("SUDO_USER") != p.PanelUser {
			return errors.New("runtime helper may be called only by the configured panel account or root")
		}
	}
	return nil
}

func loadManifest(p policy, id string) (manifest, error) {
	return loadManifestAt(
		p,
		id,
		filepath.Join(manifestDir, id+".json"),
		filepath.Join(unitDir, unitName(id)),
	)
}

func loadManifestAt(p policy, id, manifestPath, unitPath string) (manifest, error) {
	b, err := readTrusted(manifestPath)
	if err != nil {
		return manifest{}, errors.New("instance is not root-registered; run install-service from an administrator shell")
	}
	m, err := decodeRegisteredManifest(p, id, b)
	if err != nil {
		return m, err
	}
	if err := verifyRegisteredAccount(id, m); err != nil {
		return m, err
	}
	if err := verifyRegisteredUnit(unitPath, m); err != nil {
		return m, err
	}
	return m, nil
}

func decodeRegisteredManifest(p policy, id string, data []byte) (manifest, error) {
	var m manifest
	if err := decode(bytes.NewReader(data), &m); err != nil {
		return m, err
	}
	if m.Instance.ID != id || m.UID == 0 || m.GID == 0 || m.Inode == 0 {
		return m, errors.New("invalid root-owned instance manifest")
	}
	if err := validateInstance(p, m.Instance); err != nil {
		return m, err
	}
	return m, nil
}

func verifyRegisteredAccount(id string, m manifest) error {
	a, err := lookupAccount(accountName(id))
	if err != nil || !registeredAccountMatches(a, m) {
		return errors.New("instance account no longer matches its registration")
	}
	u, err := user.Lookup(accountName(id))
	if err != nil || u.HomeDir != "/nonexistent" {
		return errors.New("instance account must be a dedicated non-login service account")
	}
	return nil
}

func registeredAccountMatches(a account, m manifest) bool {
	return a.uid == m.UID && a.gid == m.GID && len(a.groups) == 1
}

func verifyRegisteredUnit(path string, m manifest) error {
	unit, err := readTrusted(path)
	if err != nil || !bytes.Equal(unit, renderUnit(m.Instance)) {
		return errors.New("instance unit differs from its root registration")
	}
	return nil
}

func verifyData(m manifest) error {
	f, err := dataDir(m.Instance.Root)
	if err != nil {
		return err
	}
	defer f.Close()
	dev, ino, err := identity(f)
	if err != nil || dev != m.Device || ino != m.Inode {
		return errors.New("instance directory identity changed; root re-registration is required")
	}
	jar, err := launcherFile(f, m.Instance.Jar)
	if err != nil {
		return err
	}
	defer jar.Close()
	var st unix.Stat_t
	if err := unix.Fstat(int(jar.Fd()), &st); err != nil {
		return err
	}
	a := account{uid: m.UID, gid: m.GID, groups: map[uint32]bool{m.GID: true}}
	acl, err := readAccessACL(jar)
	if err != nil {
		return err
	}
	if !canAccessACL(&st, acl, a, 4) {
		return errors.New("instance user cannot read the registered launcher; use group-readable files")
	}
	return checkExecutable(m.Instance.JavaPath)
}

func verifyLoadedCommand(ctx context.Context, r runner, m manifest) error {
	i := m.Instance
	value, err := r.run(ctx, systemctl, nil, "show", "--property=ExecStart", "--value", unitName(i.ID))
	prefix := fmt.Sprintf("{ path=%s ; argv[]=%s -Xms256M -Xmx%dM -jar ./%s nogui ; ignore_errors=no ;", i.JavaPath, i.JavaPath, i.MemoryMB, i.Jar)
	if err != nil || !strings.HasPrefix(string(value), prefix) || strings.Count(string(value), "{ path=") != 1 {
		return errors.New("loaded systemd Java command differs from the root registration; reload/review while stopped")
	}
	return nil
}

func runPlatform(ctx context.Context, req request, stdin io.Reader, stdout io.Writer) error {
	if err := rootOnly(); err != nil {
		return err
	}
	p, err := loadPolicy()
	if err != nil {
		return err
	}
	return runPlatformWithPolicy(ctx, p, req, stdin, stdout)
}

func runPlatformWithPolicy(ctx context.Context, p policy, req request, stdin io.Reader, stdout io.Writer) error {
	if err := authorize(p, req); err != nil {
		return err
	}
	if req.op == "provision" || req.op == "reconfigure" {
		return provisionPlatform(ctx, stdin, req)
	}
	return runRuntimePlatform(ctx, p, req, stdin, stdout)
}

type runtimeAuditLogger interface {
	Notice(string) error
}

func runRuntimePlatform(ctx context.Context, p policy, req request, stdin io.Reader, stdout io.Writer) (result error) {
	if err := checkExecutable(controlPath); err != nil {
		return err
	}
	journal, err := syslog.New(syslog.LOG_AUTHPRIV|syslog.LOG_NOTICE, "new-empire-runtime")
	if err != nil {
		return errors.New("privileged audit socket unavailable; refusing runtime operation")
	}
	defer journal.Close()
	return runAuditedRuntime(req, journal, func() error {
		switch req.op {
		case "backup-capture":
			return launchBackupCapture(ctx, p, req.id, stdin, stdout)
		case "restore-commit":
			return launchRestoreCommit(ctx, p, processRunner{}, req.id, req.stageID, stdout)
		default:
			return runRuntimeOperation(ctx, p, req, stdout, processRunner{})
		}
	})
}

func runAuditedRuntime(req request, journal runtimeAuditLogger, operation func() error) (result error) {
	if err := journal.Notice("requested " + req.op + " " + req.id); err != nil {
		return errors.New("privileged audit write failed")
	}
	defer func() {
		outcome := "succeeded"
		if result != nil {
			outcome = "failed " + safeDiagnostic(result)
		}
		_ = journal.Notice(outcome + " " + req.op + " " + req.id)
	}()
	return operation()
}

func runRuntimeOperation(ctx context.Context, p policy, req request, stdout io.Writer, r runner) error {
	return runRuntimeOperationWithExecutableCheck(ctx, p, req, stdout, r, checkRuntimeExecutables)
}

func runRuntimeOperationWithExecutableCheck(ctx context.Context, p policy, req request, stdout io.Writer, r runner, checkExecutables func(string) error) error {
	var m manifest
	if req.op != "panel-update" {
		loaded, err := loadManifest(p, req.id)
		if err != nil {
			return err
		}
		m = loaded
	}
	if err := checkExecutables(req.op); err != nil {
		return err
	}
	m, skipDispatch, err := prepareRuntimeInstance(ctx, p, req, m)
	if err != nil {
		return err
	}
	if skipDispatch {
		return nil
	}
	return dispatchRuntimeOperation(ctx, p, r, req, m, stdout)
}

func checkRuntimeExecutables(operation string) error {
	if operation == "start" || operation == "restart" || operation == "protect" {
		if err := checkExecutable(nft); err != nil {
			return err
		}
	}
	if operation == "logs" {
		return checkExecutable(journalctl)
	}
	return checkExecutable(systemctl)
}

func prepareRuntimeInstance(ctx context.Context, p policy, req request, m manifest) (manifest, bool, error) {
	if req.op != "protect" && req.op != "prepare" {
		return m, false, nil
	}
	prepared, err := prepareRegistered(ctx, p, m, req.op == "protect")
	if err != nil {
		return m, false, err
	}
	return prepared, req.op == "prepare", nil
}

func dispatchRuntimeOperation(ctx context.Context, p policy, r runner, req request, m manifest, stdout io.Writer) error {
	data, err := dispatch(ctx, r, req, m)
	if err != nil {
		return err
	}
	if req.op == "stop" {
		if _, err := prepareRegistered(ctx, p, m, false); err != nil {
			return err
		}
	}
	_, err = stdout.Write(data)
	return err
}

func safeDiagnostic(err error) string {
	text := err.Error()
	if len(text) > 1024 {
		text = text[:1024]
	}
	return strconv.Quote(text)
}
