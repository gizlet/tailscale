# Notice

This package is an unofficial build of the open-source Tailscale client for Gizlet OS, made by gizlet from <https://github.com/gizlet/tailscale>. It is not made, endorsed or supported by Tailscale Inc. "Tailscale" is a trademark of Tailscale Inc., used here only to name the software the package contains.

| File | What it is | License |
| --- | --- | --- |
| `bin/tailscaled` | Tailscale 1.104.7, `tailscale.com/cmd/tailscaled` with the CLI linked in, built from the unmodified source at tag `v1.104.7` (commit `cbc74fe48ef1b1649f69a4d9a602319427e25102`) of <https://github.com/tailscale/tailscale> with Go 1.27.4, the build tags `ts_include_cli,ts_omit_systray`, and debug symbols stripped | BSD-3-Clause, Copyright (c) 2020 Tailscale Inc & contributors, with Tailscale's patent grant: `modules/tailscale.com/v1.104.7/` |
| `bin/tailscale-service`, `bin/tailscale` | The service entry, with the settings helper that talks to tailscaled, and the CLI wrapper from gizlet/tailscale | BSD-3-Clause, Copyright (c) 2026 gizlet: `github.com/gizlet/tailscale/LICENSE` |
| `bin/tailscale-settings` | Gizlet's settings program, built with Rust 1.100.0 and linked by zig 0.17.1 against glibc 2.36 and Gizlet Runtime 1's raylib. The Runtime supplies those libraries and Gizlet Sans with their licenses. | BSD-3-Clause, Copyright (c) 2026 gizlet: `github.com/gizlet/tailscale/LICENSE` |
| Both Go programs | The Go standard library and runtime, Go 1.27.4 | BSD-3-Clause, with Google's patent grant: `go/` |
| `bin/tailscaled` | The Go modules Tailscale depends on, at the versions in its `go.sum` | Their own licenses, under `modules/<module>/<version>/` |
| `bin/tailscale-settings` | The Rust standard library; the crates it links (`serde_json`, `qrcode`, `libc` and theirs), at the versions in `settings/Cargo.lock`; zig's compiler-rt and LLVM's libunwind, linked in by zig | MIT, Apache-2.0 and their own licenses, under `rust/`, `crates/<crate>/<version>/` and `zig/` |
| `bin/tailscale-settings` | [rayui v0.4.1](https://github.com/gizlet/rayui/releases/tag/v0.4.1), including embedded Inter, Space Grotesk and Droid Sans Fallback fonts | MIT in `crates/rayui/`, OFL-1.1 and Apache-2.0 in `fonts/` |
| `bin/tailscale-settings` | [gizlet-device-input v1.4.2](https://github.com/gizlet/device-input/releases/tag/v1.4.2) | MIT in `crates/gizlet-device-input/` |
| `bin/tailscale-settings` | The raylib-sys bindings, with their [upstream license](https://github.com/raylib-rs/raylib-rs/blob/2b0b3e355a911325058544523d0b5845edbbbc55/LICENSE.md) and raylib headers | Zlib in `crates/raylib-sys/` |

`README.md` beside this file lists every component recorded in the Go programs' build information and the settings program's Cargo metadata and toolchain, and the fonts, with the license terms found in its files and which program uses it. Each component's complete license and notice files are in the folder it names; they, not the summary, are authoritative.

The sources are public: Tailscale at the tag above, each Go module from <https://proxy.golang.org> at the listed version (verified against Go's checksum database), Go from <https://go.dev/dl/>, each crate from <https://crates.io> (verified against the checksums in `settings/Cargo.lock`), Rust from <https://static.rust-lang.org> and zig from <https://ziglang.org/download/>. Building gizlet/tailscale at this package's release tag with `scripts/build.sh` reproduces the package byte for byte.
