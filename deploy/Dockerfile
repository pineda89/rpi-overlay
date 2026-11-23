# Build environment for the Raspberry Pi binary. Ebiten needs cgo on Linux, so
# it cannot be cross-compiled with a plain GOOS/GOARCH.
#
# Debian 13 to match the glibc of Raspberry Pi OS (trixie); linux/arm64 runs
# native on an Apple Silicon host, with no emulation.
FROM golang:1.27-trixie

# What Ebiten's GLFW backend links against on Linux. These are the -dev
# packages: only headers and link stubs, since the Pi already has the runtime
# libraries because Xorg runs there.
RUN apt-get update && apt-get install -y --no-install-recommends \
      pkg-config \
      libgl-dev \
      libx11-dev \
      libxrandr-dev \
      libxcursor-dev \
      libxinerama-dev \
      libxi-dev \
      libxxf86vm-dev \
      libasound2-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
