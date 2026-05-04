package deployctl

import (
	"encoding/json"
	"fmt"
	"net/http"
	neturl "net/url"
	"strings"
	"sync"
	"time"
)

func augmentGitLabPipelineStatus(projects []Project, cfg GitLabStatusConfig) {
	if len(projects) == 0 {
		return
	}

	workers := 4
	if workers > len(projects) {
		workers = len(projects)
	}

	type result struct {
		index  int
		status GitLabPipelineStatus
		err    error
	}

	jobs := make(chan int)
	results := make(chan result, len(projects))
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				status, err := fetchGitLabPipelineStatus(projects[idx].Path, cfg)
				results <- result{index: idx, status: status, err: err}
			}
		}()
	}

	go func() {
		for i := range projects {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	for res := range results {
		if res.err != nil || res.status.Status == "" {
			projects[res.index].Pipeline = "n/a"
			projects[res.index].PipelineURL = ""
			continue
		}
		projects[res.index].Pipeline = res.status.Status
		projects[res.index].PipelineURL = res.status.WebURL
	}
}

func fetchGitLabPipelineStatus(projectPath string, cfg GitLabStatusConfig) (GitLabPipelineStatus, error) {
	remoteURL, err := runGit(projectPath, cfg.timeoutOrDefault(), "remote", "get-url", "origin")
	if err != nil {
		return GitLabPipelineStatus{}, err
	}

	remote, err := parseGitLabRemote(remoteURL, cfg.APIURL)
	if err != nil {
		return GitLabPipelineStatus{}, err
	}

	branch, err := runGit(projectPath, cfg.timeoutOrDefault(), "branch", "--show-current")
	if err != nil {
		branch = ""
	}

	endpoint := remote.APIBaseURL + "/projects/" + neturl.PathEscape(remote.ProjectPath) + "/pipelines/latest"
	if strings.TrimSpace(branch) != "" {
		endpoint += "?ref=" + neturl.QueryEscape(strings.TrimSpace(branch))
	}

	client := &http.Client{Timeout: cfg.timeoutOrDefault()}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return GitLabPipelineStatus{}, err
	}
	if strings.TrimSpace(cfg.Token) != "" {
		req.Header.Set("PRIVATE-TOKEN", cfg.Token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return GitLabPipelineStatus{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GitLabPipelineStatus{}, fmt.Errorf("gitlab pipeline status lookup returned %s", resp.Status)
	}

	var payload struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
		Ref    string `json:"ref"`
		SHA    string `json:"sha"`
		WebURL string `json:"web_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return GitLabPipelineStatus{}, err
	}

	return GitLabPipelineStatus{
		Status:     strings.ToLower(strings.TrimSpace(payload.Status)),
		WebURL:     payload.WebURL,
		Ref:        payload.Ref,
		SHA:        payload.SHA,
		PipelineID: payload.ID,
	}, nil
}

type gitLabRemote struct {
	APIBaseURL  string
	ProjectPath string
}

func parseGitLabRemote(remoteURL, apiURL string) (gitLabRemote, error) {
	trimmed := strings.TrimSpace(remoteURL)
	trimmed = strings.TrimSuffix(trimmed, ".git")
	trimmed = strings.TrimSpace(trimmed)
	if trimmed == "" {
		return gitLabRemote{}, fmt.Errorf("empty remote url")
	}

	if parsed, err := neturl.Parse(trimmed); err == nil && parsed.Scheme != "" {
		if parsed.Host == "" {
			return gitLabRemote{}, fmt.Errorf("remote url missing host")
		}
		projectPath := strings.TrimPrefix(parsed.Path, "/")
		if projectPath == "" {
			return gitLabRemote{}, fmt.Errorf("remote url missing project path")
		}
		return gitLabRemote{
			APIBaseURL:  normalizeGitLabAPIURL(apiURL, parsed.Host),
			ProjectPath: projectPath,
		}, nil
	}

	if at := strings.LastIndex(trimmed, "@"); at >= 0 {
		colon := strings.Index(trimmed[at+1:], ":")
		if colon < 0 {
			return gitLabRemote{}, fmt.Errorf("unsupported remote url %q", remoteURL)
		}
		host := trimmed[at+1 : at+1+colon]
		projectPath := strings.TrimPrefix(trimmed[at+1+colon+1:], "/")
		if host == "" || projectPath == "" {
			return gitLabRemote{}, fmt.Errorf("unsupported remote url %q", remoteURL)
		}
		return gitLabRemote{
			APIBaseURL:  normalizeGitLabAPIURL(apiURL, host),
			ProjectPath: projectPath,
		}, nil
	}

	return gitLabRemote{}, fmt.Errorf("unsupported remote url %q", remoteURL)
}

func normalizeGitLabAPIURL(apiURL, host string) string {
	if strings.TrimSpace(apiURL) != "" {
		trimmed := strings.TrimRight(strings.TrimSpace(apiURL), "/")
		if strings.HasSuffix(trimmed, "/api/v4") {
			return trimmed
		}
		return trimmed + "/api/v4"
	}
	return "https://" + host + "/api/v4"
}

func (cfg GitLabStatusConfig) timeoutOrDefault() time.Duration {
	if cfg.Timeout > 0 {
		return cfg.Timeout
	}
	return 8 * time.Second
}
