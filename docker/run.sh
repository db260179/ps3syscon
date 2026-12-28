#!/usr/bin/env bash
# Find the host session's X cookie file and run the GUI container.
#
#   docker/run.sh                  # build + run
#   docker/run.sh --no-build       # run without rebuilding
#   XAUTH=/path/to/cookie docker/run.sh   # bypass auto-detection
set -euo pipefail

cd "$(dirname "$0")/.."   # repo root (compose file lives in docker/)

find_cookie() {
    # Wayland (GNOME/mutter, the Fedora default): per-session Xwayland auth
    local f
    f=$(ls -t "${XDG_RUNTIME_DIR:-/nonexistent}"/.mutter-Xwaylandauth.* 2>/dev/null | head -1 || true)
    if [[ -n "$f" ]]; then
        echo "$f"
        return 0
    fi
    # Other Wayland compositors / manual setup: honour $XAUTHORITY
    if [[ -n "${XAUTHORITY:-}" && -f "${XAUTHORITY}" ]]; then
        echo "$XAUTHORITY"
        return 0
    fi
    # Plain X11 session
    if [[ -f "$HOME/.Xauthority" ]]; then
        echo "$HOME/.Xauthority"
        return 0
    fi
    return 1
}

if [[ -n "${XAUTH:-}" ]]; then
    cookie="$XAUTH"
else
    cookie=$(find_cookie) || {
        echo "error: no X cookie file found." >&2
        echo "  session type : ${XDG_SESSION_TYPE:-unknown}" >&2
        echo "  XDG_RUNTIME  : ${XDG_RUNTIME_DIR:-unset}" >&2
        echo "Check: ls \$XDG_RUNTIME_DIR/.mutter-Xwaylandauth.*" >&2
        echo "Or allow local X clients: xhost +local:  (then re-run)" >&2
        exit 1
    }
fi

echo "Using X cookie file: $cookie"
exec env XAUTH="$cookie" docker compose -f docker/docker-compose.yml up --build "$@"
