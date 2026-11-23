#!/bin/sh
# Kiosk launcher, started from the Raspberry Pi's openbox autostart.
# Keeps the app running: it comes back after an Esc or a crash.
set -eu

cd "$HOME/rpi-overlay"

# Never blank: a blanked panel drops the HDMI signal.
xset s off
xset s noblank
xset -dpms

while true; do
    # Starting with no connected output makes ebiten panic, and starting while
    # the connector settles can place the window off screen.
    until xrandr --query | grep -qE "^[A-Za-z0-9-]+ connected"; do
        sleep 2
    done
    ./rpi-overlay >> /dev/shm/rpi-overlay.log 2>&1 || true
    sleep 2
done
