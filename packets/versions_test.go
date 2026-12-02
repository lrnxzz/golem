package packets

import (
	"testing"

	"github.com/lrnxzz/golem/packets/v765"
)

func TestGet(t *testing.T) {
	version, found := Get(765)

	if !found || version.Name != "1.20.4" {
		t.Fatalf("got %v, want the version of 1.20.4", version)
	}
	if version.Packets() != v765.Packets() {
		t.Error("the packets of 765 are not the packets of v765")
	}
}

func TestGetKnowsOnlyWhatItHas(t *testing.T) {
	if version, found := Get(1); found {
		t.Errorf("got %v for a protocol nobody declared", version)
	}
}
