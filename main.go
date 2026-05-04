package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"deployctl/internal/deployctl"
)

func main() {
	root := flag.String("root", deployctl.DefaultRoot(), "root folder to scan for Git/Gradle projects")
	rapidPreset := flag.String("rapid-preset", "test", "default rapid deploy preset for newly discovered projects: test, dev, or prod")
	gitlabStatus := flag.Bool("gitlab-status", false, "fetch GitLab CI pipeline status for each project")
	gitlabAPIURL := flag.String("gitlab-api-url", os.Getenv("GITLAB_API_URL"), "GitLab API base URL, for example https://gitlab.example.com/api/v4")
	gitlabToken := flag.String("gitlab-token", os.Getenv("GITLAB_TOKEN"), "GitLab personal access token for API access")
	flag.Parse()

	cfg := deployctl.DefaultReleaseConfig()
	cfg.DefaultRapidPreset = deployctl.NormalizeRapidPreset(*rapidPreset)
	cfg.GitLabStatus.Enabled = *gitlabStatus
	cfg.GitLabStatus.APIURL = *gitlabAPIURL
	cfg.GitLabStatus.Token = *gitlabToken

	model := deployctl.NewModel(*root, cfg)
	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "deployctl failed: %v\n", err)
		os.Exit(1)
	}
}
