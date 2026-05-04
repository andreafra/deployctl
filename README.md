# deployctl

`deployctl` is a Windows-first terminal UI for releasing many local Git/Gradle projects from one screen.

It scans a root folder such as `C:\Localgit`, finds Git repositories with `build.gradle` or `build.gradle.kts`, shows their status in a table, lets you select projects or whole folders, computes the next version, and performs either a rapid deploy or an official release.

## What It Does

- Scans a root directory for Git + Gradle projects
- Groups nested projects under parent folders
- Shows Git status, current version, next version, deploy mode, environment, and pipeline status
- Lets you bulk-select projects by folder
- Bumps Gradle versions using semver rules
- Commits version bumps with `chore: bump version to <version>`
- Runs rapid deploy pushes with GitLab CI variables
- Runs official releases with Git tag + push flow
- Optionally reads GitLab pipeline status for each repository

## Requirements

- Windows PowerShell or Windows Terminal
- Go installed
- Git installed and available on `PATH`
- Local repositories checked out on disk

## Build

```powershell
go build ./...
```

## Run

Default scan:

```powershell
go run . -root C:\Localgit
```

Build an executable and run it:

```powershell
go build -o deployctl.exe .
.\deployctl.exe -root C:\Localgit
```

If `C:\Localgit` exists, it is also the default root:

```powershell
go run .
```

## Table Model

Each row is either:

- a folder row
- a project row

Folder rows let you select or deselect all projects under that folder. Project rows show:

- `Project`
- `Git status`
- `Current version`
- `Bump`
- `Next version`
- `Deploy type`
- `Environment`
- `Pipeline`

## Keyboard Shortcuts

- `Up` / `Down`: move between visible rows
- `Left` / `Right`: move between columns
- `Space`: select or deselect the current project or folder
- `/`: search rows by project name, folder name, path, status, version, environment, or pipeline text
- `b`: cycle version bump: `patch` -> `minor` -> `major`
- `d`: cycle deploy type: `rapid` -> `official`
- `e`: cycle rapid environment: `test` -> `dev` -> `prod`
- `Enter`: execute release for all selected projects
- `r`: refresh the scan
- `?`: expand or collapse footer help
- `q` / `Esc`: quit

Search mode:

- Type after `/` to filter rows
- `Backspace` / `Delete`: remove characters
- `Enter`: keep the current filter and exit search mode
- `Esc`: exit search mode

## Version Bumping

Supported files:

- `build.gradle`
- `build.gradle.kts`

Semver rules:

- `patch`: increment patch
- `minor`: increment minor and reset patch
- `major`: increment major and reset minor and patch

Example:

- `1.2.3` + `patch` -> `1.2.4`
- `1.2.3` + `minor` -> `1.3.0`
- `1.2.3` + `major` -> `2.0.0`

## Release Modes

### Rapid Deploy

Rapid deploy uses the environment selected on each project row.

Mapping:

- `test` -> `ci.variable=RELEASE_TEST=true`
- `dev` -> `ci.variable=RELEASE_DEV=true`
- `prod` -> `ci.variable=RELEASE_PROD=true`

Example push:

```powershell
git push -o ci.variable=RELEASE_TEST=true
```

### Official Release

Official release performs:

```powershell
git tag -a v<version> -m "Release v<version>"
git push
git push --tags
```

## Git Behavior

For every selected project, `deployctl`:

1. updates the Gradle version
2. stages the Gradle build file
3. creates a commit:

```text
chore: bump version to <version>
```

4. runs either the rapid deploy flow or the official release flow

## Command-Line Flags

- `-root`: root folder to scan
- `-rapid-preset`: default environment assigned to newly discovered projects; accepted values are `test`, `dev`, or `prod`
- `-gitlab-status`: enable GitLab pipeline lookup
- `-gitlab-api-url`: GitLab API base URL
- `-gitlab-token`: GitLab token with `read_api` permission

Examples:

```powershell
go run . -root C:\Localgit -rapid-preset dev
go run . -root C:\Localgit -gitlab-status -gitlab-token $env:GITLAB_TOKEN
go run . -root C:\Localgit -gitlab-status -gitlab-api-url https://gitlab.example.com/api/v4 -gitlab-token $env:GITLAB_TOKEN
```

Backward compatibility:

- `ptest` is accepted as an alias for `test`
- `pdev` is accepted as an alias for `dev`
- `pprod` is accepted as an alias for `prod`

## GitLab Pipeline Status

When `-gitlab-status` is enabled, `deployctl`:

- reads the `origin` remote URL for each project
- derives the GitLab API host if `-gitlab-api-url` is not provided
- reads the current branch
- queries the latest pipeline for that branch
- shows the pipeline status in the `Pipeline` column

The token used with `-gitlab-token` should have the `read_api` permission.

If the selected row has pipeline information, the footer detail line shows the pipeline URL.

## Typical Workflow

1. Start `deployctl` on your local workspace root.
2. Search or navigate to the projects you want.
3. Select projects or whole folders with `Space`.
4. Set the bump level with `b`.
5. Set deploy mode with `d`.
6. Set rapid environment with `e` when using rapid deploy.
7. Press `Enter` to run the release flow.

## Notes

- The tool is intended for Windows-native use. It does not require WSL.
- Git operations shell out to the installed `git` executable.
- Very large terminal widths give the first column more room, while long values are truncated to stay on one line.
