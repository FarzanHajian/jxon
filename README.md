<p align="center"><img src="https://raw.githubusercontent.com/FarzanHajian/jxon/master/assets/logo-256.png" alt="jxon logo" width="160"></p>

# jxon
[![CI](https://github.com/FarzanHajian/jxon/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/FarzanHajian/jxon/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/FarzanHajian/jxon)](https://github.com/FarzanHajian/jxon/releases/latest)

`jxon` is an interactive JSON explorer in your command line. Open a JSON file with `jxon`, or pipe any JSON into it, to explore it as a collapsible tree, and see the JSON and the access path of each element.

![](https://raw.githubusercontent.com/FarzanHajian/jxon/master/assets/jxon.gif)

## Install
Requires Go 1.26 or newer:
```
go install github.com/FarzanHajian/jxon/cmd/jxon@latest
```
This installs the `jxon` binary into `$(go env GOPATH)/bin`. Make sure that directory is on your `PATH`.

## Binary Releases
[Binary releases are available](https://github.com/FarzanHajian/jxon/releases) for Linux, macOS and Windows.

## Usage
Open a JSON file by passing its path:
```
jxon big.json
```

Or, with no file argument, pipe JSON into `jxon` through standard input:
```
cat big.json | jxon
jxon < big.json
curl -s https://api.example.com/items | jxon
```
If you run `jxon` with no file and nothing piped in, it reads JSON typed on the keyboard until you end the input (`Ctrl+D`, or `F6` then `Enter` on Windows).

Or read the JSON from the clipboard:
```
jxon -c
jxon --clipboard
```
`-c` can't be combined with a file argument or piped input. On Linux, reading the clipboard needs `xclip`, `xsel` or `wl-clipboard` (install it with your package manager), and it doesn't work over SSH. Inside jxon, `p` loads the clipboard too (see [Keys](#keys)).

Print the version:
```
jxon --version
```

### Keys

#### `j` / `ArrowDown`
Move down a line

#### `k` / `ArrowUp`
Move up a line

#### `J` / `PageDown`
Move down 15 lines

#### `K` / `PageUp`
Move up 15 lines

#### `h` / `?`
Toggle help view

#### `Esc`
Close the error popup or the help view, or clear the filter

#### `e` / `Enter`
Toggle node (expand or collapse)

#### `ArrowRight`
Expand node

#### `ArrowLeft`
Collapse node

#### `Space`
Copy the selected node's JSON to the clipboard (on Linux this needs `xclip`, `xsel` or `wl-clipboard`)

#### `p`
Replace the document with the JSON on the clipboard (on Linux this needs `xclip`, `xsel` or `wl-clipboard`). It clears any filter. If the clipboard is empty or doesn't hold valid JSON, an error popup appears (close it with `Esc`) and the current document stays. With `Space`, this opens the selected node as a document of its own, with paths relative to that node.

#### `E`
Expand all nodes

#### `C`
Collapse all nodes

#### `/`
Filter the document by a search term. Only the matches and the path to them stay, as if that sub-document had been loaded; array items keep their original indices. Matching ignores case, and a matching key keeps its whole value. In the search prompt:
- `Tab` switches between matching keys and values, keys only, and values only
- `Enter` applies the filter (an empty term clears it)
- `Esc` cancels

#### `q` / `Ctrl+C`
Quit jxon


## Acknowledgments
jxon is a fork of [jsonui](https://github.com/gulyasm/jsonui) by [Máté Gulyás](https://github.com/gulyasm). The original author thanked [asciimoo](https://github.com/asciimoo) and the [wuzz](https://github.com/asciimoo/wuzz) project for their help and suggestions.
