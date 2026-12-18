package modrinth

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const maxFabricMetadataBytes = 1 << 20

type fabricModMetadata struct {
	SchemaVersion int                        `json:"schemaVersion"`
	ID            string                     `json:"id"`
	Environment   string                     `json:"environment"`
	Depends       map[string]json.RawMessage `json:"depends"`
	Breaks        map[string]json.RawMessage `json:"breaks"`
}

type fabricVersion struct {
	components []uint64
	prerelease []string
	hasPre     bool
	preFloor   bool
}

// VerifyFabricArtifact inspects the declared Fabric Loader requirements without
// executing the downloaded JAR.
func VerifyFabricArtifact(ctx context.Context, root *os.Root, name string, target Target) error {
	if err := target.Validate(); err != nil {
		return err
	}
	file, info, err := openRegular(root, name)
	if err != nil {
		return err
	}
	defer file.Close()
	archive, err := zip.NewReader(file, info.Size())
	if err != nil || len(archive.File) > 10000 {
		return errors.New("staged mod is not a supported bounded Fabric JAR")
	}
	var metadataFile *zip.File
	for _, entry := range archive.File {
		if entry.Name != "fabric.mod.json" {
			continue
		}
		if metadataFile != nil {
			return errors.New("Fabric JAR has duplicate fabric.mod.json entries")
		}
		metadataFile = entry
	}
	if metadataFile == nil || metadataFile.UncompressedSize64 > maxFabricMetadataBytes {
		return errors.New("Fabric JAR has no bounded root fabric.mod.json")
	}
	reader, err := metadataFile.Open()
	if err != nil {
		return err
	}
	raw, readErr := io.ReadAll(io.LimitReader(reader, maxFabricMetadataBytes+1))
	closeErr := reader.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		return err
	}
	if len(raw) > maxFabricMetadataBytes {
		return errors.New("Fabric JAR metadata exceeds the size limit")
	}
	var metadata fabricModMetadata
	if err := json.Unmarshal(raw, &metadata); err != nil || metadata.SchemaVersion != 1 || metadata.ID == "" {
		return errors.New("Fabric JAR metadata has an invalid schema or identity")
	}
	if metadata.Environment != "" && metadata.Environment != "*" && metadata.Environment != "server" {
		return fmt.Errorf("Fabric mod %s declares a non-server environment (%s)", metadata.ID, metadata.Environment)
	}
	if requirements, exists := metadata.Depends["fabricloader"]; exists {
		match, err := fabricDependencyMatches(requirements, target.LoaderVersion)
		if err != nil {
			return fmt.Errorf("Fabric mod %s has an unsupported Fabric Loader requirement: %w", metadata.ID, err)
		}
		if !match {
			return fmt.Errorf("Fabric mod %s requires a different Fabric Loader than %s", metadata.ID, target.LoaderVersion)
		}
	}
	if restrictions, exists := metadata.Breaks["fabricloader"]; exists {
		match, err := fabricDependencyMatches(restrictions, target.LoaderVersion)
		if err != nil {
			return fmt.Errorf("Fabric mod %s has an unsupported Fabric Loader conflict: %w", metadata.ID, err)
		}
		if match {
			return fmt.Errorf("Fabric mod %s declares Fabric Loader %s incompatible", metadata.ID, target.LoaderVersion)
		}
	}
	return ctx.Err()
}

func fabricDependencyMatches(raw json.RawMessage, version string) (bool, error) {
	var one string
	if err := json.Unmarshal(raw, &one); err == nil {
		return fabricVersionMatches(version, one)
	}
	var alternatives []string
	if err := json.Unmarshal(raw, &alternatives); err != nil || len(alternatives) == 0 {
		return false, errors.New("dependency constraint must be a nonempty string or list of strings")
	}
	for _, alternative := range alternatives {
		match, err := fabricVersionMatches(version, alternative)
		if err != nil {
			return false, err
		}
		if match {
			return true, nil
		}
	}
	return false, nil
}

func fabricVersionMatches(version, expression string) (bool, error) {
	if len(version) > 128 || len(expression) > 4096 {
		return false, errors.New("version range exceeds its size limit")
	}
	if strings.TrimSpace(expression) == "*" {
		return true, nil
	}
	for _, alternative := range strings.Split(expression, "||") {
		match, err := fabricVersionClauseMatches(version, alternative)
		if err != nil {
			return false, err
		}
		if match {
			return true, nil
		}
	}
	return false, nil
}

func fabricVersionClauseMatches(version, expression string) (bool, error) {
	terms := strings.Fields(strings.ReplaceAll(expression, ",", " "))
	if len(terms) == 0 {
		return false, errors.New("version range is empty")
	}
	for _, term := range terms {
		if term == "*" {
			continue
		}
		operator, bound := fabricConstraint(term)
		if bound == "" {
			return false, fmt.Errorf("invalid version range term %q", term)
		}
		if operator == "" && strings.ContainsAny(term, "!<>") {
			return false, fmt.Errorf("unsupported version range term %q", term)
		}
		if wildcardFabricVersion(bound) {
			if operator != "" {
				return false, fmt.Errorf("wildcard version range term %q has an operator", term)
			}
			match, err := fabricWildcardMatches(version, bound)
			if err != nil || !match {
				return match, err
			}
			continue
		}
		if operator == "" || operator == "=" || operator == "==" {
			if version == bound {
				continue
			}
		}
		actual, actualErr := parseFabricVersion(version)
		expected, expectedErr := parseFabricVersion(bound)
		if actualErr != nil || expectedErr != nil {
			if operator == "" || operator == "=" || operator == "==" {
				return false, nil
			}
			return false, fmt.Errorf("cannot compare non-semver version range term %q", term)
		}
		comparison := compareFabricVersions(actual, expected)
		switch operator {
		case "", "=", "==":
			if comparison != 0 {
				return false, nil
			}
		case ">":
			if comparison <= 0 {
				return false, nil
			}
		case ">=":
			if comparison < 0 {
				return false, nil
			}
		case "<":
			if comparison >= 0 {
				return false, nil
			}
		case "<=":
			if comparison > 0 {
				return false, nil
			}
		case "~", "^":
			if comparison < 0 {
				return false, nil
			}
			upper := fabricUpperBound(expected, operator)
			if compareFabricVersions(actual, upper) >= 0 {
				return false, nil
			}
		default:
			return false, fmt.Errorf("unsupported version range operator %q", operator)
		}
	}
	return true, nil
}

func fabricConstraint(term string) (string, string) {
	for _, operator := range []string{"==", ">=", "<=", ">", "<", "=", "~", "^"} {
		if strings.HasPrefix(term, operator) {
			return operator, strings.TrimPrefix(term, operator)
		}
	}
	return "", term
}

func wildcardFabricVersion(version string) bool {
	return strings.ContainsAny(version, "xX*")
}

func fabricWildcardMatches(version, pattern string) (bool, error) {
	actual, err := parseFabricVersion(version)
	if err != nil {
		return false, err
	}
	parts := strings.Split(pattern, ".")
	prefix := []uint64{}
	wildcard := false
	for _, part := range parts {
		if part == "*" || strings.EqualFold(part, "x") {
			wildcard = true
			continue
		}
		if wildcard {
			return false, fmt.Errorf("wildcards must be trailing in version range %q", pattern)
		}
		value, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return false, fmt.Errorf("invalid wildcard version range %q", pattern)
		}
		prefix = append(prefix, value)
	}
	if !wildcard {
		return false, fmt.Errorf("invalid wildcard version range %q", pattern)
	}
	for index, expected := range prefix {
		if versionComponent(actual, index) != expected {
			return false, nil
		}
	}
	return true, nil
}

func parseFabricVersion(raw string) (fabricVersion, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return fabricVersion{}, errors.New("version is empty")
	}
	if index := strings.IndexByte(value, '+'); index >= 0 {
		value = value[:index]
	}
	core := value
	preFloor := false
	prerelease := []string(nil)
	hasPre := false
	if strings.HasSuffix(core, "-") {
		core = strings.TrimSuffix(core, "-")
		preFloor, hasPre = true, true
	} else if index := strings.IndexByte(core, '-'); index >= 0 {
		prerelease = strings.Split(core[index+1:], ".")
		core, hasPre = core[:index], true
		if len(prerelease) == 0 {
			return fabricVersion{}, errors.New("invalid prerelease version")
		}
		for _, part := range prerelease {
			if part == "" {
				return fabricVersion{}, errors.New("invalid prerelease version")
			}
		}
	}
	components := strings.Split(core, ".")
	if len(components) == 0 || len(components) > 16 {
		return fabricVersion{}, errors.New("version has an unsupported component count")
	}
	numbers := make([]uint64, len(components))
	for index, component := range components {
		if component == "" {
			return fabricVersion{}, errors.New("version has an empty component")
		}
		value, err := strconv.ParseUint(component, 10, 64)
		if err != nil {
			return fabricVersion{}, errors.New("version is not an extended semver number")
		}
		numbers[index] = value
	}
	return fabricVersion{components: numbers, prerelease: prerelease, hasPre: hasPre, preFloor: preFloor}, nil
}

func versionComponent(version fabricVersion, index int) uint64 {
	if index >= len(version.components) {
		return 0
	}
	return version.components[index]
}

func compareFabricVersions(left, right fabricVersion) int {
	components := max(len(left.components), len(right.components))
	for index := range components {
		a, b := versionComponent(left, index), versionComponent(right, index)
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
	}
	if left.preFloor || right.preFloor {
		switch {
		case left.preFloor && right.preFloor:
			return 0
		case left.preFloor:
			return -1
		default:
			return 1
		}
	}
	if left.hasPre != right.hasPre {
		if left.hasPre {
			return -1
		}
		return 1
	}
	for index := 0; index < min(len(left.prerelease), len(right.prerelease)); index++ {
		a, aErr := strconv.ParseUint(left.prerelease[index], 10, 64)
		b, bErr := strconv.ParseUint(right.prerelease[index], 10, 64)
		switch {
		case aErr == nil && bErr == nil && a < b:
			return -1
		case aErr == nil && bErr == nil && a > b:
			return 1
		case aErr == nil && bErr != nil:
			return -1
		case aErr != nil && bErr == nil:
			return 1
		default:
			if comparison := strings.Compare(left.prerelease[index], right.prerelease[index]); comparison != 0 {
				return comparison
			}
		}
	}
	if len(left.prerelease) < len(right.prerelease) {
		return -1
	}
	if len(left.prerelease) > len(right.prerelease) {
		return 1
	}
	return 0
}

func fabricUpperBound(version fabricVersion, operator string) fabricVersion {
	upper := fabricVersion{components: append([]uint64(nil), version.components...), hasPre: true, preFloor: true}
	increment := 0
	if operator == "~" && len(upper.components) > 1 {
		increment = 1
	}
	upper.components[increment]++
	for index := increment + 1; index < len(upper.components); index++ {
		upper.components[index] = 0
	}
	return upper
}
