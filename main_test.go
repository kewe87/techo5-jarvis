package main

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func TestTheSkinFits(t *testing.T) {
	warnings, err := addonapi.ValidSkinPack(skinPack, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Errorf("warnings: %v", warnings)
	}
}

func TestTheTurnPackNamesOnlyFramesItHas(t *testing.T) {
	pack, err := turnPack()
	if err != nil {
		t.Fatal(err)
	}
	names, err := frameNames()
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, n := range names {
		have[n] = true
	}
	if err := addonapi.ValidTurnPack(&pack, func(n string) bool { return have[n] }); err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, ph := range pack.Phases {
		for _, l := range [][]string{ph.Frames, ph.Loud, ph.Night} {
			for _, n := range l {
				used[n] = true
			}
		}
	}
	if pack.Dock == nil || !have[pack.Dock.Rest] {
		t.Fatal("no still to rest with")
	}
	used[pack.Dock.Rest] = true
	for n := range have {
		if !used[n] {
			t.Errorf("frame %s is put but no phase uses it", n)
		}
	}
}

func TestTheFramesFitTheDevicesBudget(t *testing.T) {
	names, err := frameNames()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) > addonapi.MaxTurnFrames {
		t.Fatalf("%d frames, at most %d", len(names), addonapi.MaxTurnFrames)
	}
	var cost int
	for _, n := range names {
		b, err := turnFrames.ReadFile("assets/turn/" + n + ".png")
		if err != nil {
			t.Fatal(err)
		}
		w, h, err := addonapi.TurnFrameDimensions(b)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if err := addonapi.TurnFrameSize(w, h); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if len(b) > 256<<10 {
			t.Errorf("%s is %d bytes, at most 256 KB", n, len(b))
		}
		cost += w * h * 4
	}
	if cost > addonapi.MaxTurnBudget {
		t.Fatalf("the frames take %d bytes decoded, at most %d", cost, addonapi.MaxTurnBudget)
	}
	t.Logf("%d frames, %d of %d bytes", len(names), cost, addonapi.MaxTurnBudget)
}

func TestTheDeviceTakesTheRingsProgram(t *testing.T) {
	cost, err := addonapi.ValidTurnShader(ringProgram)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("cost %d of %d, %d of %d bytes", cost.Total, addonapi.MaxShaderCost, len(ringProgram), addonapi.MaxShaderSource)
	pack, err := turnPack()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{addonapi.TurnListening, addonapi.TurnThinking, addonapi.TurnReplying, addonapi.TurnDone, addonapi.TurnFailed} {
		if ref := pack.Phases[name].Shader; ref == nil || ref.Name != ringName {
			t.Errorf("%s: drawn by %v, not by %s", name, ref, ringName)
		}
	}
}
