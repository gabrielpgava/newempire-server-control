//go:build linux

package servicehelper

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

func validateProperties(data []byte, gamePort, rconPort int) error {
	if !utf8.Valid(data) {
		return invalidServerProperties()
	}
	props, err := parseServerProperties(data)
	if err != nil {
		return err
	}
	if !hasRequiredServerProperties(props, gamePort, rconPort) || hasEscapedSecurityProperty(props) {
		return invalidServerProperties()
	}
	return nil
}

func parseServerProperties(data []byte) (map[string]string, error) {
	props := map[string]string{}
	text := strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\r", "\n")
	for _, line := range strings.Split(text, "\n") {
		if err := addServerProperty(line, props); err != nil {
			return nil, err
		}
	}
	return props, nil
}

func addServerProperty(line string, props map[string]string) error {
	line = strings.TrimLeft(strings.TrimSuffix(line, "\r"), " \t\f")
	if isIgnorableServerPropertyLine(line) {
		return nil
	}
	if strings.HasSuffix(line, "\\") {
		return invalidServerProperties()
	}
	index := strings.IndexAny(line, "=: \t\f")
	if index < 1 {
		return invalidServerProperties()
	}
	key := line[:index]
	if strings.Contains(key, "\\") {
		return invalidServerProperties()
	}
	value := strings.TrimLeft(line[index:], " \t\f")
	if strings.HasPrefix(value, "=") || strings.HasPrefix(value, ":") {
		value = strings.TrimLeft(value[1:], " \t\f")
	}
	if _, exists := props[key]; exists {
		return invalidServerProperties()
	}
	props[key] = value
	return nil
}

func isIgnorableServerPropertyLine(line string) bool {
	return line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!")
}

func hasRequiredServerProperties(props map[string]string, gamePort, rconPort int) bool {
	return props["server-port"] == strconv.Itoa(gamePort) &&
		props["rcon.port"] == strconv.Itoa(rconPort) &&
		props["enable-rcon"] == "true" &&
		strings.TrimSpace(props["rcon.password"]) != ""
}

func hasEscapedSecurityProperty(props map[string]string) bool {
	for _, key := range []string{"server-port", "rcon.port", "enable-rcon", "rcon.password"} {
		if strings.Contains(props[key], "\\") {
			return true
		}
	}
	return false
}

func invalidServerProperties() error {
	return errors.New("server.properties must explicitly enable RCON with a password and match the registered game/RCON ports; escaped keys, continuations, and duplicate keys are not supported")
}

func verifyProperties(m manifest) error {
	root, err := dataDir(m.Instance.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	f, err := launcherFile(root, "server.properties")
	if err != nil {
		return errors.New("server.properties must be a regular file without symlinks")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxJSON+1))
	if err != nil || len(data) > maxJSON {
		return errors.New("server.properties could not be read within its 64 KiB limit")
	}
	return validateProperties(data, m.Instance.Port, m.Instance.RCONPort)
}
