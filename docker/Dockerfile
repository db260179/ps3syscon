# PS3 syscon GUI (v3) — tkinter app with serial port access
# Build from the repo root:  docker build -f docker/Dockerfile .
FROM fedora:43

# tkinter + pip. The GUI needs an X11 display at runtime (see README.md).
RUN dnf install -y python3 python3-tkinter python3-pip \
    && dnf clean all

WORKDIR /app

# The GUI is a single file
COPY python-gui/v3/ps3_syscon_gui.py .

RUN python3 -m pip install --no-cache-dir pyserial pycryptodomex

# The container exits when the GUI window is closed
ENTRYPOINT ["python3", "ps3_syscon_gui.py"]
