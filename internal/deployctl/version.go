package deployctl

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var gradleVersionRE = regexp.MustCompile(`(?m)^(\s*version\s*=?\s*)(["'])v?(\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?)(["'])`)

func ReadGradleVersion(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	match := gradleVersionRE.FindSubmatch(content)
	if match == nil {
		return "", fmt.Errorf("no semver version declaration found")
	}

	core, err := semverCore(string(match[3]))
	if err != nil {
		return "", err
	}
	return core, nil
}

func WriteGradleVersion(path, next string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	replaced := false
	updated := gradleVersionRE.ReplaceAllFunc(content, func(match []byte) []byte {
		if replaced {
			return match
		}
		parts := gradleVersionRE.FindSubmatch(match)
		if parts == nil {
			return match
		}
		replaced = true
		quote := string(parts[2])
		return []byte(string(parts[1]) + quote + next + quote)
	})
	if !replaced {
		return fmt.Errorf("no semver version declaration found")
	}

	return os.WriteFile(path, updated, 0o644)
}

func BumpVersion(current string, bump BumpType) (string, error) {
	core, err := semverCore(current)
	if err != nil {
		return "", err
	}

	parts := strings.Split(core, ".")
	major, _ := strconv.Atoi(parts[0])
	minor, _ := strconv.Atoi(parts[1])
	patch, _ := strconv.Atoi(parts[2])

	switch bump {
	case BumpMajor:
		major++
		minor = 0
		patch = 0
	case BumpMinor:
		minor++
		patch = 0
	default:
		patch++
	}

	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
}

func semverCore(version string) (string, error) {
	trimmed := strings.TrimPrefix(strings.TrimSpace(version), "v")
	parts := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == '-' || r == '+'
	})
	if len(parts) == 0 {
		return "", fmt.Errorf("invalid semver %q", version)
	}

	core := parts[0]
	nums := strings.Split(core, ".")
	if len(nums) != 3 {
		return "", fmt.Errorf("invalid semver %q", version)
	}
	for _, num := range nums {
		if _, err := strconv.Atoi(num); err != nil {
			return "", fmt.Errorf("invalid semver %q", version)
		}
	}
	return core, nil
}
