#!/bin/sh
# Installs line-cli for the current macOS user, no administrator rights needed:
#
#   curl -fsSL https://github.com/WellWells/line-cli/releases/latest/download/install.sh | sh
#
# The command is line, installed in ~/.local/bin. On macOS line-cli signs in
# to LINE as itself (line login qr); reading LINE for PC's data is Windows only.
#
# LINECLI_VERSION picks a release (default: the latest), LINECLI_INSTALL_DIR the
# folder that gets line (default: ~/.local/bin), and LINECLI_DOWNLOAD_URL
# another place to get the release files from: a URL, or a folder such as the
# dist folder that "go run ./tools/dist" writes. LINECLI_SKILL_AGENTS picks
# the AI agents that get the line-cli skill without asking: agent ids
# separated by commas (claude-code,antigravity,...), or none.
# Keep this file ASCII and POSIX sh.

# Everything runs from main, called on the last line, so a download cut short
# runs nothing.
main() {
    set -eu
    repo='WellWells/line-cli'

    [ "$(uname -s)" = Darwin ] || fail 'this installer is for macOS; on Windows, see the README.'
    case "$(uname -m)" in
    arm64) arch=arm64 ;;
    x86_64)
        arch=amd64
        # An Intel shell on Apple silicon (Rosetta) still gets the native build.
        if [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || true)" = 1 ]; then arch=arm64; fi
        ;;
    *) fail "line-cli has no build for $(uname -m) Macs." ;;
    esac
    asset="line-cli_darwin_$arch.tar.gz"

    [ -n "${HOME:-}" ] || fail 'HOME is not set.'
    dir="${LINECLI_INSTALL_DIR:-$HOME/.local/bin}"
    case "$dir" in
    /*) ;;
    *) dir="$(pwd)/$dir" ;;
    esac
    version="${LINECLI_VERSION:-latest}"
    case "$version" in
    latest | v*) ;;
    *) version="v$version" ;;
    esac
    if [ -n "${LINECLI_DOWNLOAD_URL:-}" ]; then
        src="${LINECLI_DOWNLOAD_URL%/}"
    elif [ "$version" = latest ]; then
        src="https://github.com/$repo/releases/latest/download"
    else
        src="https://github.com/$repo/releases/download/$version"
    fi
    case "$src" in
    http://* | https://*) web=1 ;;
    *) web='' ;;
    esac

    tmp="$(mktemp -d "${TMPDIR:-/tmp}/linecli-install.XXXXXX")"
    trap 'rm -rf "$tmp"' EXIT
    trap 'exit 1' HUP INT TERM

    if [ -n "$web" ]; then say "Downloading $asset ($version)"; else say "Installing $asset from $src"; fi
    get "$asset" "$tmp/$asset"
    get checksums.txt "$tmp/checksums.txt"
    expected="$(grep -E "^[0-9a-f]{64}  $asset\$" "$tmp/checksums.txt" | head -n 1 | cut -c 1-64 || true)"
    actual="$(sha256 "$tmp/$asset")"
    [ -n "$expected" ] && [ "$expected" = "$actual" ] || fail "checksum mismatch for $asset; nothing was installed."

    mkdir "$tmp/files"
    tar -xzf "$tmp/$asset" -C "$tmp/files" || fail "cannot unpack $asset; nothing was installed."
    [ -f "$tmp/files/line" ] || fail "$asset has no line; nothing was installed."

    mkdir -p "$dir" || fail "cannot make $dir."
    dir="$(cd "$dir" && pwd -P)"
    target="$dir/line"
    [ ! -d "$target" ] || fail "$target is a folder; nothing was installed."
    # The new program goes in beside the old one and is checked there, then
    # renamed over it: a running line keeps its old file, and macOS never sees
    # a signed program change in place.
    new="$dir/.line.new.$$"
    cp "$tmp/files/line" "$new" && chmod 755 "$new" || { rm -f "$new"; fail "cannot write $dir; nothing was installed."; }
    installed="$("$new" version 2>/dev/null | sed -n 's/^line version //p' | head -n 1 || true)"
    if [ -z "$installed" ]; then
        rm -f "$new"
        fail "the new line did not run; nothing was installed."
    fi
    mv -f "$new" "$target" || { rm -f "$new"; fail "cannot replace $target; nothing was installed."; }

    # line uninstall removes this program, and no other one named line.
    store="$HOME/Library/Application Support/linecli"
    if [ -n "${LOCALAPPDATA:-}" ]; then store="$LOCALAPPDATA/linecli"; fi
    if mkdir -p "$store" && printf '%s\n' "$target" >"$store/install-path.txt"; then :; else
        warn "could not record the install in $store; line uninstall will not remove $target."
    fi

    say "Installed line-cli $installed. The command is line ($target)."
    skill "$target"

    case ":${PATH:-}:" in
    *":$dir:"*)
        found="$(command -v line 2>/dev/null || true)"
        if [ -n "$found" ] && [ "$found" != "$target" ]; then
            warn "$found comes before $dir on PATH, so 'line' runs that program instead. Remove it, or move $dir earlier in PATH."
        fi
        ;;
    *)
        case "$dir" in
        "$HOME"/*) shown="\$HOME/${dir#"$HOME"/}" ;;
        *) shown="$dir" ;;
        esac
        say "$dir is not on your PATH. To add it for zsh, the macOS shell, run:"
        say "  echo 'export PATH=\"$shown:\$PATH\"' >> ~/.zprofile"
        say "then open a new terminal."
        ;;
    esac
}

# skill installs the line-cli skill, which teaches AI agents to use line.
# 'skill install --update' asks which agents get it only the first time (a
# checklist, on the terminal), saves the answer and keeps to it on later
# updates; every run rewrites the skill where it is, so it always matches the
# program.
skill() {
    if [ -n "${LINECLI_SKILL_AGENTS:-}" ]; then
        out="$("$1" skill install --text --agent "$LINECLI_SKILL_AGENTS" </dev/null 2>&1)" || { warn "could not install the line-cli skill for AI agents: $out"; return 0; }
    elif (: </dev/tty) 2>/dev/null; then
        # Under curl | sh the script is the input, so the checklist reads the
        # terminal.
        out="$("$1" skill install --text --update </dev/tty)" || { warn 'could not install the line-cli skill for AI agents.'; return 0; }
    else
        out="$("$1" skill install --text --update --yes </dev/null 2>&1)" || { warn "could not install the line-cli skill for AI agents: $out"; return 0; }
    fi
    on="$(printf '%s\n' "$out" | awk '$2 == "installed" || $2 == "updated" || $2 == "unchanged" { print "  " $1 }')"
    if [ -n "$on" ]; then
        say 'Installed the line-cli skill, which teaches AI agents to use line, for:'
        say "$on"
    else
        say 'The line-cli skill is not installed for any AI agent.'
    fi
    # One place failing does not stop the others; name what was not done.
    printf '%s\n' "$out" | awk '$2 == "failed" || $2 == "conflict" { print }' | while IFS= read -r row; do
        warn "line-cli skill not updated: $row"
    done
    say 'To choose the agents again: line skill install'
}

# get copies the release file $1 to $2, from the web or a folder.
get() {
    if [ -n "$web" ]; then
        curl -fsSL -o "$2" "$src/$1" || fail "cannot download $src/$1; nothing was installed."
    else
        cp "$src/$1" "$2" || fail "cannot read $src/$1; nothing was installed."
    fi
}

sha256() {
    if command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1" | cut -c 1-64
    else
        sha256sum "$1" | cut -c 1-64
    fi
}

say() { printf '%s\n' "$*"; }
warn() { printf 'line-cli: warning: %s\n' "$*" >&2; }
fail() {
    printf 'line-cli: %s\n' "$*" >&2
    exit 1
}

main "$@"
