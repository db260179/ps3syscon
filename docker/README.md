# Docker

Run the v3 GUI in a container that has access to your host's serial port
and X11 display, so nothing needs to be installed on the host except
Docker.

## Build and run

Easiest — `run.sh` finds your session's X cookie file automatically
(Wayland/X11) and starts the container:

```
docker/run.sh
```

Equivalent manual form, from the repo root:

```
docker compose -f docker/docker-compose.yml up --build
```

The tkinter window opens on your host desktop. Close it to stop the
container. `run.sh` passes extra arguments through (`docker/run.sh
--no-build`) and honours a pre-set `XAUTH` to skip detection.

## Serial port

The port is mapped in `docker-compose.yml` (default `/dev/ttyUSB0`).
Find your adapter's device on the host and override:

```
ls /dev/ttyUSB* /dev/ttyACM*
SERIAL_PORT=/dev/ttyACM0 docker/run.sh
```

The container is added to the host's `dialout` group (default gid 18,
Debian/Ubuntu). On other distros check the gid and override:

```
getent group dialout          # e.g. dialout:x:985:
DIALOUT_GID=985 docker/run.sh
```

If you get `Permission denied` on the port, the group mapping is wrong;
if you get `device busy`, another process (getty, screen, the GUI itself)
has the port open — close it first.

## X11

The container draws into the host X server via `/tmp/.X11-unix` and
`DISPLAY` (auto-detected, default `:0`). It also mounts your X cookie
file so the X server accepts it — this is what fixes the
**`Authorization required, but no authorization protocol specified`**
error.

The cookie file's location depends on your session:

| Session | Cookie file |
|---------|-------------|
| X11 | `~/.Xauthority` (the default — nothing to do) |
| Wayland (GNOME, the Fedora default) | `$XDG_RUNTIME_DIR/.mutter-Xwaylandauth.*` |

`run.sh` detects this automatically. To do it by hand:

```
ls $XDG_RUNTIME_DIR/.mutter-Xwaylandauth.*
XAUTH=$XDG_RUNTIME_DIR/.mutter-Xwaylandauth.AZC703 \
    docker compose -f docker/docker-compose.yml up --build
```

Notes:

- if the file you point `XAUTH` at does not exist, Docker silently
  creates an empty **directory** at that path — delete it and re-check
  the path,
- fallback if you cannot locate the cookie file: `xhost +local:` on the
  host (allows any local client; remove with `xhost -local:`),
- on Wayland-only sessions X11 apps still work via the XWayland socket.

Windows/macOS: Docker Desktop has no X11 socket to share — run the GUI
natively there (see the main README) instead of in a container.

## Notes

- GUI settings (last port/mode) persist in the `ps3syscon-config` volume.
- Scan reports and log saves use a file dialog; save them to a path you
  can reach (e.g. mount your home dir read-write and pick a folder in it).
- The image is `fedora:43`; swap the base in `Dockerfile` if you prefer
  another distro.
