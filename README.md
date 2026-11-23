# rpi-overlay

A proof-of-concept overlay for the Raspberry Pi: a kiosk application that
covers the screen in black, draws on top of it, and is driven entirely from a
numeric keypad, with no mouse.

![Screenshot](docs/screenshot.png)

Written in Go with [Ebiten](https://ebitengine.org). It fits in a single file,
`main.go`.

## Keys

| Key | Action |
|---|---|
| 4 / 6 / 8 / 2 | move the selection (left / right / up / down) |
| 5 | activate the selected entry |
| Esc | quit (on the Pi, the launcher starts it again) |

The top-row digits, the arrow keys and Enter work too. While the menu is
hidden, the first key press only brings it back.

## Run locally

    go run . -window                     # 1280x720 window
    go run .                             # fullscreen
    go run . -shot docs/screenshot.png   # render one frame to a PNG and exit
    go test ./...

## Build for the Raspberry Pi

Ebiten needs cgo on Linux, so setting `GOOS`/`GOARCH` is not enough. The binary
is built in a `linux/arm64` container with the same glibc as Raspberry Pi OS
(Debian trixie):

    docker build --platform linux/arm64 -t rpi-overlay-builder deploy
    docker run --rm --platform linux/arm64 \
        -v "$PWD":/src:ro -v "$PWD/out":/out \
        rpi-overlay-builder \
        go build -buildvcs=false -trimpath -o /out/rpi-overlay .

## Install as a kiosk

Tested on a Raspberry Pi 4 running Raspberry Pi OS (Debian 13, 64-bit). The Pi
must boot straight into an Xorg session with openbox (automatic login plus
`exec startx` in `~/.bash_profile`) and have `libgles2` installed:

    sudo apt-get install -y xorg openbox libgles2

Without `libgles2` Ebiten cannot get a graphics context and fails with
`GLXBadFBConfig`.

Copy the binary and the launcher:

    ssh pi@raspberrypi.local 'mkdir -p ~/rpi-overlay'
    scp out/rpi-overlay deploy/kiosk.sh pi@raspberrypi.local:rpi-overlay/

Then start it from `~/.config/openbox/autostart`:

    ~/rpi-overlay/kiosk.sh &

`kiosk.sh` disables screen blanking, waits for a connected display, and
restarts the app whenever it exits. The log goes to `/dev/shm/rpi-overlay.log`,
in RAM, to keep writes off the SD card.
