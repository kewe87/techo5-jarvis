package main

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func TestTheSkinFits(t *testing.T) {
	warnings, err := addonapi.ValidSkinPack(pack, map[string][]byte{backgroundName: background})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Errorf("warnings: %v", warnings)
	}
}
