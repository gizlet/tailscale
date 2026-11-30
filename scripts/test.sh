#!/bin/sh
# scripts/test.sh [FILE.gzl...]
#
# Checks formatting, vets and unit-tests this repository with the pinned Go,
# unit-tests the settings program with the pinned Rust, then verifies each
# built package: its manifest and CHECKSUMS, static ARM64 Go executables and
# the settings program linked against glibc alone, the pinned Tailscale build,
# its fonts, and a license file for every component in its programs.
set -eu
. "$(dirname "$0")/toolchain.sh"

(
	cd "$root"
	unformatted=$(gofmt -l cmd tools)
	[ -z "$unformatted" ] || die "not gofmt-formatted: $unformatted"
	go vet ./...
	go test ./...
	(cd settings && cargo test --quiet --locked)
	for script in scripts/*.sh scripts/zig-cc packaging/tailscale; do
		sh -n "$script"
	done
)
if [ $# -gt 0 ]; then
	"$gzl" verify -toml "$root/gizlet.toml" -upstream "$root/upstream.env" "$@"
fi
