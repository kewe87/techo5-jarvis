# techo5-jarvis

A TECHO5 add-on with the Jarvis look, in two parts:

- **The skin** (`screen.skin`): a near-black ground with cyan and amber, glowing cards, the Saira font, and a
  faint heads-up display grid with corner brackets and a ring behind the home clock.
- **The turn screen** (`turn.style`): the ring, which swells with your voice as it listens, runs its arcs
  and sweep while it thinks, and blooms with the answer as it replies. It shows no words of the turn;
  the device draws the phase's name above it.

It runs on the Echo Shows and the Echo Spot. On a 2nd gen Echo Show 8 with the
[Jarvis edition](https://github.com/kewe87/techo5) the graphics chip draws the ring live (`turn.shader`), which follows
the voice in every tick and turns without steps. Everywhere else, and at night, the device plays the frames of the same ring.

Since 0.4.0 the add-on needs a device that knows `turn3`, an extension of that fork. The original TECHO5 stays with
0.3.0 from its own catalog, which is the same ring in frames.

> **Disclaimer.** This is an independent, non-commercial fan project. It is not affiliated with, endorsed by or sponsored by Marvel, The Walt Disney Company or their affiliates. "J.A.R.V.I.S." is used only to describe the style of the look; all trademarks belong to their owners. No artwork, logos, audio or footage from any film or franchise is included: every graphic is drawn by code.

Choose it under **Screen skin** on the device or in Home Assistant, listed as *Jarvis (techo5-jarvis)*.
Nothing of the add-on runs while the screen is drawn: it puts one picture and one skin pack when it starts
and keeps the connection open.

## What is in it

| File | What it is |
| --- | --- |
| `pack.json` | The skin pack: colors, font, cards, the way active tiles show their state, the background picture. |
| `assets/jarvis-bg.png` | The background, 1280 by 800: the grid, brackets and the ring at rest. |
| `turn.json` | The turn pack: which frame each phase plays, and that the device draws a heading and no words. |
| `assets/turn/` | The 29 frames of the ring, 336 by 336 with transparency and no header: `spin_*` as the loop for listening and replying (`spin_0` for done), `think_*` as one turn of the arcs, `ear_*` and `mouth_*` by how loud the voice is, and `warn`. |
| `assets/jarvis.frag` | The ring as a drawing program for the graphics chip, worked out from the same sums as the frames. |
| `addon.json` | The add-on's manifest.
| `main.go` | Puts the picture and the pack, waits for the daemon to stop. |
| `check.sh` | Builds it and runs it against `techo5-addon-fake`, which checks the skin as a device does and draws previews into `out/`. |

The background is drawn by the display code of the Jarvis skin that TECHO5 builds in on some forks. To make
it again, run `TestWriteJarvisBackdrop` in `echod/internal/feature/display` with `JARVIS_BACKDROP_OUT` set
to the file, and `TestWriteJarvisTurnFrames` with `JARVIS_FRAMES_OUT` set to the folder for the frames.
The frames take 12.2 of the 12.6 MB a turn pack may use.

## Checking it

```
./check.sh /path/to/techo5
```

Every text color reaches 4.5:1 against the ground, the cards and the background picture, which the pack
check enforces.
