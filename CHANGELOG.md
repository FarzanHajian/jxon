## 0.2.1 - 2026-12-24
 - read JSON from the clipboard: `jxon -c` / `jxon --clipboard` at startup, or `p` inside jxon to replace the document (errors show in a popup that `Esc` closes)
 - the help view shows jxon's version and a link to the project's GitHub page
 - CI re-runs the tests only on Linux after merging to master, so releases don't wait for macOS runners

## 0.2.0 - 2026-12-10
 - open a JSON file given as an argument (`jxon data.json`); with no argument, JSON is still read from standard input
 - search and filter: show only the nodes whose keys and/or values match a search term
 - new key bindings:
    - `Enter` toggles a node (expand or collapse), like `e`
    - `ArrowRight` expands a node and `ArrowLeft` collapses it
    - `Space` copies the selected node's JSON to the clipboard
    - `Esc` closes the help view, or clears the filter
    - `/` filters the document by a search term on keys and/or values
 - softer green for the selected line, and padding inside the help view
 - add the linux/arm64 and darwin/arm64 builds to the release
 - fix the logo and the demo GIF not showing in the README packed in the release archives
 - add Claude Code settings for working on the project: a hook and a skill that add the license header to new Go files, and rules that stop Claude Code from creating branches, committing and merging

## 0.1.0 - 2026-12-04
 - forked from [gulyasm/jsonui](https://github.com/gulyasm/jsonui)
 - rename the project to jxon
 - update Go version and dependencies
 - switch from [jroimartin/gocui](https://github.com/jroimartin/gocui) to the maintained fork [awesome-gocui/gocui](https://github.com/awesome-gocui/gocui) (tcell backend)
 - change the project type to a Go module
 - move the GitHub actions instead of Travis-CI
 - fix JSON values and paths containing `%` being displayed incorrectly
 - fix a possible crash when the terminal window is very small
