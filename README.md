# deployctl

Windows-first CLI/TUI for releasing many local Git/Gradle projects from one terminal UI.

## Build

```powershell
go build ./...
```

## Run

```powershell
go run . -root C:\Localgit
```

## Rapid Deploy Options

Each project has its own rapid deploy environment, defaulting to `test` when discovered.
You can change it per project in the UI with `e`.

```powershell
git push -o ci.variable=RELEASE_TEST=true
```

You can set the default environment for newly scanned projects with:

```powershell
go run . -rapid-preset test
go run . -rapid-preset dev
go run . -rapid-preset prod
```

Mapping:

- `test` -> `ci.variable=RELEASE_TEST=true`
- `dev` -> `ci.variable=RELEASE_DEV=true`
- `prod` -> `ci.variable=RELEASE_PROD=true`

## GitLab CI Status

Enable GitLab pipeline lookup with:

```powershell
go run . -gitlab-status -gitlab-token $env:GITLAB_TOKEN -gitlab-api-url https://gitlab.example.com/api/v4
```

If `-gitlab-api-url` is omitted, `deployctl` derives `https://<git-host>/api/v4` from each repository's `origin` remote.
It uses the repository's current branch and GitLab's `GET /projects/:id/pipelines/latest?ref=<branch>` endpoint.
The `Pipeline` column shows the returned pipeline status, and the detail line shows the `web_url`.

## Keys

- `Up` / `Down`: move vertically
- `Left` / `Right`: move horizontally
- `Space`: select or deselect a project/folder
- `/`: search rows by project or folder text
- `b`: cycle version bump (`patch`, `minor`, `major`)
- `d`: cycle deploy type (`rapid`, `official`)
- `e`: cycle rapid environment (`test`, `dev`, `prod`)
- `Enter`: execute release for selected projects
- `r`: refresh
- `?`: help
- `q` / `Esc`: quit

## Release Behavior

Rapid deploy uses the selected project environment:

```powershell
git push -o ci.variable=RELEASE_TEST=true
```

Official deploy:

```powershell
git tag -a v<version> -m "Release v<version>"
git push
git push --tags
```
