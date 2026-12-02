#!/bin/sh
# scripts/build.sh [--clean-cache] [OUT]
#
# Builds the Tailscale service package for Gizlet OS (aarch64-unknown-linux-gnu,
# lite) into OUT (dist by default). Needs only sh, curl, git and tar with xz: it
# fetches the Go, Rust and zig toolchains and the Tailscale source pinned in
# upstream.env, verifies them, and builds trimmed binaries with remapped paths,
# so every run produces the same .gzl byte for byte. --clean-cache builds with
# empty Go and Cargo build caches. GIZLET_CACHE chooses the download cache
# (.cache by default).
set -eu

clean_cache=false
if [ "${1:-}" = "--clean-cache" ]; then
	clean_cache=true
	shift
fi
out=${1:-dist}
case $out in /*) ;; *) out=$PWD/$out ;; esac
. "$(dirname "$0")/toolchain.sh"
mkdir -p "$out"

# The Tailscale source at the pinned tag, which must be the pinned commit. The
# local tag lets Go record the module version in the build information.
src=$cache/tailscale-$TAILSCALE_VERSION
if [ ! -d "$src/.git" ]; then
	rm -rf "$src.part"
	git init -q "$src.part"
	git -C "$src.part" fetch -q --depth 1 "$TAILSCALE_REPO" "refs/tags/v$TAILSCALE_VERSION:refs/tags/v$TAILSCALE_VERSION"
	git -C "$src.part" -c advice.detachedHead=false checkout -q "v$TAILSCALE_VERSION"
	mv "$src.part" "$src"
fi
[ "$(git -C "$src" rev-parse HEAD)" = "$TAILSCALE_COMMIT" ] || die "Tailscale v$TAILSCALE_VERSION is not commit $TAILSCALE_COMMIT"
[ -z "$(git -C "$src" status --porcelain --untracked-files=all --ignored)" ] || die "the Tailscale source in $src is modified or has extra files; delete it to fetch it again"
[ "$(cat "$src/VERSION.txt")" = "$TAILSCALE_VERSION" ] || die "Tailscale VERSION.txt is not $TAILSCALE_VERSION"

stage=$(mktemp -d)
work=$(mktemp -d)
cargo_target=$cache/cargo-target
if $clean_cache; then
	GOCACHE=$(mktemp -d)
	export GOCACHE
	cargo_target=$work/cargo-target
fi
trap 'rm -rf "$stage" "$work"; if $clean_cache; then chmod -R u+w "$GOCACHE"; rm -rf "$GOCACHE"; fi' EXIT

cd "$root"
mkdir -p "$stage/bin"

# tailscaled with the CLI linked in, as build_dist.sh --box builds it, stamped
# with the version mkversion derives from the pinned tag and commit. Only the
# Linux system tray is left out: a handheld has none, and it would link the
# FreeType-licensed golang/freetype.
short=$(printf %s "$TAILSCALE_COMMIT" | cut -c1-9)
(
	cd "$src"
	export GOOS=linux GOARCH=arm64
	export TS_VERSION_LONG="$TAILSCALE_VERSION-t$short" TS_VERSION_GIT_HASH="$TAILSCALE_COMMIT"
	TAGS=ts_include_cli,ts_omit_systray ./build_dist.sh --strip -o "$stage/bin/tailscaled" ./cmd/tailscaled
)

# The service entry, with its settings helper, and the CLI wrapper from this repository.
version=$("$gzl" field gizlet.toml version)
GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false \
	-ldflags "-s -w -X main.packageVersion=$version -X main.tailscaleVersion=$TAILSCALE_VERSION" \
	-o "$stage/bin/tailscale-service" ./cmd/tailscale-service
cp packaging/tailscale "$stage/bin/tailscale"

# The settings program the launcher opens full screen: Rust, linked by zig
# against glibc and Gizlet runtime 1's raylib. Paths are remapped independently of
# where the repository or the cache is.
(
	cd settings
	export GIZLET_RAYLIB_LIB="$cache/raylib-$RAYLIB_SHA256"
	mkdir -p "$GIZLET_RAYLIB_LIB"
	if [ ! -f "$GIZLET_RAYLIB_LIB/libraylib.so" ]; then
		curl -fsSL --retry 3 -o "$work/runtime.sqfs" "$RUNTIME_URL"
		[ "$(sha256 "$work/runtime.sqfs")" = "$RUNTIME_SHA256" ] || die "Runtime checksum mismatch"
		unsquashfs -cat "$work/runtime.sqfs" lib/libraylib.so.600 >"$work/libraylib.so"
		[ "$(sha256 "$work/libraylib.so")" = "$RAYLIB_SHA256" ] || die "raylib checksum mismatch"
		cp "$work/libraylib.so" "$GIZLET_RAYLIB_LIB/libraylib.so"
	fi
	[ "$(sha256 "$GIZLET_RAYLIB_LIB/libraylib.so")" = "$RAYLIB_SHA256" ] || die "cached raylib checksum mismatch"
	inc=$zigroot/lib/libc/include
	export CC_aarch64_unknown_linux_gnu="$root/scripts/zig-cc"
	export BINDGEN_EXTRA_CLANG_ARGS_aarch64_unknown_linux_gnu="-isystem \"$inc/aarch64-linux-gnu\" -isystem \"$inc/generic-glibc\" -isystem \"$inc/any-linux-any\""
	# Separated by the unit separator, as CARGO_ENCODED_RUSTFLAGS reads them, so paths may hold spaces.
	CARGO_TARGET_AARCH64_UNKNOWN_LINUX_GNU_LINKER="$root/scripts/zig-cc" \
		CARGO_ENCODED_RUSTFLAGS=$(printf '%s\037%s\037%s' "--remap-path-prefix=$root=/src" "--remap-path-prefix=$CARGO_HOME=/cargo" "--remap-path-prefix=$rustroot=/rust") \
		cargo build --quiet --release --locked --features gizlet-os --target "$rust_target" --target-dir "$cargo_target"
	cargo metadata --quiet --locked --features gizlet-os --format-version 1 --filter-platform "$rust_target" >"$work/cargo-metadata.json"
)
cp "$cargo_target/$rust_target/release/tailscale-settings" "$stage/bin/tailscale-settings"

# License texts for this package, Go, Tailscale and every module linked into
# the Go binaries, read from their build information, and for the settings
# program's crates, toolchain parts and fonts.
"$gzl" licenses -out "$stage/licenses" -goroot "$goroot" -modcache "$GOMODCACHE" \
	-module "tailscale.com=$src" -module "github.com/gizlet/tailscale=$root" \
	-native-program tailscale-settings -cargo-metadata "$work/cargo-metadata.json" \
	-rust-version "$RUST_VERSION" -rust-docs "$rustroot/share/doc/rust" \
	-zig "$zigroot" -zig-version "$ZIG_VERSION" \
	"$stage/bin/tailscaled" "$stage/bin/tailscale-service"

"$gzl" pack -toml gizlet.toml -stage "$stage" -out "$out"
