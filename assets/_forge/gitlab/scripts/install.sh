#!/bin/sh
# Installs toolname from the latest GitLab release of procrastivity/toolname, or
# from the release named by TOOLNAME_VERSION. The release pipeline publishes
# this file as toolname-install.sh. Environment: TOOLNAME_VERSION,
# TOOLNAME_INSTALL_DIR, TOOLNAME_BASE_URL (the project's web URL, which is
# https://<host>/<group>/<project>).
# Everything runs inside main, called on the last line, so a truncated
# `curl | sh` download runs nothing.
set -eu

die() {
	printf '%s\n' "toolname: $*" >&2
	exit 1
}

main() {
	if [ -z "${TOOLNAME_INSTALL_DIR:-}" ]; then
		[ -n "${HOME:-}" ] || die 'HOME is not set; set TOOLNAME_INSTALL_DIR explicitly'
		TOOLNAME_INSTALL_DIR=$HOME/.local/bin
	fi
	TOOLNAME_VERSION=${TOOLNAME_VERSION:-}
	# The github.com spelling is the module placeholder: `toolsmith new` turns it
	# into the project's web URL, https://<module>, whatever the host.
	TOOLNAME_BASE_URL=${TOOLNAME_BASE_URL:-https://github.com/procrastivity/toolname}

	while [ "${TOOLNAME_BASE_URL%/}" != "$TOOLNAME_BASE_URL" ]; do
		TOOLNAME_BASE_URL=${TOOLNAME_BASE_URL%/}
	done
	[ -n "$TOOLNAME_BASE_URL" ] || die 'TOOLNAME_BASE_URL must not be empty'

	if [ -n "$TOOLNAME_VERSION" ]; then
		case "$TOOLNAME_VERSION" in
		*/*) die "TOOLNAME_VERSION must be a release tag like v1.2.3, not a path: $TOOLNAME_VERSION" ;;
		esac
		printf '%s\n' "$TOOLNAME_VERSION" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' ||
			die "TOOLNAME_VERSION must be a release tag like v1.2.3: $TOOLNAME_VERSION"
	fi

	os=$(uname -s)
	arch=$(uname -m)
	case "$os:$arch" in
	Linux:x86_64 | Linux:amd64) platform=linux-amd64 ;;
	Darwin:arm64) platform=darwin-arm64 ;;
	MINGW*:* | MSYS*:* | CYGWIN*:* | Windows_NT:*)
		die 'Windows is not supported by this installer. It does not publish a Windows .exe; if you have a compatible .exe from another source, put it in a directory on PATH.'
		;;
	Linux:*) die "unsupported Linux architecture: $arch (supported: amd64)" ;;
	Darwin:*) die "unsupported macOS architecture: $arch (supported: arm64)" ;;
	*) die "unsupported platform: $os/$arch (supported: Linux amd64 and macOS arm64)" ;;
	esac
	asset=toolname-$platform

	command -v curl >/dev/null 2>&1 || die 'curl is required'
	if command -v sha256sum >/dev/null 2>&1; then
		checksum_tool=sha256sum
	elif command -v shasum >/dev/null 2>&1; then
		checksum_tool=shasum
	else
		die 'sha256sum or shasum is required to verify the download'
	fi

	if [ -n "$TOOLNAME_VERSION" ]; then
		download_url=$TOOLNAME_BASE_URL/-/releases/$TOOLNAME_VERSION/downloads
	else
		download_url=$TOOLNAME_BASE_URL/-/releases/permalink/latest/downloads
	fi

	if ! tmp=$(mktemp -d "${TMPDIR:-/tmp}/toolname-install.XXXXXX"); then
		die 'could not create a temporary directory'
	fi
	install_tmp=
	cleanup() {
		rm -rf "$tmp"
		if [ -n "$install_tmp" ]; then
			rm -f "$install_tmp"
		fi
	}
	trap cleanup 0
	trap 'exit 1' HUP INT TERM

	printf 'Downloading %s...\n' "$asset"
	curl -fsSL "$download_url/$asset" -o "$tmp/$asset" || die "download failed for $asset"
	curl -fsSL "$download_url/SHA256SUMS" -o "$tmp/SHA256SUMS" || die 'download failed for SHA256SUMS'

	status=0
	checksum=$(grep "  ${asset}\$" "$tmp/SHA256SUMS") || status=$?
	[ "$status" -lt 2 ] || die "could not search SHA256SUMS (grep exit $status)"
	[ -n "$checksum" ] || die "SHA256SUMS has no entry for $asset"
	if [ "$checksum_tool" = sha256sum ]; then
		if ! printf '%s\n' "$checksum" | (cd "$tmp" && sha256sum -c -); then
			die "checksum verification failed for $asset"
		fi
	else
		if ! printf '%s\n' "$checksum" | (cd "$tmp" && shasum -a 256 -c -); then
			die "checksum verification failed for $asset"
		fi
	fi

	install_dir=$TOOLNAME_INSTALL_DIR
	case "$install_dir" in
	/*) ;;
	*) install_dir=./$install_dir ;;
	esac
	mkdir -p "$install_dir" || die "could not create install directory: $TOOLNAME_INSTALL_DIR"
	install_dir=$(cd "$install_dir" && pwd) || die "could not enter install directory: $TOOLNAME_INSTALL_DIR"
	destination=$install_dir/toolname
	[ ! -d "$destination" ] || die "install destination is a directory: $destination"

	# Stage the file beside its destination, then move it into place.
	if ! install_tmp=$(mktemp "$install_dir/.toolname.XXXXXX"); then
		die "could not create a temporary file in $install_dir"
	fi
	cp "$tmp/$asset" "$install_tmp" || die 'could not copy the verified binary'
	chmod 755 "$install_tmp" || die 'could not make the installed binary executable'
	mv -f "$install_tmp" "$destination" || die "could not install to $destination"
	install_tmp=

	printf 'Installed %s to %s\n' toolname "$destination"
	# Capture first: a pipe could SIGPIPE the binary. A failure here is not an install failure.
	version_line=$("$destination" version 2>&1 || true)
	printf '%s\n' "$version_line" | sed -n '1p'
	case ":${PATH:-}:" in
	*":$install_dir:"*) ;;
	*) printf 'Note: %s is not on your PATH; add it to run toolname.\n' "$install_dir" ;;
	esac
	printf 'Next: toolname install <harness>\n'
}

main "$@"
