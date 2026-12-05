# Tailscale for Gizlet OS

The open-source Tailscale client packaged as a Gizlet service, with its own full-screen settings program, which the launcher opens, for signing in and changing its options. Setup, the settings page, paths and key files are in [README.md](README.md).

## Commands

Run these from the repository root on Linux or macOS. `./scripts/dev.sh test` must pass before each commit. Also run `./scripts/dev.sh package` after changing the build, packaging, `upstream.env`, `store/` or `gizlet.toml`, then `./scripts/dev.sh test` again to verify the package.

| Command | Does |
| --- | --- |
| `./scripts/dev.sh run` | Fails with what to do instead: a service has no screen and runs only under systemd |
| `./scripts/dev.sh build` | Builds the package with the pinned Go and Tailscale, like `package` |
| `./scripts/dev.sh test` | Checks formatting, vets and unit-tests the Go code, unit-tests the settings program, then verifies `dist/*.gzl` |
| `./scripts/dev.sh package` | Writes the `.gzl` package declared in `gizlet.toml` to `dist/` |
| `sudo ./scripts/smoke-test.sh dist/*.gzl` | Runs the package under systemd on ARM64 Linux, as CI does |

## Gizlet rules

- `gizlet.toml` describes the service for the Store and devices, as the [format specification](https://github.com/gizlet/gizlet/blob/main/docs/gizlet-toml.md) defines. Keep `id`, the package target and tier, and the state layout compatible with released versions: an update must keep the sign-in in `GIZLET_STATE_DIR`.
- Keep `version` in `gizlet.toml` free of suffixes. Each push to `main` publishes `<version>-dev.<run number>` to the Store's dev channel. Tag `v<version>` on a commit in `main` for an agreed stable release, then raise `version` for the next development cycle. The default install uses stable.
- The package is reproducible: keep upstream inputs (Tailscale, Go, Rust, zig) pinned in `upstream.env`, Go builds static and `-trimpath`, crates locked in `settings/Cargo.lock`, and every linked module's, crate's and font's license collected. Update `NOTICE.md` when the package's files change.
- Every Gizlet service must provide a settings program ([service settings](https://github.com/gizlet/os/blob/main/launcher/README.md#settings)). Ours is `settings/` (Rust and released rayui, linked to Runtime 1 raylib) over `tailscale-service settings` (Go, tailscaled's LocalAPI). Design it for 640×480 with the D-pad, A and B, following `GIZLET_SWAP_AB`. Keep every label in English and Simplified Chinese, chosen from `GIZLET_LANG`, and each helper command within its 16-second deadline. Check screenshots with `RAYUI_SCRIPT`, with and without the Runtime fonts.
- Keep the service in userspace networking: it must not change routes, firewall rules or DNS, and writes only to `GIZLET_STATE_DIR` and `GIZLET_RUNTIME_DIR`.
- Ship only code the project may redistribute, keeping the license notices of Tailscale and its modules.
- Keep `README.md`, the about pages in `store/` and this file current when commands, settings, structure or rules change.

Checked with [gizlet/skill](https://github.com/gizlet/skill) at cc7f8bbd9efa579e6549b49e307bfe2c23d584cf. Use its migration guide to adopt newer conventions.
