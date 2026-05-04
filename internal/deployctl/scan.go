package deployctl

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func DefaultRoot() string {
	const localGit = `C:\Localgit`
	if info, err := os.Stat(localGit); err == nil && info.IsDir() {
		return localGit
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func ScanProjects(root string, previous map[string]Project, cfg ReleaseConfig) ([]Project, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	projects := make([]Project, 0)
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}

		name := entry.Name()
		if shouldSkipDir(name) && path != root {
			return filepath.SkipDir
		}

		buildFile := gradleBuildFile(path)
		if buildFile == "" || !hasGitDir(path) {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}

		project := Project{
			Path:        path,
			RelPath:     rel,
			Name:        filepath.Base(path),
			BuildFile:   buildFile,
			GitStatus:   GitStatus(path),
			Bump:        BumpPatch,
			Deploy:      DeployRapid,
			RapidPreset: cfg.DefaultRapidPreset,
			Pipeline:    "n/a",
		}

		if old, ok := previous[path]; ok {
			project.Selected = old.Selected
			project.Bump = old.Bump
			project.Deploy = old.Deploy
			project.RapidPreset = old.RapidPreset
			project.Pipeline = old.Pipeline
			project.PipelineURL = old.PipelineURL
			project.LastError = old.LastError
		}

		if version, err := ReadGradleVersion(buildFile); err == nil {
			project.CurrentVersion = version
			project.NextVersion, _ = BumpVersion(version, project.Bump)
		} else {
			project.CurrentVersion = "unknown"
			project.NextVersion = "unknown"
			project.LastError = err.Error()
		}

		projects = append(projects, project)
		return filepath.SkipDir
	})
	if err != nil {
		return nil, err
	}

	if cfg.GitLabStatus.Enabled {
		augmentGitLabPipelineStatus(projects, cfg.GitLabStatus)
	}

	sort.Slice(projects, func(i, j int) bool {
		return strings.ToLower(projects[i].RelPath) < strings.ToLower(projects[j].RelPath)
	})
	return projects, nil
}

func BuildRows(projects []Project) []Row {
	rows := make([]Row, 0, len(projects)*2)
	seenFolders := map[string]bool{}

	for index, project := range projects {
		relDir := project.RelDir()
		if relDir != "" {
			parts := splitPath(relDir)
			for depth := range parts {
				prefix := filepath.Join(parts[:depth+1]...)
				if seenFolders[prefix] {
					continue
				}
				seenFolders[prefix] = true
				rows = append(rows, Row{
					Kind:         FolderRow,
					Name:         parts[depth],
					RelPath:      prefix,
					Depth:        depth,
					ProjectIndex: -1,
				})
			}
		}

		rows = append(rows, Row{
			Kind:         ProjectRow,
			Name:         project.Name,
			RelPath:      project.RelPath,
			Depth:        len(splitPath(relDir)),
			ProjectIndex: index,
		})
	}

	return rows
}

func hasGitDir(path string) bool {
	info, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil && info.IsDir()
}

func gradleBuildFile(path string) string {
	candidates := []string{
		filepath.Join(path, "build.gradle"),
		filepath.Join(path, "build.gradle.kts"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

func shouldSkipDir(name string) bool {
	switch strings.ToLower(name) {
	case ".git", ".gradle", "build", "node_modules", "target", "out", ".idea", ".vscode":
		return true
	default:
		return false
	}
}

func splitPath(path string) []string {
	if path == "" || path == "." {
		return nil
	}
	return strings.FieldsFunc(path, func(r rune) bool {
		return r == filepath.Separator || r == '/' || r == '\\'
	})
}
