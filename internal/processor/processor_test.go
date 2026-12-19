package processor

import (
	"bytes"
	"strings"
	"testing"
)

func TestProcess_Template(t *testing.T) {
	var out bytes.Buffer
	cfg := Config{Template: "{n}: https://{line}"}
	_, err := Process(strings.NewReader("alpha\nbeta\n"), &out, cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := "1: https://alpha\n2: https://beta\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestProcess_DedupAndOrder(t *testing.T) {
	var out bytes.Buffer
	cfg := Config{Dedup: true}
	_, err := Process(strings.NewReader("b\na\nb\nc\na\n"), &out, cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := "b\na\nc\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestProcess_KeepDropAndReplace(t *testing.T) {
	var out bytes.Buffer
	cfg := Config{
		KeepFilters: []string{"example.com"},
		DropFilters: []string{"dev."},
		Replaces:    []ReplacePair{{Select: "http://", Replace: "https://"}},
	}
	input := "http://api.example.com\nhttp://dev.example.com\nhttp://admin.test.com\n"
	_, err := Process(strings.NewReader(input), &out, cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.example.com\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}
