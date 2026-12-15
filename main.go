// techo5-jarvis gives the device the Jarvis look: the skin for the whole screen (a heads-up display's
// palette, cards and a faint grid and ring behind the home clock) and the turn screen, a ring that
// listens, thinks and answers. Where the device runs an add-on's drawing program (turn3, the 2nd gen Echo
// Show 8 with this fork), its graphics chip draws the ring; everywhere else the device plays the frames.
// This program puts the pictures, the drawing program and the packs once, and keeps the connection open,
// as they go when it closes.
package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os/signal"
	"path"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

//go:embed pack.json
var skinPack []byte

//go:embed turn.json
var turnPackJSON []byte

//go:embed assets/jarvis-bg.png
var background []byte

//go:embed assets/turn/*.png
var turnFrames embed.FS

//go:embed assets/jarvis.frag
var ringProgram string

// ringName is what turn.json calls the drawing program.
const ringName = "ring"

const backgroundName = "jarvis-bg.png"

// putEvery keeps the frames to the ten a second the daemon asks for, well inside its 20.
const putEvery = 100 * time.Millisecond

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

// turnPack is turn.json as the API's own type reads it, so a key it does not know is refused here.
func turnPack() (addonapi.TurnPack, error) {
	var p addonapi.TurnPack
	dec := json.NewDecoder(bytes.NewReader(turnPackJSON))
	dec.DisallowUnknownFields()
	return p, dec.Decode(&p)
}

// frameNames are the frames the turn pack uses, from the files that came with the program.
func frameNames() ([]string, error) {
	entries, err := turnFrames.ReadDir("assets/turn")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		names = append(names, strings.TrimSuffix(e.Name(), path.Ext(e.Name())))
	}
	sort.Strings(names)
	return names, nil
}

func run(ctx context.Context) error {
	pack, err := turnPack()
	if err != nil {
		return fmt.Errorf("turn.json: %w", err)
	}
	c, err := addonapi.Dial(ctx, "")
	if err != nil {
		return err
	}
	defer c.Close()

	if _, err := c.PutSkinFile(ctx, backgroundName, background); err != nil {
		return err
	}
	warnings, err := c.SetSkinPack(ctx, skinPack)
	if err != nil {
		return err
	}
	for _, w := range warnings {
		log.Printf("skin warning: %s", w)
	}

	names, err := frameNames()
	if err != nil {
		return err
	}
	for _, name := range names {
		b, err := turnFrames.ReadFile("assets/turn/" + name + ".png")
		if err != nil {
			return err
		}
		if _, err := c.PutTurnFrame(ctx, name, b); err != nil {
			return fmt.Errorf("frame %s: %w", name, err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(putEvery):
		}
	}
	res, err := c.PutTurnShader(ctx, ringName, ringProgram, nil)
	if err != nil {
		return fmt.Errorf("the drawing program: %w", err)
	}
	log.Printf("drawing program put: cost %d of %d, this device draws the %s", res.Cost, res.Budget, res.Draws)
	if err := c.SetTurnPack(ctx, pack); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return letGo(c)
		case ev, ok := <-c.Events():
			if !ok {
				if err := c.Err(); err != nil {
					return err
				}
				return errors.New("the daemon closed the connection")
			}
			switch ev.Event {
			case addonapi.EventShutdown:
				return letGo(c)
			case addonapi.EventTurnShaderState:
				var s addonapi.TurnShaderState
				if err := json.Unmarshal(ev.Data, &s); err == nil {
					log.Printf("drawing program: %s %s", s.State, s.Reason)
				}
			}
		}
	}
}

func letGo(c *addonapi.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return errors.Join(c.ClearSkin(ctx), c.ClearTurnPack(ctx))
}
