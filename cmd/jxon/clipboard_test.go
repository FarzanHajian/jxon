// Copyright 2026 Farzan Hajian
//
// Licensed under the Apache License, Version 2.0.
// See LICENSE.txt in the project root.

package main

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"
)

// stubClipboard makes readClipboard return text and err for one test.
func stubClipboard(t *testing.T, text string, err error) {
	t.Helper()
	orig := readClipboard
	readClipboard = func() (string, error) { return text, err }
	t.Cleanup(func() { readClipboard = orig })
}

func TestTreeFromClipboard(t *testing.T) {
	stubClipboard(t, `{"a": [1, true]}`, nil)
	got, err := treeFromClipboard()
	if err != nil {
		t.Fatal(err)
	}
	if node := got.find(treePosition{"a", "[1]"}); node == nil {
		t.Fatalf("a[1] not found in %s", got.String(2, 0))
	}
}

func TestTreeFromClipboardStripsBOMAndWhitespace(t *testing.T) {
	stubClipboard(t, "\uFEFF \r\n {\"a\": 1}\r\n", nil)
	if _, err := treeFromClipboard(); err != nil {
		t.Fatal(err)
	}
}

func TestTreeFromClipboardEmpty(t *testing.T) {
	for _, text := range []string{"", " \r\n\t", "\uFEFF"} {
		stubClipboard(t, text, nil)
		_, err := treeFromClipboard()
		if err == nil || err.Error() != "clipboard is empty" {
			t.Errorf("%q: got %v, want clipboard is empty", text, err)
		}
	}
}

func TestTreeFromClipboardInvalidJSON(t *testing.T) {
	stubClipboard(t, "not json", nil)
	_, err := treeFromClipboard()
	if err == nil || !strings.Contains(err.Error(), "failed to parse JSON") {
		t.Fatalf("got %v, want a parse error", err)
	}
}

func TestTreeFromClipboardReadError(t *testing.T) {
	readErr := errors.New("no clipboard utilities available")
	stubClipboard(t, "", readErr)
	_, err := treeFromClipboard()
	if !errors.Is(err, readErr) || !strings.HasPrefix(err.Error(), "cannot read the clipboard: ") {
		t.Fatalf("got %v, want a wrapped read error", err)
	}
}

type fakeFileInfo fs.FileMode

func (f fakeFileInfo) Name() string       { return "stdin" }
func (f fakeFileInfo) Size() int64        { return 0 }
func (f fakeFileInfo) Mode() fs.FileMode  { return fs.FileMode(f) }
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f fakeFileInfo) IsDir() bool        { return false }
func (f fakeFileInfo) Sys() any           { return nil }

func TestClipboardConflict(t *testing.T) {
	terminal := fakeFileInfo(os.ModeDevice | os.ModeCharDevice)
	tests := []struct {
		name  string
		args  []string
		stdin os.FileInfo
		want  error
	}{
		{"terminal", nil, terminal, nil},
		{"unknown stdin", nil, nil, nil},
		{"file argument", []string{"data.json"}, terminal, errTooManyInputs},
		{"pipe", nil, fakeFileInfo(os.ModeNamedPipe), errTooManyInputs},
		{"redirected file", nil, fakeFileInfo(0), errTooManyInputs},
	}
	for _, tt := range tests {
		if got := clipboardConflict(tt.args, tt.stdin); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestWrapText(t *testing.T) {
	got := wrapText("cannot read the clipboard: abcdefghij", 10)
	want := []string{"cannot", "read the", "clipboard:", "abcdefghij"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := wrapText("abcdefghijk", 4); strings.Join(got, "|") != "abcd|efgh|ijk" {
		t.Errorf("long word: got %q", got)
	}
}
