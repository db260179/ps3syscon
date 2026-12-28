# Docker

Run the v3 GUI in a container that has access to your host's serial port
and X11 display, so nothing needs to be installed on the host except
Docker.

## Build and run

From the repo root:

```
docker compose -f docker/docker-compose.yml up --build
```

The tkinter window opens on your host desktop. Close it to stop the
container.

## Serial port

The port is mapped in `docker-compose.yml` (default `/dev/ttyUSB0`).
Find your adapter's device on the host and override:

```
ls /dev/ttyUSB* /dev/ttyACM*
SERIAL_PORT=/dev/ttyACM0 docker compose -f docker/docker-compose.yml up
```

The container is added to the host's `dialout` group (default gid 18,
Debian/Ubuntu). On other distros check the gid and override:

```
getent group dialout          # e.g. dialout:x:985:
DIALOUT_GID=985 docker compose -f docker/docker-compose.yml up
```

If you get `Permission denied` on the port, the group mapping is wrong;
if you get `device busy`, another process (getty, screen, the GUI itself)
has the port open — close it first.

## X11

The container draws into the host X server via `/tmp/.X11-unix` and
`DISPLAY` (auto-detected, default `:0`). This works on Linux desktop
sessions. If the window does not appear:

- check `echo $DISPLAY` on the host and pass it explicitly,
- **`Authorization required, but no authorization protocol
  specified`** — the X server refuses the container's client. Quick fix
  on the host: `xhost +local:` (allows local clients; remove with
  `xhost -local:`). Cleaner fix: run the container as your user with
  the host's X authority:
  ```
  docker run --rm -it -u $(id -u):$(id -g) \
      -e DISPLAY=$DISPLAY \
      -v /tmp/.X11-unix:/tmp/.X11-unix \
      -v $HOME/.Xauthority:/root/.Xauthority:ro \
      ps3syscon-gui
  ```
- on Wayland-only sessions X11 apps still work via the XWayland socket.

Windows/macOS: Docker Desktop has no X11 socket to share — run the GUI
natively there (see the main README) instead of in a container.

## Notes

- GUI settings (last port/mode) persist in the `ps3syscon-config` volume.
- Scan reports and log saves use a file dialog; save them to a path you
  can reach (e.g. mount your home dir read-write and pick a folder in it).
- The image is `fedora:43`; swap the base in `Dockerfile` if you prefer
  another distro.
