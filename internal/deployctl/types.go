package deployctl

import (
	"path/filepath"
	"strings"
	"time"
)

type BumpType string

const (
	BumpPatch BumpType = "patch"
	BumpMinor BumpType = "minor"
	BumpMajor BumpType = "major"
)

func (b BumpType) Next() BumpType {
	switch b {
	case BumpPatch:
		return BumpMinor
	case BumpMinor:
		return BumpMajor
	default:
		return BumpPatch
	}
}

type DeployType string

const (
	DeployRapid    DeployType = "rapid"
	DeployOfficial DeployType = "official"
)

func (d DeployType) Next() DeployType {
	if d == DeployRapid {
		return DeployOfficial
	}
	return DeployRapid
}

type ReleaseConfig struct {
	DefaultRapidPreset RapidPreset
	GitLabStatus       GitLabStatusConfig
}

func DefaultReleaseConfig() ReleaseConfig {
	return ReleaseConfig{
		DefaultRapidPreset: RapidPresetTest,
		GitLabStatus: GitLabStatusConfig{
			Timeout: 8 * time.Second,
		},
	}
}

type RapidPreset string

const (
	RapidPresetTest RapidPreset = "test"
	RapidPresetDev  RapidPreset = "dev"
	RapidPresetProd RapidPreset = "prod"
)

func NormalizeRapidPreset(value string) RapidPreset {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ptest", "test":
		return RapidPresetTest
	case "pdev", "dev":
		return RapidPresetDev
	case "pprod", "prod":
		return RapidPresetProd
	default:
		return RapidPresetTest
	}
}

func (r RapidPreset) PushOptions() []string {
	switch r {
	case RapidPresetDev:
		return []string{`ci.variable=RELEASE_DEV=true`}
	case RapidPresetProd:
		return []string{`ci.variable=RELEASE_PROD=true`}
	default:
		return []string{`ci.variable=RELEASE_TEST=true`}
	}
}

func (r RapidPreset) Next() RapidPreset {
	switch r {
	case RapidPresetTest:
		return RapidPresetDev
	case RapidPresetDev:
		return RapidPresetProd
	default:
		return RapidPresetTest
	}
}

type GitLabStatusConfig struct {
	Enabled bool
	APIURL  string
	Token   string
	Timeout time.Duration
}

type GitLabPipelineStatus struct {
	Status     string
	WebURL     string
	Ref        string
	SHA        string
	PipelineID int
}

type Project struct {
	Path           string
	RelPath        string
	Name           string
	BuildFile      string
	GitStatus      string
	CurrentVersion string
	NextVersion    string
	Bump           BumpType
	Deploy         DeployType
	RapidPreset    RapidPreset
	Selected       bool
	Pipeline       string
	PipelineURL    string
	LastError      string
}

func (p Project) RelDir() string {
	dir := filepath.Dir(p.RelPath)
	if dir == "." {
		return ""
	}
	return dir
}

type RowKind int

const (
	FolderRow RowKind = iota
	ProjectRow
)

type Row struct {
	Kind         RowKind
	Name         string
	RelPath      string
	Depth        int
	ProjectIndex int
}
