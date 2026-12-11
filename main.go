// techo5-jarvis gives the device the Jarvis skin: a heads-up display's palette, cards and a faint grid
// and ring behind the home clock. Nothing of it runs while the screen is drawn; the program puts the
// picture and the pack once, and keeps the connection open, as the skin goes when it closes.
package main

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"os/signal"
	"syscall"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

//go:embed pack.json
var pack []byte

//go:embed assets/jarvis-bg.png
var background []byte

const backgroundName = "jarvis-bg.png"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	c, err := addonapi.Dial(ctx, "")
	if err != nil {
		return err
	}
	defer c.Close()

	if _, err := c.PutSkinFile(ctx, backgroundName, background); err != nil {
		return err
	}
	warnings, err := c.SetSkinPack(ctx, pack)
	if err != nil {
		return err
	}
	for _, w := range warnings {
		log.Printf("skin warning: %s", w)
	}

	for {
		select {
		case <-ctx.Done():
			return c.ClearSkin(context.Background())
		case ev, ok := <-c.Events():
			if !ok {
				if err := c.Err(); err != nil {
					return err
				}
				return errors.New("the daemon closed the connection")
			}
			if ev.Event == addonapi.EventShutdown {
				return c.ClearSkin(context.Background())
			}
		}
	}
}
