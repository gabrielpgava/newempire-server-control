package servicehelper

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

const (
	configPath   = "/etc/new-empire-control/runtime.json"
	manifestDir  = "/etc/new-empire-control/instances"
	unitDir      = "/etc/systemd/system"
	controlPath  = "/opt/new-empire-control/control"
	systemctl    = "/usr/bin/systemctl"
	journalctl   = "/usr/bin/journalctl"
	nft          = "/usr/sbin/nft"
	maxJSON      = 64 << 10
	maxOutput    = 4 << 20
	statusFields = "ActiveState,SubState,MainPID,MemoryCurrent,CPUUsageNSec,ExecMainStartTimestampMonotonic"
)

var (
	safePath    = regexp.MustCompile(`^/[A-Za-z0-9_./-]+$`)
	safeJar     = regexp.MustCompile(`^[A-Za-z0-9_./-]+\.jar$`)
	safeUser    = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,30}$`)
	safeVersion = regexp.MustCompile(`^[A-Za-z0-9_.+-]{1,128}$`)
)

type policy struct {
	PanelUser   string   `json:"panel_user"`
	ManagedRoot string   `json:"managed_root"`
	AdoptRoots  []string `json:"adopt_roots"`
	JavaPaths   []string `json:"java_paths"`
	MaxMemoryMB int      `json:"max_memory_mb"`
}

type manifest struct {
	Instance model.Instance `json:"instance"`
	Device   uint64         `json:"device"`
	Inode    uint64         `json:"inode"`
	UID      uint32         `json:"uid"`
	GID      uint32         `json:"gid"`
}

type request struct {
	op      string
	id      string
	stageID string
	lines   int
}

func parseRequest(args []string) (request, error) {
	if len(args) == 1 && (args[0] == "panel-update" || args[0] == "provision") {
		return request{op: args[0]}, nil
	}
	return parseInstanceRequest(args)
}

func parseInstanceRequest(args []string) (request, error) {
	if len(args) < 2 || !model.ValidID(args[1]) {
		return request{}, errors.New("expected an operation and a 32-character lowercase hexadecimal instance ID")
	}
	r := request{op: args[0], id: args[1], lines: 200}
	if err := validateRequestArguments(&r, args); err != nil {
		return request{}, err
	}
	return r, nil
}

func validateRequestArguments(r *request, args []string) error {
	switch r.op {
	case "start", "stop", "restart", "status", "protect", "prepare", "reconfigure", "backup-capture":
		if len(args) != 2 {
			return errors.New("operation does not accept additional arguments")
		}
	case "restore-commit":
		if len(args) != 3 || !model.ValidID(args[2]) {
			return errors.New("restore-commit requires a 32-character lowercase hexadecimal stage ID")
		}
		r.stageID = args[2]
	case "logs":
		return parseLogLineCount(r, args)
	default:
		return errors.New("unsupported runtime operation")
	}
	return nil
}

func parseLogLineCount(r *request, args []string) error {
	if len(args) > 3 {
		return errors.New("logs accepts only an optional line count")
	}
	if len(args) == 2 {
		return nil
	}
	n, err := strconv.Atoi(args[2])
	if err != nil || n < 1 || n > 1000 || strconv.Itoa(n) != args[2] {
		return errors.New("log line count must be an integer from 1 to 1000")
	}
	r.lines = n
	return nil
}

func decode(r io.Reader, dst any) error {
	b, err := io.ReadAll(io.LimitReader(r, maxJSON+1))
	if err != nil {
		return err
	}
	if len(b) > maxJSON {
		return errors.New("JSON exceeds 64 KiB")
	}
	keys := json.NewDecoder(strings.NewReader(string(b)))
	if err := uniqueJSONKeys(keys, 0); err != nil {
		return errors.New("invalid, duplicate, or excessively nested JSON fields")
	}
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return errors.New("invalid or unknown JSON fields")
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("expected exactly one JSON object")
	}
	return nil
}

func uniqueJSONKeys(d *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("JSON depth exceeded")
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	if delim == '{' {
		return uniqueJSONObjectKeys(d, depth)
	}
	if delim == '[' {
		return uniqueJSONArrayValues(d, depth)
	}
	return nil
}

func uniqueJSONObjectKeys(d *json.Decoder, depth int) error {
	seen := map[string]bool{}
	for d.More() {
		if err := readUniqueJSONKey(d, seen); err != nil {
			return err
		}
		if err := uniqueJSONKeys(d, depth+1); err != nil {
			return err
		}
	}
	return consumeJSONClosingToken(d)
}

func uniqueJSONArrayValues(d *json.Decoder, depth int) error {
	for d.More() {
		if err := uniqueJSONKeys(d, depth+1); err != nil {
			return err
		}
	}
	return consumeJSONClosingToken(d)
}

func readUniqueJSONKey(d *json.Decoder, seen map[string]bool) error {
	key, err := d.Token()
	if err != nil {
		return err
	}
	name, ok := key.(string)
	if !ok {
		return errors.New("invalid key")
	}
	name = strings.ToLower(name)
	if seen[name] {
		return errors.New("duplicate key")
	}
	seen[name] = true
	return nil
}

func consumeJSONClosingToken(d *json.Decoder) error {
	_, err := d.Token()
	return err
}

func cleanPath(path string) bool {
	return len(path) <= 4096 && path != "/" && safePath.MatchString(path) && filepath.Clean(path) == path
}

func within(root, path string) bool {
	return path == root || strings.HasPrefix(path, root+"/")
}

func (p policy) validate() error {
	if !safeUser.MatchString(p.PanelUser) || p.PanelUser == "root" {
		return errors.New("panel_user must name a non-root service account")
	}
	if p.MaxMemoryMB < 256 || p.MaxMemoryMB > 1<<20 {
		return errors.New("max_memory_mb must be between 256 and 1048576")
	}
	if len(p.JavaPaths) == 0 || len(p.JavaPaths) > 32 || len(p.AdoptRoots) > 32 {
		return errors.New("configure 1–32 exact java_paths and at most 32 adopt_roots")
	}
	if err := validatePolicyRoots(p.ManagedRoot, p.AdoptRoots); err != nil {
		return err
	}
	return validateJavaPaths(p.JavaPaths)
}

func validatePolicyRoots(managedRoot string, adoptRoots []string) error {
	roots := append([]string{managedRoot}, adoptRoots...)
	for i, root := range roots {
		if err := validatePolicyRoot(root); err != nil {
			return err
		}
		if err := validatePolicyRootOverlap(root, roots[:i]); err != nil {
			return err
		}
	}
	return nil
}

func validatePolicyRoot(root string) error {
	if !cleanPath(root) {
		return errors.New("data roots must be canonical absolute paths without special characters")
	}
	for _, reserved := range []string{"/etc", "/usr", "/opt", "/bin", "/sbin", "/proc", "/sys", "/dev", "/run", "/tmp", "/var/tmp", "/root", "/home", "/var/lib/new-empire-control"} {
		if within(reserved, root) || within(root, reserved) {
			return errors.New("data roots must not overlap protected system or panel directories")
		}
	}
	return nil
}

func validatePolicyRootOverlap(root string, priorRoots []string) error {
	for _, other := range priorRoots {
		if within(root, other) || within(other, root) {
			return errors.New("managed and adoption roots must not overlap")
		}
	}
	return nil
}

func validateJavaPaths(paths []string) error {
	seen := make(map[string]bool)
	for _, path := range paths {
		if !cleanPath(path) || seen[path] {
			return errors.New("java_paths must contain distinct canonical absolute executable paths")
		}
		seen[path] = true
	}
	return nil
}

func validateInstance(p policy, i model.Instance) error {
	if err := validateInstanceIdentity(i); err != nil {
		return err
	}
	if err := validateInstanceName(i.Name); err != nil {
		return err
	}
	if err := validateInstanceVersions(i); err != nil {
		return err
	}
	if err := validateInstanceRoot(p, i); err != nil {
		return err
	}
	if err := validateInstanceJavaPath(p.JavaPaths, i.JavaPath); err != nil {
		return err
	}
	if err := validateInstanceJar(i.Jar); err != nil {
		return err
	}
	if err := validateInstanceMemory(p.MaxMemoryMB, i.MemoryMB); err != nil {
		return err
	}
	return validateInstancePorts(i.Port, i.RCONPort)
}

func validateInstanceIdentity(i model.Instance) error {
	if !model.ValidID(i.ID) || !i.EULA {
		return errors.New("instance requires a valid ID and explicit EULA acceptance")
	}
	return nil
}

func validateInstanceName(name string) error {
	if !utf8.ValidString(name) {
		return errors.New("instance name must be 1–128 printable characters")
	}
	runes := []rune(name)
	if len(runes) == 0 || len(runes) > 128 || strings.IndexFunc(name, unicode.IsControl) >= 0 || strings.TrimSpace(name) == "" {
		return errors.New("instance name must be 1–128 printable characters")
	}
	return nil
}

func validateInstanceVersions(i model.Instance) error {
	if !safeVersion.MatchString(i.MinecraftVersion) || !safeVersion.MatchString(i.LoaderVersion) || i.CreatedAt.IsZero() {
		return errors.New("instance requires explicit Minecraft/Fabric versions and creation time")
	}
	return nil
}

func validateInstanceRoot(p policy, i model.Instance) error {
	if !cleanPath(i.Root) {
		return errors.New("instance root must be a canonical absolute path without special characters")
	}
	if i.Adopted {
		if !withinAdoptRoot(i.Root, p.AdoptRoots) {
			return errors.New("adopted instance is outside configured adoption roots")
		}
	} else if i.Root != filepath.Join(p.ManagedRoot, i.ID) {
		return errors.New("managed instance root must be managed_root/ID")
	}
	return nil
}

func withinAdoptRoot(instanceRoot string, adoptRoots []string) bool {
	for _, root := range adoptRoots {
		if instanceRoot != root && within(root, instanceRoot) {
			return true
		}
	}
	return false
}

func validateInstanceJavaPath(javaPaths []string, javaPath string) error {
	for _, path := range javaPaths {
		if javaPath == path {
			return nil
		}
	}
	return errors.New("Java executable is not explicitly allowlisted")
}

func validateInstanceJar(jar string) error {
	if len(jar) > 1024 || !safeJar.MatchString(jar) || filepath.IsAbs(jar) || filepath.Clean(jar) != jar || strings.HasPrefix(jar, "../") {
		return errors.New("launcher must be a safe relative .jar path")
	}
	return nil
}

func validateInstanceMemory(maxMemoryMB, memoryMB int) error {
	if memoryMB < 256 || memoryMB > maxMemoryMB {
		return errors.New("instance memory is outside root-approved limits")
	}
	return nil
}

func validateInstancePorts(port, rconPort int) error {
	if port < 1024 || port > 65535 || rconPort < 1024 || rconPort > 65535 || port == rconPort {
		return errors.New("game and RCON ports must be distinct unprivileged TCP ports")
	}
	return nil
}

func unitName(id string) string { return "nec-mc-" + id + ".service" }

// Linux account names are limited to 31 portable characters; registrations reject prefix collisions.
func accountName(id string) string { return "nec-mc-" + id[:24] }

func renderUnit(i model.Instance) []byte {
	unitExtra := ""
	restartPolicy := "Restart=no"
	if i.AutoRestartOnCrash {
		unitExtra = "StartLimitIntervalSec=300\nStartLimitBurst=3\n"
		restartPolicy = "Restart=on-failure\nRestartSec=10s"
	}
	return []byte(fmt.Sprintf(`[Unit]
Description=New Empire Minecraft instance %s
After=network.target
%s
[Service]
Type=simple
User=%s
Group=%s
WorkingDirectory=%s
ExecStartPre=+%s runtime-helper protect %s
ExecStart=%s -Xms256M -Xmx%dM -jar ./%s nogui
KillSignal=SIGTERM
KillMode=control-group
TimeoutStopSec=120s
SendSIGKILL=no
%s
UMask=0007
NoNewPrivileges=yes
CapabilityBoundingSet=
AmbientCapabilities=
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=%s
PrivateTmp=yes
PrivateDevices=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
ProtectClock=yes
ProtectHostname=yes
ProtectProc=invisible
RestrictSUIDSGID=yes
RestrictRealtime=yes
RestrictNamespaces=yes
LockPersonality=yes
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6 AF_NETLINK
SystemCallArchitectures=native
MemoryAccounting=yes
MemoryMax=%dM
MemorySwapMax=0
CPUAccounting=yes
TasksMax=512
LimitNOFILE=65536
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`, i.ID, unitExtra, accountName(i.ID), accountName(i.ID), i.Root, controlPath, i.ID, i.JavaPath, i.MemoryMB, i.Jar, restartPolicy, i.Root, i.MemoryMB+1024))
}
