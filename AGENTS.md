# Tailscale for Gizlet OS

The open-source Tailscale client packaged as a Gizlet service, with a settings page in the launcher for signing in and changing its options. Setup, the settings page, paths and key files are in [README.md](README.md).

## Commands

Run these from the repository root on Linux or macOS. `./scripts/dev.sh test` must pass before each commit. Also run `./scripts/dev.sh package` after changing the build, packaging, `upstream.env`, `store/` or `gizlet.toml`, then `./scripts/dev.sh test` again to verify the package.

| Command | Does |
| --- | --- |
| `./scripts/dev.sh run` | Fails with what to do instead: a service has no screen and runs only under systemd |
| `./scripts/dev.sh build` | Builds the package with the pinned Go and Tailscale, like `package` |
| `./scripts/dev.sh test` | Checks formatting, vets and unit-tests the Go code, then verifies `dist/*.gzl` |
| `./scripts/dev.sh package` | Writes the `.gzl` package declared in `gizlet.toml` to `dist/` |
| `sudo ./scripts/smoke-test.sh dist/*.gzl` | Runs the package under systemd on ARM64 Linux, as CI does |

## Gizlet rules

- `gizlet.toml` describes the service for the Store and devices, as the [format specification](https://github.com/gizlet/gizlet/blob/main/docs/gizlet-toml.md) defines. Keep `id`, the package target and tier, and the state layout compatible with released versions: an update must keep the sign-in in `GIZLET_STATE_DIR`.
- A changed `version` on `main` publishes a Store release through CI. Change it only for an agreed release, together with the version in the README's and about pages' download links.
- The package is reproducible: keep upstream inputs pinned in `upstream.env`, builds static and `-trimpath`, and every linked module's license collected. Update `NOTICE.md` when the package's files change.
- The settings page follows the launcher's [service settings protocol](https://github.com/gizlet/os/blob/main/launcher/README.md#service-settings). Keep every label in English and Simplified Chinese, chosen from `GIZLET_LANG`, and keep each run well within the launcher's 20 seconds.
- Keep the service in userspace networking: it must not change routes, firewall rules or DNS, and writes only to `GIZLET_STATE_DIR` and `GIZLET_RUNTIME_DIR`.
- Ship only code the project may redistribute, keeping the license notices of Tailscale and its modules.
- Keep `README.md`, the about pages in `store/` and this file current when commands, settings, structure or rules change.

Checked with [gizlet/skill](https://github.com/gizlet/skill) at 00865367609b74fcb8703427575ff35a50ca61f8. Use its migration guide to adopt newer conventions.
