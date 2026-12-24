// Copyright 2026 Farzan Hajian
//
// Licensed under the Apache License, Version 2.0.
// See LICENSE.txt in the project root.

package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/awesome-gocui/gocui"
)

// readClipboard returns the clipboard's text. It is a variable so tests can
// replace it: CI machines usually have no clipboard. On Linux, atotto/clipboard
// runs xclip, xsel or wl-paste, which must be installed separately.
var readClipboard = clipboard.ReadAll

var errTooManyInputs = errors.New("too many inputs: -c/--clipboard can't be combined with a file or piped input")

// treeFromClipboard parses the clipboard's text as a JSON document.
func treeFromClipboard() (treeNode, error) {
	text, err := readClipboard()
	if err != nil {
		return nil, fmt.Errorf("cannot read the clipboard: %w", err)
	}
	text = strings.TrimSpace(strings.TrimPrefix(text, "\uFEFF"))
	if text == "" {
		return nil, errors.New("clipboard is empty")
	}
	return fromBytes([]byte(text))
}

// clipboardConflict reports whether another input was given alongside
// -c/--clipboard: a file argument, or stdin that is a pipe or a redirected
// file. stdin may be nil when it can't be inspected.
func clipboardConflict(args []string, stdin os.FileInfo) error {
	if len(args) > 0 || (stdin != nil && stdinRedirected(stdin)) {
		return errTooManyInputs
	}
	return nil
}

// reports whether the user piped or redirected something into jxon.
func stdinRedirected(fi os.FileInfo) bool {
	return fi.Mode()&os.ModeNamedPipe != 0 || fi.Mode().IsRegular()
}

func pasteDocument(g *gocui.Gui, v *gocui.View) error {
	t, err := treeFromClipboard()
	if err != nil {
		messageText = err.Error()
		return nil
	}
	tree = t
	originalTree = nil
	filterActive = false
	filterTerm = ""
	searchOpen = false
	helpWindowToggle = false
	redrawFromTop(g)
	return nil
}

// wrapText breaks s into lines of at most width runes, at spaces where it can.
func wrapText(s string, width int) []string {
	width = max(width, 1)
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			for len([]rune(word)) > width {
				if line != "" {
					lines = append(lines, line)
					line = ""
				}
				r := []rune(word)
				lines = append(lines, string(r[:width]))
				word = string(r[width:])
			}
			switch {
			case line == "":
				line = word
			case len([]rune(line))+1+len([]rune(word)) <= width:
				line += " " + word
			default:
				lines = append(lines, line)
				line = word
			}
		}
		lines = append(lines, line)
	}
	return lines
}
