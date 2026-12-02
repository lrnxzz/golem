package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateMatchesTheSample(t *testing.T) {
	const dir = "../../internal/sample"

	want, err := os.ReadFile(filepath.Join(dir, generated))
	if err != nil {
		t.Fatal(err)
	}

	got, err := generate(dir)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, want) {
		t.Errorf("%s is stale: run go generate in %s", generated, dir)
	}
}

func TestGenerateRejects(t *testing.T) {
	rejected := map[string]string{
		"state":     "nowhere is not a state of the protocol",
		"duplicate": "are both play clientbound 0x01",
		"layout":    "has no layout",
		"tag":       "cannot be tagged var",
	}

	for name, reason := range rejected {
		dir := filepath.Join("testdata", name)

		_, err := generate(dir)
		if err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: err = %v, want it to say %q", name, err, reason)
		}
	}
}
