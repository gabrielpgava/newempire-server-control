//go:build linux

package servicehelper

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"golang.org/x/sys/unix"
)

func rootOwnedTestDir(t *testing.T) string {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("requires an isolated root-owned fixture")
	}
	dir, err := os.MkdirTemp("/", "servicehelper-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return dir
}

func TestPermissionValidation(t *testing.T) {
	a := account{uid: 1001, gid: 1002, groups: map[uint32]bool{1002: true}}
	for _, tc := range []struct {
		mode, uid, gid, want uint32
		ok                   bool
	}{
		{0660, 2000, 1002, 6, true}, {0600, 2000, 1002, 4, false}, {02770, 1001, 1002, 7, true}, {0640, 1001, 1002, 6, true}, {0640, 2000, 1002, 6, false}, {0666, 2000, 2001, 6, true}, {0000, 1001, 1002, 4, false},
	} {
		if got := canAccess(tc.mode, tc.uid, tc.gid, a, tc.want); got != tc.ok {
			t.Errorf("permissions %#o: got %v want %v", tc.mode, got, tc.ok)
		}
	}
}

func TestManagedEntryConstraints(t *testing.T) {
	for _, tc := range []struct {
		mode, uid uint32
		links     uint64
		ok        bool
	}{
		{unix.S_IFREG | 0600, 1001, 1, true}, {unix.S_IFREG | 0600, 1002, 1, true}, {unix.S_IFREG | 0600, 0, 1, false}, {unix.S_IFREG | 0600, 1003, 1, false}, {unix.S_IFREG | 0600, 1001, 2, false}, {unix.S_IFLNK | 0777, 1001, 1, false}, {unix.S_IFIFO | 0600, 1001, 1, false}, {unix.S_IFDIR | 0700, 1001, 2, true},
	} {
		st := unix.Stat_t{Mode: tc.mode, Uid: tc.uid, Nlink: 1}
		if tc.links == 2 {
			st.Nlink = 2
		}
		if got := validManagedEntry(&st, 1001, 1002); got != tc.ok {
			t.Errorf("unsafe owner/type/link constraint: %+v got %v", tc, got)
		}
	}
}

func TestManagedACLAllowsLivePanelWithoutSharingPanelGroup(t *testing.T) {
	for _, dir := range []bool{false, true} {
		acl := managedACL(1001, dir)
		if len(acl) != 44 || binary.LittleEndian.Uint32(acl) != 2 || binary.LittleEndian.Uint16(acl[12:]) != 2 || binary.LittleEndian.Uint32(acl[16:]) != 1001 {
			t.Fatal("invalid named panel ACL")
		}
		if binary.LittleEndian.Uint16(acl[38:]) != 0 {
			t.Fatal("ACL grants access to other users")
		}
	}
}

func TestAdoptedACLDoesNotMistakeMaskForGroupPermission(t *testing.T) {
	st := unix.Stat_t{Mode: 0660, Uid: 1001, Gid: 1003}
	acl := managedACL(1001, false)
	// The mask is rw, but the owning group's actual entry is read-only.
	binary.LittleEndian.PutUint16(acl[22:], 4)
	mc := account{uid: 1002, gid: 1003, groups: map[uint32]bool{1003: true}}
	if canAccessACL(&st, acl, mc, 6) {
		t.Fatal("ACL mask was treated as write permission")
	}
	if !canAccessACL(&st, acl, mc, 4) {
		t.Fatal("valid group read access rejected")
	}
	panel := account{uid: 1001, gid: 2000, groups: map[uint32]bool{2000: true}}
	if !canAccessACL(&st, acl, panel, 6) {
		t.Fatal("owner lost its actual permissions")
	}
}

type aclFixtureEntry struct {
	tag         uint16
	permissions uint16
	id          uint32
}

func encodeACLFixture(entries ...aclFixtureEntry) []byte {
	data := make([]byte, 4, 4+len(entries)*8)
	binary.LittleEndian.PutUint32(data, 2)
	for _, entry := range entries {
		encoded := make([]byte, 8)
		binary.LittleEndian.PutUint16(encoded, entry.tag)
		binary.LittleEndian.PutUint16(encoded[2:], entry.permissions)
		binary.LittleEndian.PutUint32(encoded[4:], entry.id)
		data = append(data, encoded...)
	}
	return data
}

func TestCanAccessACLUsesNamedUserGroupsAndOther(t *testing.T) {
	stat := &unix.Stat_t{Mode: unix.S_IFREG | 0600, Uid: 1000, Gid: 2000}
	namedUserACL := encodeACLFixture(
		aclFixtureEntry{tag: 1, permissions: 6, id: 0xffffffff},
		aclFixtureEntry{tag: 2, permissions: 7, id: 1001},
		aclFixtureEntry{tag: 4, permissions: 4, id: 0xffffffff},
		aclFixtureEntry{tag: 16, permissions: 4, id: 0xffffffff},
		aclFixtureEntry{tag: 32, permissions: 0, id: 0xffffffff},
	)
	if !canAccessACL(stat, namedUserACL, account{uid: 1001}, 4) || canAccessACL(stat, namedUserACL, account{uid: 1001}, 2) {
		t.Fatal("named-user permissions ignored the ACL mask")
	}

	groupACL := encodeACLFixture(
		aclFixtureEntry{tag: 1, permissions: 6, id: 0xffffffff},
		aclFixtureEntry{tag: 4, permissions: 4, id: 0xffffffff},
		aclFixtureEntry{tag: 8, permissions: 2, id: 3000},
		aclFixtureEntry{tag: 16, permissions: 6, id: 0xffffffff},
		aclFixtureEntry{tag: 32, permissions: 0, id: 0xffffffff},
	)
	groupAccount := account{uid: 1002, groups: map[uint32]bool{2000: true, 3000: true}}
	if !canAccessACL(stat, groupACL, groupAccount, 6) || canAccessACL(stat, groupACL, groupAccount, 1) {
		t.Fatal("owning/named group permissions were not combined and masked")
	}
	otherAccount := account{uid: 1003, groups: map[uint32]bool{}}
	otherACL := encodeACLFixture(aclFixtureEntry{tag: 32, permissions: 4, id: 0xffffffff})
	if !canAccessACL(stat, otherACL, otherAccount, 4) || canAccessACL(stat, otherACL, otherAccount, 2) {
		t.Fatal("other ACL permissions were not used as a fallback")
	}
}

func TestReadAccessACL(t *testing.T) {
	dir := rootOwnedTestDir(t)
	path := filepath.Join(dir, "acl-target")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	withoutACL, err := readAccessACL(file)
	if err != nil || len(withoutACL) != 0 {
		t.Fatalf("read missing ACL: %v, %v", withoutACL, err)
	}
	want := managedACL(1001, false)
	if err := unix.Fsetxattr(int(file.Fd()), "system.posix_acl_access", want, 0); err != nil {
		t.Fatal(err)
	}
	got, err := readAccessACL(file)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("read access ACL: %v, %v", got, err)
	}
	file.Close()
	if _, err := readAccessACL(file); err == nil || err.Error() != "cannot validate instance access ACL within its 4 KiB limit" {
		t.Fatalf("closed file should fail closed: %v", err)
	}
}

func TestServerPropertiesMatchFirewall(t *testing.T) {
	good := "server-port=25565\nrcon.port=25575\nenable-rcon=true\nrcon.password=test-only-password\nmotd=Hello\\u0020World\n"
	if err := validateProperties([]byte(good), 25565, 25575); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		strings.Replace(good, "rcon.port=25575", "rcon.port=25576", 1),
		strings.Replace(good, "enable-rcon=true", "enable-rcon=false", 1),
		strings.Replace(good, "rcon.password=test-only-password", "rcon.password=", 1),
		strings.Replace(good, "rcon.port=25575", "rcon\\u002Eport=25575", 1),
		strings.Replace(good, "rcon.port=25575", "\vrcon.port=25575", 1),
		good + "rcon.port=25576\n", good + "escaped=continued\\\n", good + "missing-separator\n",
		good + "escaped\\key=value\n", good + "rcon.password=test\\u0020password\n",
		strings.Replace(good, "rcon.password=test-only-password", "rcon.password=test-only-password\rrcon.port=25576", 1),
	} {
		if err := validateProperties([]byte(bad), 25565, 25575); err == nil {
			t.Fatal("accepted properties that bypass registered RCON filtering")
		}
	}
	if err := validateProperties(append([]byte(good), 0xff), 25565, 25575); err == nil {
		t.Fatal("accepted properties with invalid UTF-8")
	}
}

func TestAuditDiagnosticEscapesAndBoundsUntrustedPaths(t *testing.T) {
	text := safeDiagnostic(errors.New("untrusted\nforged-audit " + strings.Repeat("x", 2048)))
	if strings.Contains(text, "\n") || len(text) > 1100 {
		t.Fatal("audit diagnostic permits multiline or unbounded output")
	}
}

func TestReconfigurationNeverChangesIdentity(t *testing.T) {
	before := testInstance()
	for _, mutate := range []func(*model.Instance){
		func(i *model.Instance) { i.ID = "11111111111111111111111111111111" }, func(i *model.Instance) { i.Root = "/srv/adopt/other" }, func(i *model.Instance) { i.Port++ }, func(i *model.Instance) { i.RCONPort++ }, func(i *model.Instance) { i.Adopted = true },
	} {
		after := before
		mutate(&after)
		if unchangedIdentity(before, after) {
			t.Fatal("reconfiguration changed registered identity")
		}
	}
	after := before
	after.JavaPath = "/usr/lib/jvm/other-approved/bin/java"
	after.Jar = "updated.jar"
	after.MemoryMB = 4096
	if !unchangedIdentity(before, after) {
		t.Fatal("allowed runtime change rejected")
	}
}

func TestReconfigurationValidatesIdentityAdoptedRootAndStoppedState(t *testing.T) {
	m := manifest{Instance: testInstance()}
	r := &fakeRunner{handle: func(c runCall) ([]byte, error) {
		if c.args[1] == "--property=ActiveState" {
			return []byte("inactive\n"), nil
		}
		return []byte("0\n"), nil
	}}
	if err := validateReconfiguration(context.Background(), r, m, m.Instance); err != nil {
		t.Fatalf("unchanged stopped registration rejected: %v", err)
	}
	changed := m.Instance
	changed.Port++
	if err := validateReconfiguration(context.Background(), r, m, changed); err == nil {
		t.Fatal("changed registered identity accepted")
	}

	adopted := testDataManifest(t)
	adopted.Instance.Adopted = true
	if err := validateReconfiguration(context.Background(), r, adopted, adopted.Instance); err != nil {
		t.Fatalf("unchanged adopted root rejected: %v", err)
	}
	adopted.Inode++
	if err := verifyAdoptedRootIdentity(adopted.Instance.Root, adopted); err == nil {
		t.Fatal("replaced adopted root identity accepted")
	}
}

func TestReconfigurationRequiresInactiveUnitAndZeroPID(t *testing.T) {
	for _, tc := range []struct {
		name      string
		state     string
		pid       string
		stateErr  error
		pidErr    error
		wantError string
	}{
		{name: "inactive", state: "inactive\n", pid: "0\n"},
		{name: "failed", state: "failed\n", pid: "0\n"},
		{name: "active", state: "active\n", pid: "0\n", wantError: "reconfiguration requires a proven stopped unit"},
		{name: "state command error", stateErr: errors.New("state unavailable"), wantError: "reconfiguration requires a proven stopped unit"},
		{name: "running pid", state: "inactive\n", pid: "10\n", wantError: "reconfiguration requires no running Minecraft process"},
		{name: "pid command error", state: "inactive\n", pidErr: errors.New("pid unavailable"), wantError: "reconfiguration requires no running Minecraft process"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &fakeRunner{handle: func(c runCall) ([]byte, error) {
				if c.args[1] == "--property=ActiveState" {
					return []byte(tc.state), tc.stateErr
				}
				return []byte(tc.pid), tc.pidErr
			}}
			err := requireReconfigurationStopped(context.Background(), r, testID)
			if tc.wantError == "" && err != nil {
				t.Fatalf("stopped unit rejected: %v", err)
			}
			if tc.wantError != "" && (err == nil || err.Error() != tc.wantError) {
				t.Fatalf("stopped-state error = %v, want %q", err, tc.wantError)
			}
		})
	}
}

func TestPrepareManagedNormalizesStoppedTree(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires an isolated root fixture with CHOWN/DAC_OVERRIDE/FOWNER/FSETID capabilities")
	}
	dir := t.TempDir()
	if base := os.Getenv("NEC_TEST_ACL_DIR"); base != "" {
		var err error
		dir, err = os.MkdirTemp(base, "managed-acl-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
		})
	}
	path := filepath.Join(dir, "minecraft-created.properties")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(path, 1002, 1003); err != nil {
		if errors.Is(err, unix.EPERM) {
			t.Skip("container intentionally drops CHOWN capability")
		}
		t.Fatal(err)
	}
	if err := os.Chown(dir, 1001, 1003); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 256; i++ {
		extra := filepath.Join(dir, fmt.Sprintf("extra-%03d.dat", i))
		if err := os.WriteFile(extra, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chown(extra, 1002, 1003); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := prepareManaged(context.Background(), root, 1001, 1002, 1003, false); err != nil {
		t.Fatal(err)
	}
	if _, err := root.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := prepareManaged(context.Background(), root, 1001, 1002, 1003, true); err != nil {
		t.Fatal(err)
	}
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		t.Fatal(err)
	}
	if st.Uid != 1001 || st.Gid != 1003 || st.Mode&07777 != 0660 {
		t.Fatalf("managed file not normalized safely: %+v", st)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "fixture" {
		t.Fatal("permission preparation changed file contents")
	}
	if err := unix.Fstat(int(root.Fd()), &st); err != nil {
		t.Fatal(err)
	}
	if st.Uid != 1001 || st.Gid != 1003 || st.Mode&07777 != 02770 {
		t.Fatalf("managed root not normalized safely: %+v", st)
	}
	acl := make([]byte, 128)
	n, err := unix.Fgetxattr(int(root.Fd()), "system.posix_acl_default", acl)
	if err != nil || n != 44 {
		t.Fatalf("default ACL missing: %d %v", n, err)
	}
	if err := os.Link(path, filepath.Join(dir, "hardlink")); err != nil {
		t.Fatal(err)
	}
	if _, err := root.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := prepareManaged(context.Background(), root, 1001, 1002, 1003, false); err == nil {
		t.Fatal("hardlink accepted for root ownership normalization")
	}
	if err := os.Remove(filepath.Join(dir, "hardlink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/passwd", filepath.Join(dir, "symlink")); err != nil {
		t.Fatal(err)
	}
	if _, err := root.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := prepareManaged(context.Background(), root, 1001, 1002, 1003, false); err == nil {
		t.Fatal("symlink accepted for root traversal")
	}
}

func TestStoppedProofRefusesActiveOrOrphanProcesses(t *testing.T) {
	for _, state := range []string{"active\n", "activating\n", "deactivating\n"} {
		r := &fakeRunner{handle: func(c runCall) ([]byte, error) {
			if c.args[1] == "--property=MainPID" {
				return []byte("0\n"), nil
			}
			return []byte(state), nil
		}}
		if err := proveStopped(context.Background(), r, testID, uint32(os.Geteuid()), false); err == nil {
			t.Fatal("non-stopped unit accepted")
		}
	}
	if err := noInstanceProcesses(uint32(os.Geteuid())); err == nil {
		t.Fatal("current process was not detected as an orphan process")
	}
	if err := noInstanceProcesses(^uint32(0)); err != nil {
		t.Fatalf("unrelated process owner was detected: %v", err)
	}
}

func TestRootAndAccountAuthorization(t *testing.T) {
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		t.Skip("requires root identity in an isolated Linux test container")
	}
	if err := rootOnly(); err != nil {
		t.Fatal(err)
	}

	panel, err := user.Lookup("nobody")
	if err != nil {
		t.Skipf("test account unavailable: %v", err)
	}
	account, err := lookupAccount(panel.Username)
	if err != nil || account.uid == 0 || account.gid == 0 || !account.groups[account.gid] {
		t.Fatalf("unsafe panel account lookup: %+v, %v", account, err)
	}
	if _, err := lookupAccount("root"); err == nil || err.Error() != "service user must not be root" {
		t.Fatalf("root service account accepted: %v", err)
	}

	p := testPolicy()
	p.PanelUser = panel.Username
	t.Setenv("SUDO_UID", "")
	t.Setenv("SUDO_USER", "")
	if err := authorize(p, request{op: "start"}); err != nil {
		t.Fatalf("root authorization failed: %v", err)
	}
	t.Setenv("SUDO_UID", panel.Uid)
	t.Setenv("SUDO_USER", panel.Username)
	if err := authorize(p, request{op: "start"}); err != nil {
		t.Fatalf("configured panel authorization failed: %v", err)
	}
	t.Setenv("SUDO_USER", "different-user")
	if err := authorize(p, request{op: "start"}); err == nil {
		t.Fatal("mismatched sudo user was authorized")
	}
	t.Setenv("SUDO_UID", "1000")
	if err := authorize(p, request{op: "protect"}); err == nil {
		t.Fatal("panel sudo identity was authorized for independent protection")
	}
	t.Setenv("SUDO_UID", "0")
	if err := independentRoot(); err != nil {
		t.Fatalf("root administrator rejected: %v", err)
	}
}

func TestInstanceAccountChecksUseNoRealSystemCommands(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root identity in an isolated Linux test container")
	}
	if err := checkExecutable("/usr/sbin/groupadd"); err != nil {
		t.Skip("groupadd is unavailable")
	}
	if err := checkExecutable("/usr/sbin/usermod"); err != nil {
		t.Skip("usermod is unavailable")
	}
	panelUser, err := user.Lookup("nobody")
	if err != nil {
		t.Skipf("test account unavailable: %v", err)
	}
	panel, err := lookupAccount(panelUser.Username)
	if err != nil {
		t.Skipf("test account groups unavailable: %v", err)
	}
	if _, err := user.LookupGroup(panelUser.Username); err == nil {
		t.Skip("test account already has a same-name group")
	}

	p := testPolicy()
	p.PanelUser = panelUser.Username
	groupRunner := &fakeRunner{}
	mc := account{uid: panel.uid + 1, gid: panel.gid, groups: map[uint32]bool{panel.gid: true}}
	if _, err := ensurePanelGroupMembership(context.Background(), groupRunner, panelUser.Username, "nec-test", panel, mc); err != nil || len(groupRunner.calls) != 0 {
		t.Fatalf("existing panel group membership changed: calls=%+v err=%v", groupRunner.calls, err)
	}

	membershipRunner := &fakeRunner{}
	updated, err := ensurePanelGroupMembership(context.Background(), membershipRunner, panelUser.Username, "nec-test", account{uid: panel.uid}, panel)
	if err != nil || !updated.groups[panel.gid] || len(membershipRunner.calls) != 1 {
		t.Fatalf("fake group update did not reload membership: panel=%+v calls=%+v err=%v", updated, membershipRunner.calls, err)
	}
	if strings.Join(membershipRunner.calls[0].args, " ") != "--append --groups nec-test "+panelUser.Username {
		t.Fatalf("unexpected usermod arguments: %v", membershipRunner.calls[0].args)
	}

	creationRunner := &fakeRunner{}
	_, _, err = ensureInstanceAccount(context.Background(), creationRunner, p, panelUser.Username, account{uid: panel.uid + 1})
	if err == nil || err.Error() != "dedicated instance account has unexpected identity or supplementary groups" {
		t.Fatalf("shared system account passed dedicated-account checks: %v", err)
	}
	if len(creationRunner.calls) != 1 || creationRunner.calls[0].path != "/usr/sbin/groupadd" {
		t.Fatalf("fake account setup ran unexpected commands: %+v", creationRunner.calls)
	}
	if _, err := user.LookupGroup(panelUser.Username); err == nil {
		t.Fatal("fake runner unexpectedly created a system group")
	}
}

func TestDedicatedAccountGroupValidation(t *testing.T) {
	panel := account{uid: 1000}
	instance := account{uid: 1001, gid: 2000, groups: map[uint32]bool{2000: true}}
	for _, tc := range []struct {
		name    string
		panel   account
		mc      account
		groupID string
		valid   bool
	}{
		{name: "dedicated primary group", panel: panel, mc: instance, groupID: "2000", valid: true},
		{name: "wrong primary group", panel: panel, mc: instance, groupID: "2001"},
		{name: "shared panel identity", panel: account{uid: 1001}, mc: instance, groupID: "2000"},
		{name: "extra supplementary group", panel: panel, mc: account{uid: 1001, gid: 2000, groups: map[uint32]bool{2000: true, 2001: true}}, groupID: "2000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := validDedicatedAccountGroup(tc.panel, tc.mc, tc.groupID); got != tc.valid {
				t.Fatalf("dedicated group validation = %v, want %v", got, tc.valid)
			}
		})
	}
}

func TestRegisteredAccountMatchesStoredIdentity(t *testing.T) {
	m := manifest{UID: 1001, GID: 2000}
	a := account{uid: 1001, gid: 2000, groups: map[uint32]bool{2000: true}}
	if !registeredAccountMatches(a, m) {
		t.Fatal("matching registered account rejected")
	}
	for _, changed := range []account{
		{uid: 1002, gid: 2000, groups: map[uint32]bool{2000: true}},
		{uid: 1001, gid: 2001, groups: map[uint32]bool{2001: true}},
		{uid: 1001, gid: 2000, groups: map[uint32]bool{2000: true, 2001: true}},
	} {
		if registeredAccountMatches(changed, m) {
			t.Fatalf("changed account accepted: %+v", changed)
		}
	}
}

func TestAccountIDAndGroupValidation(t *testing.T) {
	for _, value := range []string{"", "0", "-1", "4294967296", "not-a-number"} {
		if _, err := parseServiceAccountID(value, "unsafe account ID"); err == nil || err.Error() != "unsafe account ID" {
			t.Errorf("accepted account ID %q: %v", value, err)
		}
	}
	groups, err := serviceAccountGroups([]string{"1001", "1002", "1001"}, 1000)
	if err != nil || len(groups) != 3 || !groups[1000] || !groups[1001] || !groups[1002] {
		t.Fatalf("unexpected service account groups: %v, %v", groups, err)
	}
	for _, id := range []string{"0", "4294967296", "invalid"} {
		if _, err := serviceAccountGroups([]string{id}, 1000); err == nil {
			t.Errorf("accepted unsafe group ID %q", id)
		}
	}
}

func TestLoadPolicyFromTrustedFixture(t *testing.T) {
	dir := rootOwnedTestDir(t)
	path := filepath.Join(dir, "runtime.json")
	valid := []byte(`{"panel_user":"nobody","managed_root":"/srv/new-empire/instances","adopt_roots":["/srv/adopt"],"java_paths":["/usr/lib/jvm/approved/bin/java"],"max_memory_mb":8192}`)
	if err := os.WriteFile(path, valid, 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadPolicyFrom(path)
	if err != nil || loaded.PanelUser != "nobody" {
		t.Fatalf("valid trusted policy rejected: %+v, %v", loaded, err)
	}
	if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPolicyFrom(path); err == nil {
		t.Fatal("invalid policy JSON accepted")
	}
	invalid := strings.Replace(string(valid), `"max_memory_mb":8192`, `"max_memory_mb":0`, 1)
	if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPolicyFrom(path); err == nil {
		t.Fatal("invalid policy values accepted")
	}
}

func TestEnsureAccountUsesInjectedRunnerForCreation(t *testing.T) {
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		t.Skip("requires root identity in an isolated Linux test container")
	}
	if err := checkExecutable("/usr/sbin/groupadd"); err != nil {
		t.Skip("groupadd is unavailable in the test image")
	}
	if err := checkExecutable("/usr/sbin/useradd"); err != nil {
		t.Skip("useradd is unavailable in the test image")
	}
	name := accountName(testID)
	if _, err := user.Lookup(name); err == nil {
		t.Skip("unique service test account already exists")
	}
	if _, err := user.LookupGroup(name); err == nil {
		t.Skip("unique service test group already exists")
	}
	p := testPolicy()
	p.PanelUser = "nobody"
	if _, err := user.Lookup(p.PanelUser); err != nil {
		t.Skipf("panel test account unavailable: %v", err)
	}
	r := &fakeRunner{}
	if _, _, err := ensureAccount(context.Background(), r, p, testID); err == nil {
		t.Fatal("fake account creation unexpectedly changed the system account database")
	}
	if len(r.calls) != 2 || r.calls[0].path != "/usr/sbin/groupadd" || r.calls[1].path != "/usr/sbin/useradd" {
		t.Fatalf("unexpected account creation calls: %#v", r.calls)
	}
}

func testDataManifest(t *testing.T) manifest {
	t.Helper()
	base := rootOwnedTestDir(t)
	rootPath := filepath.Join(base, "instance")
	if err := os.Mkdir(rootPath, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := dataDir(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	device, inode, err := identity(root)
	if closeErr := root.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	return manifest{
		Instance: model.Instance{Root: rootPath, Jar: "fabric-server-launch.jar", JavaPath: "/usr/bin/true", Port: 25565, RCONPort: 25575},
		Device:   device, Inode: inode, UID: 65534, GID: 65534,
	}
}

func TestVerifyDataChecksIdentityLauncherPermissionsAndJava(t *testing.T) {
	if _, err := os.Stat("/usr/bin/true"); err != nil {
		t.Skip("trusted test executable is unavailable")
	}
	m := testDataManifest(t)
	jar := filepath.Join(m.Instance.Root, m.Instance.Jar)
	if err := os.WriteFile(jar, []byte("fixture"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := verifyData(m); err != nil {
		t.Fatalf("valid registered data rejected: %v", err)
	}

	changedIdentity := m
	changedIdentity.Inode++
	if err := verifyData(changedIdentity); err == nil {
		t.Fatal("changed instance directory identity accepted")
	}
	if err := os.Chmod(jar, 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyData(m); err == nil {
		t.Fatal("launcher unreadable by instance user accepted")
	}
	if err := os.Remove(jar); err != nil {
		t.Fatal(err)
	}
	if err := verifyData(m); err == nil {
		t.Fatal("missing launcher accepted")
	}
}

func TestVerifyPropertiesRequiresBoundedMatchingFile(t *testing.T) {
	m := testDataManifest(t)
	path := filepath.Join(m.Instance.Root, "server.properties")
	valid := []byte("server-port=25565\nrcon.port=25575\nenable-rcon=true\nrcon.password=test-only-password\n")
	if err := os.WriteFile(path, valid, 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyProperties(m); err != nil {
		t.Fatalf("valid registered properties rejected: %v", err)
	}
	if err := os.WriteFile(path, append(valid, []byte("server-port=25566\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyProperties(m); err == nil {
		t.Fatal("duplicate or mismatched port accepted")
	}
	if err := os.WriteFile(path, make([]byte, maxJSON+1), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyProperties(m); err == nil {
		t.Fatal("oversized server.properties accepted")
	}
}

func TestLoadManifestFailsClosedWhenRegistryIsAbsent(t *testing.T) {
	if _, err := os.Lstat(manifestDir); err == nil {
		t.Skip("refusing to inspect an installed service registry")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	_, err := loadManifest(testPolicy(), testID)
	if err == nil || err.Error() != "instance is not root-registered; run install-service from an administrator shell" {
		t.Fatalf("missing registration did not fail closed: %v", err)
	}
}

func TestPrepareRegisteredFailsClosedWhenRegistryIsAbsent(t *testing.T) {
	if _, err := os.Lstat(filepath.Dir(configPath)); err == nil {
		t.Skip("refusing to touch an installed service registry")
	}
	if _, err := prepareRegistered(context.Background(), testPolicy(), manifest{Instance: testInstance()}, false); err == nil {
		t.Fatal("preparation proceeded without a registry lock")
	}
}

func TestRuntimeOperationsFailClosedWhenPolicyIsMissing(t *testing.T) {
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		t.Skip("requires root identity in an isolated Linux test container")
	}
	if _, err := os.Lstat(configPath); err == nil {
		t.Skip("refusing to inspect an installed runtime policy")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	t.Run("runtime", func(t *testing.T) {
		if err := runPlatform(context.Background(), request{op: "panel-update"}, bytes.NewReader(nil), &bytes.Buffer{}); err == nil {
			t.Fatal("runtime operation proceeded without a policy")
		}
	})
	t.Run("provision", func(t *testing.T) {
		if err := provisionPlatform(context.Background(), bytes.NewReader(nil), request{op: "provision"}); err == nil {
			t.Fatal("provisioning proceeded without a policy")
		}
	})
	t.Run("authorized provision routing", func(t *testing.T) {
		panel, err := user.Lookup("nobody")
		if err != nil {
			t.Skipf("test panel account unavailable: %v", err)
		}
		p := testPolicy()
		p.PanelUser = panel.Username
		if err := runPlatformWithPolicy(context.Background(), p, request{op: "provision"}, bytes.NewReader(nil), &bytes.Buffer{}); err == nil {
			t.Fatal("provision route proceeded without a policy")
		}
	})
}

type recordingRuntimeJournal struct {
	notices []string
	failAt  int
}

func (j *recordingRuntimeJournal) Notice(message string) error {
	j.notices = append(j.notices, message)
	if len(j.notices) == j.failAt {
		return errors.New("journal unavailable")
	}
	return nil
}

func TestRunAuditedRuntimePreservesRequestAndOutcome(t *testing.T) {
	req := request{op: "start", id: testID}
	operationErr := errors.New("unsafe\noperation detail")
	for _, tc := range []struct {
		name        string
		failAt      int
		operation   error
		wantErr     string
		wantNotices []string
		wantRuns    int
	}{
		{name: "success", wantNotices: []string{"requested start " + testID, "succeeded start " + testID}, wantRuns: 1},
		{name: "operation failure", operation: operationErr, wantErr: operationErr.Error(), wantNotices: []string{"requested start " + testID, "failed " + safeDiagnostic(operationErr) + " start " + testID}, wantRuns: 1},
		{name: "request audit failure", failAt: 1, wantErr: "privileged audit write failed", wantNotices: []string{"requested start " + testID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journal := &recordingRuntimeJournal{failAt: tc.failAt}
			runs := 0
			err := runAuditedRuntime(req, journal, func() error {
				runs++
				return tc.operation
			})
			if runs != tc.wantRuns {
				t.Fatalf("operation runs = %d, want %d", runs, tc.wantRuns)
			}
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || err.Error() != tc.wantErr) {
				t.Fatalf("operation error = %v, want %q", err, tc.wantErr)
			}
			if strings.Join(journal.notices, "\x00") != strings.Join(tc.wantNotices, "\x00") {
				t.Fatalf("audit notices = %#v, want %#v", journal.notices, tc.wantNotices)
			}
		})
	}
}

func TestRuntimeHelpersPreserveExecutableAndDispatchRouting(t *testing.T) {
	for operation, path := range map[string]string{
		"start": nft, "restart": nft, "protect": nft, "logs": journalctl,
		"status": systemctl, "panel-update": systemctl,
	} {
		if got, want := checkRuntimeExecutables(operation), checkExecutable(path); (got == nil) != (want == nil) || got != nil && got.Error() != want.Error() {
			t.Errorf("%s executable result = %v, want %v", operation, got, want)
		}
	}

	m := manifest{Instance: testInstance()}
	prepared, skip, err := prepareRuntimeInstance(context.Background(), testPolicy(), request{op: "start"}, m)
	if err != nil || skip || prepared != m {
		t.Fatalf("unrelated operation was prepared: %+v, %v, %v", prepared, skip, err)
	}

	var output bytes.Buffer
	r := &fakeRunner{handle: func(runCall) ([]byte, error) { return []byte("queued"), nil }}
	if err := dispatchRuntimeOperation(context.Background(), testPolicy(), r, request{op: "panel-update"}, manifest{}, &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "queued" || len(r.calls) != 1 || strings.Join(r.calls[0].args, " ") != "start --no-block new-empire-update.service" {
		t.Fatalf("panel update route changed: output=%q calls=%#v", output.String(), r.calls)
	}
}

func TestRunPlatformWithPolicyRejectsMismatchedPanelBeforeRuntime(t *testing.T) {
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		t.Skip("requires root identity in an isolated Linux test container")
	}
	panel, err := user.Lookup("nobody")
	if err != nil {
		t.Skipf("test panel account unavailable: %v", err)
	}
	p := testPolicy()
	p.PanelUser = panel.Username
	t.Setenv("SUDO_UID", panel.Uid)
	t.Setenv("SUDO_USER", "different-user")
	if err := runPlatformWithPolicy(context.Background(), p, request{op: "panel-update"}, bytes.NewReader(nil), &bytes.Buffer{}); err == nil {
		t.Fatal("mismatched panel identity reached runtime handling")
	}
}

func TestPrepareLoadedRegistrationPreservesStopAndGuardChecks(t *testing.T) {
	if _, err := user.Lookup("nobody"); err != nil {
		t.Skipf("test panel account unavailable: %v", err)
	}
	m := testDataManifest(t)
	m.Instance.ID = testID
	m.Instance.Adopted = true
	m.Instance.MemoryMB = 2048
	m.UID, m.GID = ^uint32(0), ^uint32(0)
	if err := os.Chmod(m.Instance.Root, 0777); err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(m.Instance.Root, m.Instance.Jar)
	if err := os.WriteFile(launcher, []byte("fixture"), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(launcher, 0666); err != nil {
		t.Fatal(err)
	}
	properties := filepath.Join(m.Instance.Root, "server.properties")
	if err := os.WriteFile(properties, []byte("server-port=25565\nrcon.port=25575\nenable-rcon=true\nrcon.password=test-only-password\n"), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(properties, 0666); err != nil {
		t.Fatal(err)
	}
	p := testPolicy()
	p.PanelUser = "nobody"
	unit := fmt.Sprintf("{ path=%s ; argv[]=%s -Xms256M -Xmx%dM -jar ./%s nogui ; ignore_errors=no ; pid=0 ; }\n", m.Instance.JavaPath, m.Instance.JavaPath, m.Instance.MemoryMB, m.Instance.Jar)
	r := &fakeRunner{handle: func(c runCall) ([]byte, error) {
		if len(c.args) > 2 && c.args[1] == "--property=MainPID" {
			return []byte("0\n"), nil
		}
		if len(c.args) > 2 && c.args[1] == "--property=ActiveState" {
			return []byte("inactive\n"), nil
		}
		if len(c.args) > 2 && c.args[1] == "--property=ExecStart" {
			return []byte(unit), nil
		}
		return nil, fmt.Errorf("unexpected command: %v", c.args)
	}}
	for _, guard := range []bool{false, true} {
		loaded, err := prepareLoadedRegistration(context.Background(), r, p, m, guard)
		if err != nil || loaded != m {
			t.Fatalf("registered preparation changed valid state (guard=%v): %+v, %v", guard, loaded, err)
		}
	}
	blocked := &fakeRunner{handle: func(runCall) ([]byte, error) { return []byte("1\n"), nil }}
	if _, err := prepareLoadedRegistration(context.Background(), blocked, p, m, true); err == nil {
		t.Fatal("running unit was prepared")
	}
}

func TestDecodeRegisteredManifestValidatesIdentityAndInstance(t *testing.T) {
	base := manifest{Instance: testInstance(), Device: 1, Inode: 2, UID: 1001, GID: 1002}
	data, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := decodeRegisteredManifest(testPolicy(), testID, data)
	if err != nil || loaded != base {
		t.Fatalf("valid manifest rejected: %+v, %v", loaded, err)
	}
	for name, mutate := range map[string]func(*manifest){
		"id":       func(m *manifest) { m.Instance.ID = "11111111111111111111111111111111" },
		"uid":      func(m *manifest) { m.UID = 0 },
		"gid":      func(m *manifest) { m.GID = 0 },
		"inode":    func(m *manifest) { m.Inode = 0 },
		"instance": func(m *manifest) { m.Instance.Root = "/etc" },
	} {
		t.Run(name, func(t *testing.T) {
			changed := base
			mutate(&changed)
			data, err := json.Marshal(changed)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := decodeRegisteredManifest(testPolicy(), testID, data); err == nil {
				t.Fatal("invalid manifest accepted")
			}
		})
	}
	if _, err := decodeRegisteredManifest(testPolicy(), testID, []byte("{")); err == nil {
		t.Fatal("malformed manifest accepted")
	}
}

func TestLoadManifestAtUsesTrustedFixturePaths(t *testing.T) {
	if _, err := user.Lookup(accountName(testID)); err == nil {
		t.Skip("refusing to depend on an installed instance account")
	}
	dir := rootOwnedTestDir(t)
	manifestPath := filepath.Join(dir, testID+".json")
	unitPath := filepath.Join(dir, unitName(testID))
	m := manifest{Instance: testInstance(), Device: 1, Inode: 2, UID: 1001, GID: 1002}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unitPath, renderUnit(m.Instance), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadManifestAt(testPolicy(), testID, manifestPath, unitPath); err == nil || err.Error() != "instance account no longer matches its registration" {
		t.Fatalf("unregistered account result changed: %v", err)
	}
	if err := os.WriteFile(manifestPath, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadManifestAt(testPolicy(), testID, manifestPath, unitPath); err == nil {
		t.Fatal("malformed trusted manifest accepted")
	}
}

func TestVerifyRegisteredUnitRequiresExactContents(t *testing.T) {
	dir := rootOwnedTestDir(t)
	path := filepath.Join(dir, unitName(testID))
	m := manifest{Instance: testInstance()}
	if err := os.WriteFile(path, renderUnit(m.Instance), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyRegisteredUnit(path, m); err != nil {
		t.Fatalf("registered unit rejected: %v", err)
	}
	if err := os.WriteFile(path, []byte("changed unit"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyRegisteredUnit(path, m); err == nil {
		t.Fatal("changed unit accepted")
	}
}

func TestCheckConflictsAtPreservesRegistrationRules(t *testing.T) {
	instance := testInstance()
	prefixCollisionID := instance.ID[:24] + "ffffffff"
	other := instance
	other.ID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	other.Root = "/srv/other/instance"
	other.Port = 25566
	other.RCONPort = 25576

	for _, tc := range []struct {
		name      string
		populate  func(*testing.T, string)
		who       *account
		wantError string
	}{
		{name: "empty store"},
		{name: "prepared registration ignored", populate: func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, ".prepared-"+testID), 0700); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "identical registration", populate: func(t *testing.T, dir string) {
			writeConflictFixture(t, dir, instance.ID+".json", manifest{Instance: instance})
		}},
		{name: "changed identical ID", populate: func(t *testing.T, dir string) {
			changed := instance
			changed.Name = "changed"
			writeConflictFixture(t, dir, instance.ID+".json", manifest{Instance: changed})
		}, wantError: "instance already registered differently; stop and review it offline"},
		{name: "mismatched manifest name", populate: func(t *testing.T, dir string) {
			writeConflictFixture(t, dir, other.ID+".json", manifest{Instance: instance})
		}, wantError: "invalid entry in instance manifest store"},
		{name: "malformed manifest", populate: func(t *testing.T, dir string) {
			if err := os.WriteFile(filepath.Join(dir, other.ID+".json"), []byte("{"), 0600); err != nil {
				t.Fatal(err)
			}
		}, wantError: "invalid, duplicate, or excessively nested JSON fields"},
		{name: "unexpected directory", populate: func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "unexpected"), 0700); err != nil {
				t.Fatal(err)
			}
		}, wantError: "unexpected directory in instance manifest store"},
		{name: "account collision", populate: func(t *testing.T, dir string) {
			writeConflictFixture(t, dir, other.ID+".json", manifest{Instance: other, UID: 5000})
		}, who: &account{uid: 5000}, wantError: "instance account/group identity conflicts with a registered instance"},
		{name: "account name prefix collision", populate: func(t *testing.T, dir string) {
			colliding := other
			colliding.ID = prefixCollisionID
			writeConflictFixture(t, dir, colliding.ID+".json", manifest{Instance: colliding})
		}, wantError: "instance account prefix collision; choose a new instance ID"},
		{name: "overlapping data root", populate: func(t *testing.T, dir string) {
			conflicting := other
			conflicting.Root = instance.Root + "/nested"
			writeConflictFixture(t, dir, conflicting.ID+".json", manifest{Instance: conflicting})
		}, wantError: "instance data root or TCP ports conflict with a registered instance"},
		{name: "port collision", populate: func(t *testing.T, dir string) {
			conflicting := other
			conflicting.Port = instance.RCONPort
			writeConflictFixture(t, dir, conflicting.ID+".json", manifest{Instance: conflicting})
		}, wantError: "instance data root or TCP ports conflict with a registered instance"},
		{name: "unrelated registration", populate: func(t *testing.T, dir string) {
			writeConflictFixture(t, dir, other.ID+".json", manifest{Instance: other, UID: 5000, GID: 5000})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := rootOwnedTestDir(t)
			dir := filepath.Join(base, "instances")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if tc.populate != nil {
				tc.populate(t, dir)
			}
			err := checkConflictsAt(instance, tc.who, dir)
			if tc.wantError == "" && err != nil {
				t.Fatalf("unexpected conflict: %v", err)
			}
			if tc.wantError != "" && (err == nil || err.Error() != tc.wantError) {
				t.Fatalf("conflict error = %v, want %q", err, tc.wantError)
			}
		})
	}
}

func writeConflictFixture(t *testing.T, dir, name string, value manifest) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareInstancePreservesAdoptedAndNormalizesManagedRoot(t *testing.T) {
	panel, err := lookupAccount("nobody")
	if err != nil {
		t.Skipf("test panel account unavailable: %v", err)
	}
	p := testPolicy()
	p.PanelUser = "nobody"

	managed := testDataManifest(t)
	managed.UID, managed.GID = 1001, 1002
	if err := os.Chown(managed.Instance.Root, int(panel.uid), int(panel.gid)); err != nil {
		t.Fatal(err)
	}
	prepared, err := prepareInstance(context.Background(), p, managed)
	if err != nil {
		t.Fatalf("managed instance preparation failed: %v", err)
	}
	var managedRoot unix.Stat_t
	if err := unix.Stat(managed.Instance.Root, &managedRoot); err != nil {
		t.Fatal(err)
	}
	if prepared.Device == 0 || prepared.Inode == 0 || managedRoot.Uid != panel.uid || managedRoot.Gid != managed.GID || managedRoot.Mode&07777 != 02770 {
		t.Fatalf("managed identity/permissions not normalized: manifest=%+v stat=%+v", prepared, managedRoot)
	}

	adopted := testDataManifest(t)
	if err := os.Chmod(adopted.Instance.Root, 0777); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(adopted.Instance.Root, "existing.properties")
	if err := os.WriteFile(file, []byte("fixture"), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0666); err != nil {
		t.Fatal(err)
	}
	adopted.Instance.Adopted = true
	adopted.UID, adopted.GID = 1001, 1002
	root, err := dataDir(adopted.Instance.Root)
	if err != nil {
		t.Fatal(err)
	}
	adopted.Device, adopted.Inode, err = identity(root)
	root.Close()
	if err != nil {
		t.Fatal(err)
	}
	prepared, err = prepareInstance(context.Background(), p, adopted)
	if err != nil {
		t.Fatalf("valid adopted instance changed: %v", err)
	}
	if prepared.Device != adopted.Device || prepared.Inode != adopted.Inode {
		t.Fatalf("adopted identity changed: before=%+v after=%+v", adopted, prepared)
	}
	adopted.Inode++
	if _, err := prepareInstance(context.Background(), p, adopted); err == nil {
		t.Fatal("changed adopted identity accepted")
	}
}

func TestLoadedUnitMustUseRegisteredJavaArguments(t *testing.T) {
	i := testInstance()
	good := "{ path=" + i.JavaPath + " ; argv[]=" + i.JavaPath + " -Xms256M -Xmx2048M -jar ./" + i.Jar + " nogui ; ignore_errors=no ; pid=0 ; }\n"
	for _, text := range []string{good, strings.Replace(good, "-Xmx2048M", "-Xmx4096M", 1), strings.Replace(good, i.JavaPath, "/bin/sh", 1)} {
		r := &fakeRunner{handle: func(runCall) ([]byte, error) { return []byte(text), nil }}
		err := verifyLoadedCommand(context.Background(), r, manifest{Instance: i})
		if (text == good) != (err == nil) {
			t.Fatalf("unexpected loaded-command acceptance: %v", err)
		}
	}
}

func TestTrustedFileRejectsWritableFile(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "untrusted")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Chmod(0666); err != nil {
		t.Fatal(err)
	}
	if err := checkTrusted(f, false); err == nil {
		t.Fatal("group/world writable privileged file accepted")
	}
}

func TestTrustedDirectoryRejectsSymlinkAndWritableAncestors(t *testing.T) {
	dir := rootOwnedTestDir(t)
	trusted, err := trustedDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	trusted.Close()
	linked := filepath.Join(dir, "linked")
	if err := os.Symlink("/etc", linked); err != nil {
		t.Fatal(err)
	}
	if f, err := trustedDir(linked); err == nil {
		f.Close()
		t.Fatal("symlink directory accepted")
	}
	writable := filepath.Join(dir, "writable")
	if err := os.Mkdir(writable, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(writable, 0777); err != nil {
		t.Fatal(err)
	}
	if f, err := trustedDir(writable); err == nil {
		f.Close()
		t.Fatal("group/world-writable directory accepted")
	}
	if f, err := trustedDir(dir + "/../etc"); err == nil {
		f.Close()
		t.Fatal("non-canonical directory path accepted")
	}
}

func TestTrustedFilesystemHelpers(t *testing.T) {
	dir := rootOwnedTestDir(t)
	instance := filepath.Join(dir, "instance")
	if err := os.Mkdir(instance, 0700); err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(instance, "launcher.jar")
	if err := os.WriteFile(launcher, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(launcher, 0755); err != nil {
		t.Fatal(err)
	}
	if err := checkExecutable(launcher); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(launcher, 0644); err != nil {
		t.Fatal(err)
	}
	if err := checkExecutable(launcher); err == nil {
		t.Fatal("non-executable trusted file accepted")
	}
	if err := os.Chmod(launcher, 0755); err != nil {
		t.Fatal(err)
	}
	data, err := readTrusted(launcher)
	if err != nil || string(data) != "fixture" {
		t.Fatalf("read trusted file: %q %v", data, err)
	}
	if _, err := readTrusted(filepath.Join(instance, "missing")); err == nil {
		t.Fatal("missing trusted file accepted")
	}
	root, err := dataDir(instance)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	f, err := launcherFile(root, "launcher.jar")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if err := os.Symlink(launcher, filepath.Join(instance, "linked.jar")); err != nil {
		t.Fatal(err)
	}
	if f, err := launcherFile(root, "linked.jar"); err == nil {
		f.Close()
		t.Fatal("launcher traversal followed a symlink")
	}
	if err := os.Symlink(instance, filepath.Join(dir, "linked-instance")); err != nil {
		t.Fatal(err)
	}
	if _, err := dataDir(filepath.Join(dir, "linked-instance")); err == nil {
		t.Fatal("instance root symlink accepted")
	}
}

func TestEnsureManagedRootOnlyChangesNewDirectories(t *testing.T) {
	dir := rootOwnedTestDir(t)
	path := filepath.Join(dir, "created")
	f, err := ensureManagedRoot(path, 65534, 65534)
	if err != nil {
		t.Fatal(err)
	}
	var created unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &created); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if created.Uid != 65534 || created.Gid != 65534 || created.Mode&07777 != 02770 {
		t.Fatalf("created managed root identity/mode = uid %d gid %d mode %#o", created.Uid, created.Gid, created.Mode&07777)
	}

	existing := filepath.Join(dir, "existing")
	if err := os.Mkdir(existing, 0700); err != nil {
		t.Fatal(err)
	}
	var before unix.Stat_t
	if err := unix.Stat(existing, &before); err != nil {
		t.Fatal(err)
	}
	if f, err := ensureManagedRoot(existing, 65534, 65534); err == nil {
		f.Close()
		t.Fatal("existing root with a different owner was accepted")
	}
	var after unix.Stat_t
	if err := unix.Stat(existing, &after); err != nil {
		t.Fatal(err)
	}
	if after.Uid != before.Uid || after.Gid != before.Gid || after.Mode&07777 != before.Mode&07777 {
		t.Fatalf("existing managed root was changed: before=%+v after=%+v", before, after)
	}
}

func TestRootFileWritesAreIdempotentAndRejectEscapes(t *testing.T) {
	dir := rootOwnedTestDir(t)
	path := filepath.Join(dir, "registration.json")
	if err := writeExclusive(filepath.Join(dir, "missing", "registration.json"), []byte("new"), 0600); err == nil {
		t.Fatal("registration under a missing directory was written")
	}
	if err := writeExclusive(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeExclusive(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeExclusive(path, []byte("different"), 0600); err == nil {
		t.Fatal("changed registration silently replaced")
	}
	if err := atomicWriteTrusted(path, []byte("prepared"), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := readTrusted(path)
	if err != nil || !bytes.Equal(data, []byte("prepared")) {
		t.Fatalf("atomic registration update: %q %v", data, err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := atomicWriteTrusted(link, []byte("escape"), 0600); err == nil {
		t.Fatal("root write followed a symlink")
	}
	data, err = readTrusted(path)
	if err != nil || string(data) != "prepared" {
		t.Fatal("symlink target changed")
	}
}

func TestLockRegistryFailsClosedWhenNotInstalled(t *testing.T) {
	registryDir := filepath.Dir(configPath)
	if _, err := os.Lstat(registryDir); err == nil {
		t.Skip("refusing to touch an installed service registry")
	}
	if f, err := lockRegistry(); err == nil {
		f.Close()
		t.Fatal("lock registry unexpectedly exists")
	}
}

func TestLockRegistryCreatesPrivateLockInTrustedDirectory(t *testing.T) {
	registryDir := rootOwnedTestDir(t)
	lock, err := lockRegistryIn(registryDir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()

	info, err := lock.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		t.Fatalf("registry lock has unsafe type or permissions: %v", info.Mode())
	}
}
