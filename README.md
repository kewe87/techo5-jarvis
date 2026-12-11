# techo5-jarvis

A TECHO5 add-on that gives the screen the Jarvis skin: a near-black ground with cyan and amber, glowing
cards, the Saira font, and a faint heads-up display grid with corner brackets and a ring behind the home
clock. It needs the `screen.skin` capability (`skin1`) and runs on the Echo Shows and the Echo Spot.

Choose it under **Screen skin** on the device or in Home Assistant, listed as *Jarvis (techo5-jarvis)*.
Nothing of the add-on runs while the screen is drawn: it puts one picture and one skin pack when it starts
and keeps the connection open.

## What is in it

| File | What it is |
| --- | --- |
| `pack.json` | The skin pack: colors, font, cards, the way active tiles show their state, the background picture. |
| `assets/jarvis-bg.png` | The background, 1280 by 800: the grid, brackets and the ring at rest. |
| `addon.json` | The add-on's manifest. |
| `main.go` | Puts the picture and the pack, waits for the daemon to stop. |
| `check.sh` | Builds it and runs it against `techo5-addon-fake`, which checks the skin as a device does and draws previews into `out/`. |

The background is drawn by the display code of the Jarvis skin that TECHO5 builds in on some forks. To make
it again, run `TestWriteJarvisBackdrop` in `echod/internal/feature/display` with `JARVIS_BACKDROP_OUT` set
to the file.

## Checking it

```
./check.sh /path/to/techo5
```

Every text color reaches 4.5:1 against the ground, the cards and the background picture, which the pack
check enforces.
