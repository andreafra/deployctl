package deployctl

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func GitStatus(path string) string {
	output, err := runGit(path, 10*time.Second, "status", "--porcelain")
	if err != nil {
		return "git error"
	}
	if strings.TrimSpace(output) == "" {
		return "clean"
	}
	return "dirty"
}

func ReleaseProject(project Project) error {
	if project.NextVersion == "" {
		return fmt.Errorf("next version is empty")
	}

	if err := WriteGradleVersion(project.BuildFile, project.NextVersion); err != nil {
		return err
	}

	buildFile := project.BuildFile
	if rel, err := filepath.Rel(project.Path, project.BuildFile); err == nil {
		buildFile = rel
	}
	if _, err := runGit(project.Path, 30*time.Second, "add", buildFile); err != nil {
		return err
	}
	if _, err := runGit(project.Path, 30*time.Second, "commit", "-m", "chore: bump version to "+project.NextVersion); err != nil {
		return err
	}

	switch project.Deploy {
	case DeployOfficial:
		tag := "v" + project.NextVersion
		if _, err := runGit(project.Path, 30*time.Second, "tag", "-a", tag, "-m", "Release "+tag); err != nil {
			return err
		}
		if _, err := runGit(project.Path, 2*time.Minute, "push"); err != nil {
			return err
		}
		if _, err := runGit(project.Path, 2*time.Minute, "push", "--tags"); err != nil {
			return err
		}
	default:
		args := []string{"push"}
		for _, option := range project.RapidPreset.PushOptions() {
			if strings.TrimSpace(option) == "" {
				continue
			}
			args = append(args, "-o", option)
		}
		if _, err := runGit(project.Path, 2*time.Minute, args...); err != nil {
			return err
		}
	}

	return nil
}

func runGit(path string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", path}, args...)...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := strings.TrimSpace(stdout.String() + stderr.String())
	if ctx.Err() == context.DeadlineExceeded {
		return output, fmt.Errorf("git %s timed out", strings.Join(args, " "))
	}
	if err != nil {
		if output == "" {
			output = err.Error()
		}
		return output, fmt.Errorf("git %s failed: %s", strings.Join(args, " "), output)
	}
	return output, nil
}
