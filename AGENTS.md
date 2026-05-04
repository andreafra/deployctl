# AGENTS.md

## Project

This repository implements a Windows-first CLI/TUI tool for accelerating
application releases across many local Git projects.

The intended project name is `deployctl`.

The tool scans a root folder such as:

C:`\Localgit`{=tex}

It discovers Git/Gradle projects, displays their status in a
keyboard-navigable terminal UI, allows the user to select projects or
parent folders, bumps Gradle versions, commits the bump, and performs
either rapid or official release Git operations.

## Technology

Use Go.

Use the Charm Bubble Tea ecosystem for the terminal UI:

-   github.com/charmbracelet/bubbletea
-   github.com/charmbracelet/bubbles
-   github.com/charmbracelet/lipgloss

Prefer shelling out to the installed `git` executable instead of
reimplementing Git behavior.

Do not require WSL. The tool must work from Windows PowerShell and
Windows Terminal.

## Primary user experience

The UI is a grid/table.

Rows represent either folders or projects.

Folders may contain nested project rows. Nested projects must be shown
indented under their parent folder.

The user can select a parent folder to select or deselect all projects
under it.

Columns:

Project \| Git status \| Current version \| Bump \| Next version \|
Deploy type \| Pipeline

Keyboard behavior:

Up/Down: Move vertically\
Left/Right: Move horizontally\
Space: Select/deselect\
Enter: Execute release\
r: Refresh\
q/Esc: Quit\
?: Help

## Version bumping

Supports build.gradle and build.gradle.kts.

Semver rules: patch: +1 patch\
minor: reset patch, +1 minor\
major: reset minor+patch, +1 major

## Git behavior

Commit message: chore: bump version to `<version>`{=html}

## Rapid deploy

git push -o ci.variable=RELEASE_TYPE=rapid

## Official deploy

git tag -a v`<version>`{=html} -m "Release v`<version>`{=html}" git push
git push --tags

## Windows requirements

Must work natively on Windows. No bash dependency.

## Done

MVP includes scanning, UI navigation, version bump, commit, push,
tagging.
