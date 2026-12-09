// Copyright 2018 Máté Gulyás
// Modified 2026 by Farzan Hajian (jxon project).
//
// Licensed under the Apache License, Version 2.0.
// See LICENSE.txt in the project root.

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"runtime"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/awesome-gocui/gocui"
)

const (
	treeView = "tree"
	textView = "text"
	pathView = "path"
	helpView = "help"
)

type position struct {
	prc    float32
	margin int
}

type viewPosition struct {
	x0, y0, x1, y1 position
}

var helpWindowToggle = false

var viewPositions = map[string]viewPosition{
	treeView: {
		position{0.0, 0},
		position{0.0, 0},
		position{0.3, 2},
		position{0.9, 2},
	},
	textView: {
		position{0.3, 0},
		position{0.0, 0},
		position{1.0, 2},
		position{0.9, 2},
	},
	pathView: {
		position{0.0, 0},
		position{0.89, 0},
		position{1.0, 2},
		position{1.0, 2},
	},
}

const helpMessage = `
jxon - Help
----------------------------------------------
j/ArrowDown  ═  Move a line down
k/ArrowUp    ═  Move a line up
J/PageDown   ═  Move 15 lines down
K/PageUp     ═  Move 15 lines up
e/ENTER      ═  Toggle expand/collapse node
SPACE        ═  Copy node JSON to clipboard
ArrowRight   ═  Expand node
ArrowLeft    ═  Collapse node
E            ═  Expand all nodes
C            ═  Collapse all nodes
q/ctrl+c     ═  Exit
h/?          ═  Toggle help message
Esc          ═  Close help message
`

var tree treeNode

func main() {
	log.SetFlags(0)

	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: jxon [--version] [file]")
		fmt.Fprintln(os.Stderr, "  With no file, JSON is read from standard input.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("jxon", version)
		return
	}

	var err error
	r, err := openInput(flag.Args())
	if err != nil {
		fmt.Fprintf(os.Stderr, "jxon: %v\n\n", err)
		flag.Usage()
		os.Exit(2)
	}
	tree, err = fromReader(r)
	if err != nil {
		log.Fatalln(err)
	}

	g, err := gocui.NewGui(gocui.OutputTrue, false)
	if err != nil {
		log.Panicln(err)
	}
	defer g.Close()

	g.SetManagerFunc(layout)

	if err := g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding("", 'q', gocui.ModNone, quit); err != nil {
		log.Panicln(err)
	}

	if err := g.SetKeybinding(treeView, 'k', gocui.ModNone, cursorMovement(-1)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, 'j', gocui.ModNone, cursorMovement(1)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeyArrowUp, gocui.ModNone, cursorMovement(-1)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeyArrowDown, gocui.ModNone, cursorMovement(1)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, 'K', gocui.ModNone, cursorMovement(-15)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, 'J', gocui.ModNone, cursorMovement(15)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeyPgup, gocui.ModNone, cursorMovement(-15)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeyPgdn, gocui.ModNone, cursorMovement(15)); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, 'e', gocui.ModNone, toggleExpand); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeyEnter, gocui.ModNone, toggleExpand); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeySpace, gocui.ModNone, copyNode); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, 'E', gocui.ModNone, expandAll); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, 'C', gocui.ModNone, collapseAll); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeyArrowRight, gocui.ModNone, expand); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding(treeView, gocui.KeyArrowLeft, gocui.ModNone, collapse); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding("", 'h', gocui.ModNone, toggleHelp); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding("", '?', gocui.ModNone, toggleHelp); err != nil {
		log.Panicln(err)
	}
	if err := g.SetKeybinding("", gocui.KeyEsc, gocui.ModNone, closeHelp); err != nil {
		log.Panicln(err)
	}
	if err := g.MainLoop(); err != nil && !errors.Is(err, gocui.ErrQuit) {
		log.Panicln(err)
	}
}

func openInput(args []string) (io.ReadCloser, error) {
	if len(args) > 1 {
		return nil, errors.New("too many arguments")
	}
	if len(args) == 1 {
		return os.Open(args[0])
	}
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		eof := "Ctrl+D"
		if runtime.GOOS == "windows" {
			eof = "F6 then Enter"
		}
		fmt.Fprintf(os.Stderr, "( jxon is reading JSON from the keyboard; press %s to finish (Ctrl+C to quit) )\n", eof)
	}
	return io.NopCloser(os.Stdin), nil
}

func (p position) getCoordinate(max int) int {
	// value = prc * MAX + abs
	return int(p.prc*float32(max)) - p.margin
}

func (vp viewPosition) getCoordinates(maxX, maxY int) (int, int, int, int) {
	var x0 = vp.x0.getCoordinate(maxX)
	var y0 = vp.y0.getCoordinate(maxY)
	var x1 = vp.x1.getCoordinate(maxX)
	var y1 = vp.y1.getCoordinate(maxY)
	return x0, y0, x1, y1
}

func layout(g *gocui.Gui) error {
	var views = []string{treeView, textView, pathView}
	maxX, maxY := g.Size()
	for _, view := range views {
		x0, y0, x1, y1 := viewPositions[view].getCoordinates(maxX, maxY)
		if v, err := g.SetView(view, x0, y0, x1, y1, 0); err != nil {
			if !errors.Is(err, gocui.ErrUnknownView) {
				return err
			}
			v.SelFgColor = gocui.NewRGBColor(12, 12, 12)
			v.SelBgColor = gocui.NewRGBColor(19, 161, 14)
			v.Title = " " + view + " "
			if v.Name() == treeView {
				v.Highlight = true
				drawTree(g, tree)
			}
			if v.Name() == textView {
				drawJSON(g)
			}

		}
	}
	if helpWindowToggle {
		height := strings.Count(helpMessage, "\n") + 1
		width := -1
		for _, line := range strings.Split(helpMessage, "\n") {
			width = int(math.Max(float64(width), float64(len(line)+2)))
		}
		if v, err := g.SetView(helpView, maxX/2-width/2, maxY/2-height/2, maxX/2+width/2, maxY/2+height/2, 0); err != nil {
			if !errors.Is(err, gocui.ErrUnknownView) {
				return err
			}
			fmt.Fprint(v, helpMessage)

		}
	} else {
		g.DeleteView(helpView)
	}
	_, err := g.SetCurrentView(treeView)
	if err != nil {
		log.Fatal("failed to set current view: ", err)
	}
	return nil

}
func getPath(g *gocui.Gui) string {
	p := findTreePosition(g)
	for i, s := range p {
		transformed := s
		if !strings.HasPrefix(s, "[") && !strings.HasSuffix(s, "]") {
			transformed = fmt.Sprintf("[%q]", s)
		}
		p[i] = transformed
	}
	return strings.Join(p, "")
}

func drawPath(g *gocui.Gui) error {
	pv, err := g.View(pathView)
	if err != nil {
		log.Fatal("failed to get pathView", err)
	}
	p := getPath(g)
	pv.Clear()
	fmt.Fprint(pv, p)
	return nil
}
func drawJSON(g *gocui.Gui) error {
	dv, err := g.View(textView)
	if err != nil {
		log.Fatal("failed to get textView", err)
	}
	p := findTreePosition(g)
	treeTodraw := tree.find(p)
	if treeTodraw != nil {
		dv.Title = " " + textView + " "
		dv.Clear()
		fmt.Fprint(dv, treeTodraw.String(2, 0))
	}
	return nil
}

func lineBelow(v *gocui.View, d int) bool {
	_, y := v.Cursor()
	line, err := v.Line(y + d)
	return err == nil && line != ""
}

func countIndex(s string) int {
	count := 0
	for _, c := range s {
		if c == ' ' {
			count++
		}
	}
	return count
}

func getLine(s string, y int) string {
	lines := strings.Split(s, "\n")
	return lines[y]
}

var cleanPatterns = []string{
	treeSignUpEnding,
	treeSignDash,
	treeSignUpMiddle,
	treeSignVertical,
	" (+)",
}

func findTreePosition(g *gocui.Gui) treePosition {
	v, err := g.View(treeView)
	if err != nil {
		log.Fatal("failed to get treeview", err)
	}
	path := treePosition{}
	ci := -1
	_, y := v.Cursor()
	s := v.Buffer()
	for cy := y; cy >= 0; cy-- {
		line := getLine(s, cy)
		for _, pattern := range cleanPatterns {
			line = strings.ReplaceAll(line, pattern, "")
		}

		if count := countIndex(line); count < ci || ci == -1 {
			path = append(path, strings.TrimSpace(line))
			ci = count
		}
	}
	for i := len(path)/2 - 1; i >= 0; i-- {
		opp := len(path) - 1 - i
		path[i], path[opp] = path[opp], path[i]
	}

	return path[1:]
}

func drawTree(g *gocui.Gui, tree treeNode) error {
	tv, err := g.View(treeView)
	if err != nil {
		log.Fatal("failed to get treeView", err)
	}

	cx, cy := tv.Cursor()
	ox, oy := tv.Origin()
	tv.Clear()
	tree.draw(tv, 2, 0)

	lastLine := tv.LinesHeight() - 2
	if cy > lastLine {
		cy = lastLine
	}

	_, height := tv.Size()
	if maxOrigin := max(lastLine-height+1, 0); oy > maxOrigin {
		oy = maxOrigin
	}
	tv.SetOrigin(ox, oy)
	tv.SetCursor(cx, cy)

	tv.MoveCursor(0, 0)

	return nil
}

func expandAll(g *gocui.Gui, v *gocui.View) error {
	tree.expandAll()
	return drawTree(g, tree)
}

func collapseAll(g *gocui.Gui, v *gocui.View) error {
	tree.collapseAll()
	return drawTree(g, tree)
}

func expand(g *gocui.Gui, v *gocui.View) error {
	p := findTreePosition(g)
	subTree := tree.find(p)
	subTree.expand()
	return drawTree(g, tree)
}

func collapse(g *gocui.Gui, v *gocui.View) error {
	p := findTreePosition(g)
	subTree := tree.find(p)
	subTree.collapse()
	return drawTree(g, tree)
}

func toggleExpand(g *gocui.Gui, v *gocui.View) error {
	p := findTreePosition(g)
	subTree := tree.find(p)
	subTree.toggleExpanded()
	return drawTree(g, tree)
}

func copyNode(g *gocui.Gui, v *gocui.View) error {
	node := tree.find(findTreePosition(g))
	if node == nil {
		return nil
	}
	status := " " + textView + " (copied) "
	if err := clipboard.WriteAll(node.String(2, 0)); err != nil {
		status = " " + textView + " (copy failed: " + err.Error() + ") "
	}
	if tv, err := g.View(textView); err == nil {
		tv.Title = status
	}
	return nil
}

func cursorMovement(d int) func(g *gocui.Gui, v *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		dir := 1
		if d < 0 {
			dir = -1
		}
		distance := int(math.Abs(float64(d)))
		for ; distance > 0; distance-- {
			if lineBelow(v, distance*dir) {
				v.MoveCursor(0, distance*dir)
				drawJSON(g)
				drawPath(g)
				return nil
			}
		}
		return nil
	}
}
func toggleHelp(g *gocui.Gui, v *gocui.View) error {
	helpWindowToggle = !helpWindowToggle
	return nil
}

func closeHelp(g *gocui.Gui, v *gocui.View) error {
	helpWindowToggle = false
	return nil
}

func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit
}
