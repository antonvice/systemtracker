# Roadmap

## V1 Native HUD

- Go + Wails native macOS app.
- YAML service manifests.
- Local process, SSH, Docker, and launchd adapters.
- Live log HUD with progress/error highlighting.
- PTY terminal sessions.
- GPU Jobs tab for GPUBox queue/history/status.
- First bundled Europlast local and GPUBox services.

## V2 History and Packaging

- Signed macOS app bundle.
- App icon and native menus.
- SQLite command history and run timeline.
- More complete GPU job queue controls and presets.
- Import wizard for scripts and remote services.
- Service templates with validation previews.
- Safer delete/edit manifest flow.

## V3 Operations Layer

- Remote host manager.
- Notifications for failures and long idle periods.
- Metrics dashboard for durations, exit codes, log rates, and progress.
- Secret storage through macOS Keychain.
- Multi-window logs and pinned services.

## TODO

- Add an in-app manifest editor.
- Add a dry-run validator for new manifests.
- Add richer Docker container discovery.
- Add launchd plist install helpers.
- Add SSH connectivity health checks that do not block the whole service list.
