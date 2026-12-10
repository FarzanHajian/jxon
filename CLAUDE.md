# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

**jxon** (`github.com/FarzanHajian/jxon`): an interactive terminal JSON explorer. JSON is piped on stdin (`cat data.json | jxon`) and shown as a collapsible tree, with the selected subtree's JSON and its access path (e.g. `["barack"]["barack_3"][0]`) in side panes. Written in Go as a single `main` package in `cmd/jxon/` (the standard Go layout, so the binary is named `jxon`), with [awesome-gocui/gocui](https://github.com/awesome-gocui/gocui) (a maintained fork of `jroimartin/gocui` that uses the tcell backend) and [atotto/clipboard](https://github.com/atotto/clipboard) (for copying a node's JSON) as the only direct dependencies.

jxon is a fork of the unmaintained [gulyasm/jsonui](https://github.com/gulyasm/jsonui) and is being modernized before new features are added. Any `jsonui` names still in the code, docs, file names or `.gitignore` are leftovers that should become `jxon`. The TUI library is deliberately **not** being replaced (no Bubble Tea/tview rewrite), so keep the existing gocui structure. awesome-gocui's API differs from the original gocui: `NewGui(mode, supportOverlaps)`, `SetView(..., overlaps byte)`, and `MoveCursor(dx, dy)` without a third argument. Compare errors with `errors.Is` against `gocui.ErrUnknownView` and `gocui.ErrQuit`. `View.Buffer()` also differs: awesome-gocui *joins* lines with `"\n"`, while the original added `"\n"` after every line. So line counts derived from `Buffer()` are one lower than in upstream. Use `View.LinesHeight()` for line counts. The cursor is also different: in awesome-gocui `View.Cursor()` is a *buffer* line, not a row relative to the visible area, so never add `Origin()` to it. `MoveCursor` scrolls the origin to keep the cursor visible. `View.Clear()` also resets the cursor and origin to 0,0 (the original only erased the text). So any redraw that calls `Clear()` must save `Cursor()`/`Origin()` first and restore them, as `drawTree` does. jxon depends on an untagged `master` pseudo-version of awesome-gocui, because the last tag (v1.1.0, Jan 2022) draws the highlighted line in the wrong place once a view scrolls (upstream issue #118, fixed in #119 but never tagged). Don't downgrade to `@latest`/v1.1.0. awesome-gocui also always adds bold to highlight colors (the original didn't). Terminals draw bold *palette* colors as their bright variants, so black on green turns into grey on green. That's why the GUI runs in `gocui.OutputTrue` and the selection colors (`SelFgColor`/`SelBgColor`, set in `layout` in `jxon.go`) are RGB. Don't switch back to `OutputNormal`, which also truncates RGB colors to the 16-color palette.

## Commands

This is a Go module that needs Go 1.26 or newer (set by current `golang.org/x/sys`). There is no Makefile: use the `go` command directly. staticcheck is pinned as a module tool in `go.mod`, so it needs no separate install.

- `go build ./cmd/jxon`: builds `jxon` / `jxon.exe` in the current directory
- `go install ./cmd/jxon`: installs it into `$(go env GOPATH)/bin`
- `go vet ./...` and `go tool staticcheck ./...`: lint (they replace upstream's golint)
- `gofmt -l .`: list files with formatting issues (Go files use LF line endings, even on Windows)
- `go test ./...`: all tests
- `go test -coverprofile=coverage.out ./...` then `go tool cover -html=coverage.out`: coverage
- `go test -run TestFilterKeepsOriginalArrayIndices ./cmd/jxon`: a single test
- To run it manually: `go build ./cmd/jxon && ./jxon < sample-files/test.json`. `sample-files/` also has `test_big.json` (an array of 5 records) and `test_list.json` (a top-level array). These are sample inputs for manual runs. No test reads them.

## Architecture

The source is in `cmd/jxon/`:

- **`tree.go`**: the data model. `newTree` turns the result of `json.Unmarshal` into `interface{}` and then into a `treeNode` tree. `complexNode` holds objects (a map, rendered with keys sorted), `listNode` holds arrays, and `stringNode`, `floatNode`, `boolNode` and `nilNode` are leaves. All of them embed `baseTreeNode`, which holds the `expanded` flag. Each node does two kinds of rendering: `draw(writer, padding, lvl)` writes the box-drawing tree outline shown in the tree pane, and `String(padding, lvl)` writes pretty-printed JSON for the text pane. `find(treePosition)` walks a path of keys and indices down to a node. `filter(term, keys, values)` returns a pruned copy that keeps only the matches and their ancestors (a key match keeps its whole value), and `clone()` deep-copies, so a filtered tree never shares nodes, or their `expanded` state, with the original. A filtered `listNode` records each element's original index in `indices`, which `draw` uses for its `[i]` labels and `find` maps back, so paths stay valid for the original document.
- **`jxon.go`**: the gocui UI, plus a `--version` flag. It has three views (`tree`, `text`, `path`) plus two overlays: the help (`helpWindowToggle`) and the `/` search prompt (`searchOpen`). Their layout comes from percentage/margin `viewPositions`. The tree being shown lives in a package-level global `tree`. While a filter is active (`filterActive`), `tree` holds the filtered sub-document and `originalTree` holds the full one, and every new filter starts from `originalTree`. `layout()` makes the prompt the current view while it's open, and the tree view otherwise. Key bindings are registered in `main`. In the editable prompt, gocui skips global rune bindings such as `q`, so they type letters instead of firing. View-specific bindings (Tab, Enter, Esc on `search`) run before both the editor and the global Esc.

**A key non-obvious detail:** the cursor's location in the data is not tracked in any state. `findTreePosition` rebuilds it by reading the tree view's rendered text buffer. It walks upward from the cursor line, strips the box-drawing characters (`cleanPatterns`) and the ` (+)` collapsed marker, and uses indentation (by counting spaces) to collect the ancestor labels. The result is a `treePosition` that is passed to `tree.find`. So any change to the output of `draw()` (prefixes, markers, labels such as `[0]` for list items, which come from `listNode.indices` when filtered, the `root` header line) must stay consistent with `cleanPatterns` and with `getPath`, which wraps non-index labels as `["key"]`.

Licensing: the project is Apache 2.0 (`LICENSE.txt`), inherited from upstream. Every `.go` file starts with a license header, followed by a blank line before `package` so it isn't read as a package doc comment. Files derived from upstream keep `// Copyright 2018 Máté Gulyás` plus `// Modified 2026 by Farzan Hajian (jxon project).`. New files written from scratch get only `// Copyright <year> Farzan Hajian`. Both then have the `Licensed under the Apache License, Version 2.0. See LICENSE.txt in the project root.` lines.

Other gotchas:
- `TestDrawTree` is skipped (`t.SkipNow()`): multi-level draw output isn't tested.
- When you add or change a key binding, update `helpMessage` in `jxon.go` and the Keys section of `README.md` too.
- Releases: `const version` in `cmd/jxon/version.go` is the single source of truth (`jxon --version` prints it). `.github/workflows/ci.yml` runs gofmt, vet and tests on pushes and PRs. On a push to `master` whose version has no `v<version>` tag yet, it builds linux/darwin (amd64, arm64) and windows/amd64 archives, then creates the tag and a GitHub Release with the archives attached. To release, bump `version` (and `CHANGELOG.md`) and push to master. Keep the `const version = "X.Y.Z"` line format, because the workflow reads it with `sed`.
- The demo GIF is `assets/jxon.gif`.
