#!/bin/sh
# Installs imagine, the image-model CLI, from its GitHub releases.
#
#   curl -fsSL https://imagine-cli.com/install.sh | sh
#
# Settings, all optional, as environment variables:
#   IMAGINE_VERSION      a release tag such as v1.5.0 (default: the latest)
#   IMAGINE_INSTALL_DIR  where the binary goes (default: /usr/local/bin as
#                        root, otherwise ~/.local/bin)
#
# The archive is checked against the release's checksums.txt before
# anything is installed. Source: site/public/install.sh in
# https://github.com/AhmedAburady/imagine-cli

set -eu

REPO="AhmedAburady/imagine-cli"

say() { printf '%s\n' "$*"; }
fail() {
	printf 'imagine install: %s\n' "$*" >&2
	exit 1
}

# Everything runs inside main, so a download cut off halfway runs nothing.
main() {
	command -v curl >/dev/null 2>&1 || fail "curl is required"
	command -v tar >/dev/null 2>&1 || fail "tar is required"

	case "$(uname -s)" in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	*) fail "unsupported system $(uname -s): download a binary from https://github.com/$REPO/releases" ;;
	esac

	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "unsupported architecture $(uname -m)" ;;
	esac

	# A Mac running an Intel shell under Rosetta still gets the native binary.
	if [ "$os" = darwin ] && [ "$arch" = amd64 ] &&
		[ "$(sysctl -n sysctl.proc_translated 2>/dev/null || echo 0)" = 1 ]; then
		arch=arm64
	fi

	tag="${IMAGINE_VERSION:-}"
	if [ -z "$tag" ]; then
		# The latest release redirects to its tag; no API call, no rate limit.
		latest=$(curl --proto '=https' --tlsv1.2 -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest") ||
			fail "could not reach GitHub to find the latest release"
		case "$latest" in
		*/releases/tag/*) tag="${latest##*/}" ;;
		*) fail "could not find the latest release of $REPO" ;;
		esac
	fi
	# The tag goes into URLs and file names: allow only what a tag holds.
	case "$tag" in
	'' | *[!0-9A-Za-z._-]* | *..*) fail "invalid version: $tag" ;;
	esac
	case "$tag" in
	v*) ;;
	*) tag="v$tag" ;;
	esac
	version="${tag#v}"

	if [ -n "${IMAGINE_INSTALL_DIR:-}" ]; then
		dir="$IMAGINE_INSTALL_DIR"
	elif [ "$(id -u)" = 0 ]; then
		dir=/usr/local/bin
	else
		dir="$HOME/.local/bin"
	fi
	# Without a trailing slash, so the PATH check below and the paths printed
	# match how PATH lists directories.
	case "$dir" in
	/) ;;
	*/) dir="${dir%/}" ;;
	esac

	archive="imagine_${version}_${os}_${arch}.tar.gz"
	base="https://github.com/$REPO/releases/download/$tag"

	tmp=$(mktemp -d)
	staging=""
	# Clean up on any exit; on Ctrl-C or kill, exit too, with the signal's
	# usual status, rather than carry on without the temporary files.
	trap 'rm -rf "$tmp"; [ -z "$staging" ] || rm -f "$staging"' EXIT
	trap 'exit 130' INT
	trap 'exit 143' TERM

	say "Downloading imagine $tag for $os/$arch"
	curl --proto '=https' --tlsv1.2 -fsSL -o "$tmp/$archive" "$base/$archive" ||
		fail "no $archive in release $tag"
	curl --proto '=https' --tlsv1.2 -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" ||
		fail "no checksums.txt in release $tag"

	want=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")
	[ -n "$want" ] || fail "checksums.txt does not list $archive"
	if command -v sha256sum >/dev/null 2>&1; then
		got=$(sha256sum "$tmp/$archive" | awk '{ print $1 }')
	elif command -v shasum >/dev/null 2>&1; then
		got=$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')
	else
		fail "sha256sum or shasum is required to verify the download"
	fi
	[ "$got" = "$want" ] || fail "checksum mismatch for $archive: refusing to install"

	tar -xzf "$tmp/$archive" -C "$tmp" imagine

	mkdir -p "$dir" || fail "cannot create $dir (set IMAGINE_INSTALL_DIR, or run with sudo)"
	[ -w "$dir" ] || fail "cannot write to $dir (set IMAGINE_INSTALL_DIR, or run with sudo)"
	# Install beside the target, then rename: a running imagine is never
	# left with a half-written file. mktemp creates the staging file itself,
	# so nothing already at that name (a symlink) is followed.
	staging=$(mktemp "$dir/.imagine.XXXXXX") || fail "cannot write to $dir"
	cp "$tmp/imagine" "$staging"
	chmod 755 "$staging"
	mv -f "$staging" "$dir/imagine"
	staging=""

	say "Installed $("$dir/imagine" --version 2>/dev/null || echo "imagine $tag") to $dir/imagine"

	case ":$PATH:" in
	*":$dir:"*) ;;
	*)
		say ""
		say "$dir is not on your PATH. Add it to your shell profile:"
		say "  export PATH=\"$dir:\$PATH\""
		;;
	esac

	say ""
	say "Next: imagine providers add gemini   (or openai, vertex)"
	say "Docs: https://imagine-cli.com/docs"
}

main "$@"
