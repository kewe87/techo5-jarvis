# techo5-jarvis

A TECHO5 add-on with the Jarvis look, in two parts:

- **The skin** (`screen.skin`): a near-black ground with cyan and amber, glowing cards, the Saira font, a faint
  heads-up display grid behind the home clock, and the forecast, the rain map and the calendar laid out with a
  column, a board and small animations.
- **The turn screen** (`turn.style`, `turn.shader`): the ring, which swells with your voice as it listens, runs its
  arcs and sweep while it thinks, and blooms with the answer as it replies. When the answer is a page, the ring
  goes into the corner beside it and rests there, and now and then it turns.

On the 2nd gen Echo Show 8 the graphics chip draws the ring live. The other Echo Shows and the Echo Spot, and every device
at night, play the frames of the same ring and draw the pages as they are without a skin.

Since 0.5.0 the add-on needs a device that knows `skin2`, `turn3` and `turn4`, extensions of the
[Jarvis edition](https://github.com/kewe87/techo5), in a release newer than v1.6.77.1_kw87. The original TECHO5 stays with an older
version from its own catalog.

> **Disclaimer.** This is an independent, non-commercial fan project. It is not affiliated with, endorsed by or sponsored by Marvel, The Walt Disney Company or their affiliates. "J.A.R.V.I.S." is used only to describe the style of the look; all trademarks belong to their owners. No artwork, logos, audio or footage from any film or franchise is included: every graphic is drawn by code.

Choose it under **Complete look** in the device's settings, which puts on both parts at once, or either part alone
under **Screen skin** and **Turn screen**. Nothing of the add-on runs while the screen is drawn: it puts its pictures and
packs when it starts and keeps the connection open.

## What is in it

| File | What it is |
| --- | --- |
| `pack.json` | The skin pack: colors, font, cards, the way active tiles show their state, the grid and the pages. |
| `turn.json` | The turn pack: what each phase plays, the header, and that the ring goes into the corner. |
| `assets/turn/` | `rest`, the still in the corner, and the 29 frames of the ring, 336 by 336 with transparency and no header: `spin_*` as the loop for listening and replying (`spin_0` for done), `think_*` as one turn of the arcs, `ear_*` and `mouth_*` by how loud the voice is, and `warn`. |
| `assets/jarvis.frag` | The ring as a drawing program for the graphics chip, worked out from the same sums as the frames. |
| `addon.json` | The add-on's manifest. |
| `main.go` | Puts the pictures, the program and the packs, waits for the daemon to stop. |
| `check.sh` | Builds it and runs it against `techo5-addon-fake`, which checks the skin as a device does and draws previews into `out/`. |

The frames and the still were drawn by the display code of the ring that the Jarvis edition builds in. They take 12.5
of the 12.6 MB a turn pack may use.

## Checking it

```
./check.sh /path/to/techo5
```

Every text color reaches 4.5:1 against the ground and the cards, which the pack
check enforces.
