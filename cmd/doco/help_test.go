package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	bb := bytes.NewBuffer([]byte{})
	printHelp(bb)

	if !strings.Contains(bb.String(), help) {
		t.Fatal("expected output")
	}

	if !strings.Contains(bb.String(), "--folder") {
		t.Fatal("expected flags")
	}

	if !strings.Contains(bb.String(), "--output") {
		t.Fatal("expected flags")
	}
}
