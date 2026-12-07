# Tailscale for Gizlet OS

The open-source [Tailscale](https://github.com/tailscale/tailscale) client, packaged as a Gizlet service for Gizlet OS handhelds such as the R36S. Once it is installed and signed in, the handheld is a device on your own tailnet: reach it by its Tailscale name or address for `ssh`, `scp` and Taildrop from anywhere, without opening router ports.

It is an unofficial build, not made or supported by Tailscale Inc. Store page: [gizlet.io/github.com/gizlet/tailscale](https://gizlet.io/github.com/gizlet/tailscale).

| | |
| --- | --- |
| Gizlet ID | `io.gizlet.tailscale`, kind `service` (manifest schema 2) |
| Package | `io.gizlet.tailscale-<version>-aarch64-unknown-linux-gnu-lite.gzl` |
| Contains | Tailscale 1.104.7 (pinned in [upstream.env](upstream.env)), static ARM64 |
| Needs | Gizlet OS 0.4.0 or newer, which installs services; 0.4.30 or newer for the settings page in Services |
| Platforms | Gizlet OS only: a service runs under its systemd. On Windows and macOS, use Tailscale's own app |

## Installing

On the handheld, connect to Wi-Fi, open the Store, switch to **Services** and install Tailscale. To install over SSH instead, turn on Wi-Fi and SSH in the launcher's **Settings** (SSH takes the keys in `authorized_keys` on the card's boot partition), then log in from your computer. `gizlet-a1b2` stands for your handheld's name, shown in Settings.

```sh
ssh root@gizlet-a1b2.local
curl -fLo /tmp/tailscale.gzl 'https://gizlet.io/assets/github.com/gizlet/tailscale?target=aarch64-unknown-linux-gnu&tier=lite'
gizlet install /tmp/tailscale.gzl
```

`gizlet install` starts the service and sets it to start at boot; it is ready to sign in once the command returns. The package is also attached to each [GitHub release](https://github.com/gizlet/tailscale/releases); copy it over with `scp` and install it the same way. Installing a newer version replaces the package, keeps the sign-in and the boot setting, and restarts the service if it was running.

## Starting and stopping

| Command | Does |
| --- | --- |
| `gizlet service start io.gizlet.tailscale` | Starts it now |
| `gizlet service stop io.gizlet.tailscale` | Stops it; the handheld goes offline in your tailnet |
| `gizlet service disable io.gizlet.tailscale` | Stops starting it at boot (`enable` turns that back on) |
| `gizlet service status io.gizlet.tailscale` | Shows whether it runs |
| `gizlet service logs io.gizlet.tailscale [-f]` | Shows tailscaled's log |

The launcher's **Services → Tailscale** page has the same **Running** and **Start at boot** switches, below **Open settings** ([the settings page](#the-settings-page)). The service runs in the background as a system unit: it keeps running while games and apps have the screen and while the launcher restarts. Wi-Fi drops while the handheld sleeps, so it shows as offline in the tailnet until it wakes and Wi-Fi reconnects.

## The settings page

On Gizlet OS 0.4.30 or newer, open **Services → Tailscale** and press **Open settings**. The launcher hands the screen to the package's settings program, `bin/tailscale-settings`, which shows Tailscale's own page in English or Chinese. Use the D-pad and A to navigate, B to cancel, and Fn to leave. Tailscale 0.2 and earlier need an update to open settings on newer Gizlet OS releases.

| Row | Does |
| --- | --- |
| **Start Tailscale** | Shown while the service is stopped: starts it, as the launcher's **Running** switch does |
| **Sign in** | Starts a sign-in and shows its link as a QR code. Scan it with your phone and sign in to your Tailscale account; the page updates once the handheld has joined. **Get a new sign-in code** asks for a fresh link |
| **Sign in with an auth key** | Signs in with an auth key from your admin console, typed on the on-screen keyboard and hidden unless X shows it |
| Account, Tailnet, Connection, Tailscale address, MagicDNS name | What the handheld is signed in as and how to reach it |
| **Sign out** | Asks first, then removes the handheld from your tailnet |
| **Connect to the tailnet** | Disconnects or reconnects without signing out (`tailscale up` / `down`) |
| **Tailscale SSH** | Lets your tailnet's SSH rules govern logins (`tailscale set --ssh`) |
| **Block incoming connections** | Refuses connections from the tailnet (`--shields-up`) |
| **Device name** | The handheld's name in the tailnet; empty follows the system's name (`--hostname`) |

On the keyboard, A types the focused key, B deletes, Y adds a space and Start finishes; a USB keyboard types directly.

The Rust program uses rayui 0.4.1 (with gizlet-device-input 1.4.2) for layout, controls and text. It reads Gizlet Sans from the Runtime's `GIZLET_FONT_DIR` and uses rayui's embedded fallback faces if the pair is unavailable. The device executable links to Runtime 1's `libraylib.so.600`. It reads the page from `tailscale-service settings show` and sends changes with `settings set ID VALUE` and `settings press ID`. Each helper command finishes within 16 seconds. [Program](settings/src/main.rs) · [Helper](cmd/tailscale-service/settings.go)

On macOS or Linux, run `cd settings && cargo run --locked`. The desktop build compiles its own raylib. Point `GIZLET_SERVICE_DIR` at a folder containing the host's `bin/tailscale-service`, and `GIZLET_RUNTIME_DIR` at the folder containing tailscaled's socket. For a preview, use a test helper that returns page JSON. Set `GIZLET_LANG=zh-CN` and `RAYUI_SCRIPT=wait:40,down,a,shot:/tmp/settings.png,quit` to exercise controller input and capture the 640×480 window. `TAILSCALE_SETTINGS_SCRIPT` also accepts the earlier semicolon-separated commands.

## Signing in from the command line

The package's CLI is `/opt/gizlet/services/io.gizlet.tailscale/bin/tailscale`; it talks to this service's daemon. The examples call it `tailscale`:

```sh
alias tailscale=/opt/gizlet/services/io.gizlet.tailscale/bin/tailscale
tailscale up --qr
```

`tailscale up` prints a sign-in link (and with `--qr`, a QR code). Open it on your phone or computer and sign in to your own Tailscale account; the handheld joins that tailnet under its hostname. Then:

```sh
tailscale status        # the tailnet's devices
tailscale ip -4         # this handheld's Tailscale address
```

From another device on the tailnet, `ssh root@gizlet-a1b2` (with MagicDNS) or `ssh root@100.x.y.z` reaches the handheld's own sshd, so SSH must stay on in Settings. To use [Tailscale SSH](https://tailscale.com/kb/1193/tailscale-ssh) instead, which works with SSH off and follows your tailnet's access rules, sign in with `tailscale up --ssh`.

To join without a browser, create an auth key in your Tailscale admin console and pass it once: `tailscale up --auth-key=tskey-...`. Treat it as a password, and keep it out of shared shell history. Your account, keys and enrollment stay yours: the package contains none, and nothing is sent to gizlet.

Tailscale runs in userspace-networking mode, so the service creates no network interface and changes no routes, firewall rules or DNS settings; Gizlet OS 0.5.0 and newer have TUN devices, but this service does not use them. Incoming connections from the tailnet to the handheld work, and so do `tailscale ping`, `tailscale file` and Tailscale SSH. Programs on the handheld do not get a route to other tailnet devices; use `tailscale nc HOST PORT` for that.

## Signing out and uninstalling

```sh
tailscale logout                               # removes the handheld from your tailnet
gizlet uninstall io.gizlet.tailscale
```

`gizlet uninstall` stops the service and everything it started, removes its unit and boot setting, and deletes the package, its state (including the node key) and its runtime folder. Without `tailscale logout` first, the handheld stays listed in your admin console as offline until you remove it there.

## Paths

| Path | Holds |
| --- | --- |
| `/opt/gizlet/services/io.gizlet.tailscale/` | `bin/tailscale-service` (entry), `bin/tailscaled` (daemon and CLI), `bin/tailscale` (CLI wrapper), `bin/tailscale-settings` (settings with embedded fallback fonts), `licenses/` |
| `/opt/gizlet/service-data/io.gizlet.tailscale/` | Its state (`GIZLET_STATE_DIR`): `tailscaled.state` with the node and machine keys, buffered logs, Taildrop files |
| `/run/gizlet-services/io.gizlet.tailscale/tailscaled.sock` | The LocalAPI socket, in `GIZLET_RUNTIME_DIR`, gone when the service stops |

`bin/tailscale-service` replaces itself with `tailscaled --tun=userspace-networking --statedir=$GIZLET_STATE_DIR --socket=$GIZLET_RUNTIME_DIR/tailscaled.sock`, with `TS_LOGS_DIR` set to the state folder, so the service manager's stop reaches tailscaled directly and it shuts down cleanly. Outside Gizlet OS it falls back to systemd's `STATE_DIRECTORY` and `RUNTIME_DIRECTORY`. [Entry](cmd/tailscale-service/main.go)

## Building

Building on Linux or macOS requires `sh`, `curl`, `git`, `tar` with xz, `unsquashfs`, a C compiler, CMake and libclang. Linux desktop tests also need X11 and GL development packages. The package build extracts its link library from the Runtime image pinned in `upstream.env`.

```sh
./scripts/dev.sh package           # dist/io.gizlet.tailscale-<version>-aarch64-unknown-linux-gnu-lite.gzl
./scripts/dev.sh test              # gofmt, go vet, Go and Rust unit tests, verification of dist/*.gzl
sudo env SMOKE_RAYLIB_LIB=/path/to/raylib/lib ./scripts/smoke-test.sh dist/*.gzl   # ARM64 Linux, systemd, Xvfb and desktop raylib 6
```

`scripts/dev.sh` is the common Gizlet entry point over `scripts/build.sh` and `scripts/test.sh`; `build` is the same as `package`, and `run` explains that a service has no screen.

`build.sh` downloads Go 1.27.4, Rust 1.100.0 (rustc, cargo and the standard libraries for the host and the device) and zig 0.17.1 and checks their SHA-256 against [upstream.env](upstream.env), fetches Tailscale's tag and checks that it is the pinned commit, and builds both Go programs static (`CGO_ENABLED=0`) with `-trimpath`. Go modules are checked against `go.sum` and Go's checksum database, crates against `settings/Cargo.lock`. The settings program is built for `aarch64-unknown-linux-gnu`, linked by zig against glibc 2.36 ([scripts/zig-cc](scripts/zig-cc)), with source paths remapped. `tools/gzl` writes `manifest.json` from [gizlet.toml](gizlet.toml), copies the license and notice files of every module in the Go programs' build information, of every crate the settings program links (from `cargo metadata`), of Rust's standard library, of zig's compiler-rt and libunwind and of the fonts (failing on a missing or unrecognized license), writes `CHECKSUMS`, and zips everything in byte order with fixed timestamps and modes. The same commit and package version build the same package byte for byte. CI builds it twice, once with empty build caches, and compares. Downloads are cached in `.cache` (`GIZLET_CACHE` moves it).

`test.sh` checks the manifest, checksums, licenses, pinned Tailscale build and ARM64 settings ELF, including the Runtime raylib SONAME. `smoke-test.sh` opens the packaged settings entry in Xvfb, exercises the helper against tailscaled under systemd, checks that the control server issues a sign-in link, and verifies that stopping the service cleans up and restarting preserves its state.

To update Rust or zig, change their versions and checksums in `upstream.env` and the versions in `NOTICE.md`. To update Tailscale, change the version, commit and, if its `go.mod` asks for a newer Go, the Go version and checksums in `upstream.env`, update the version in `NOTICE.md`, and bump `version` in `gizlet.toml`.

## Releasing

Pull requests run `CI` (build, rebuild and compare, tests, systemd smoke test on GitHub's ARM64 runner) and `Codex Code Review` from gizlet-bot's `/ci` and `/codex-review` comments. Every push to `main` publishes a GitHub pre-release tagged `v<version>-dev.<run number>` and the matching package on the Store's dev channel. To publish stable, push the tag `v<version>` on a commit in `main` whose `gizlet.toml` declares that version. The shared [Store release workflow](https://github.com/gizlet/.github/blob/latest/.github/workflows/store-channels.yml) waits for the package to be `ready`. The Store installs the latest stable release by default.

## Key files

| Path | Role |
| --- | --- |
| [gizlet.toml](gizlet.toml) | The Store description and package declaration |
| [upstream.env](upstream.env) | Pinned Tailscale, Go, Rust and zig |
| [cmd/tailscale-service](cmd/tailscale-service/main.go) | The service entry and CLI connection |
| [settings.go](cmd/tailscale-service/settings.go) | The settings helper: reads and changes tailscaled's state for the settings program |
| [settings](settings/src/main.rs) | The rayui settings program the launcher opens |
| [packaging](packaging) | The CLI wrapper |
| [AGENTS.md](AGENTS.md) | Rules for coding agents |
| [tools/gzl](tools/gzl) | Manifest, licenses, packing and verification |
| [scripts](scripts) | Build, test and smoke test |
| [NOTICE.md](NOTICE.md) | What the package contains and its licenses; shipped in the package |
| [store](store) | Icon and the Store page's About text |

## License

This repository is under the [BSD 3-Clause License](LICENSE). The package also contains Tailscale (BSD-3-Clause), Go and the Go modules Tailscale uses, each under its own license; see [NOTICE.md](NOTICE.md) and the package's `licenses/` folder.
