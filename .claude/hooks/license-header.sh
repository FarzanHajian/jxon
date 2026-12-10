#!/usr/bin/env bash
# Adds the project's Apache 2.0 license header to source files that lack one.
# Files that already have a header (including the upstream-derived ones with the
# "Copyright 2018 Máté Gulyás" line) are left alone.
#
# Runs with bash on Linux, macOS and Windows (Git Bash). It needs no jq, and
# avoids `sed -i`, which differs between GNU and BSD/macOS.
#
# Two ways to run it:
#   - As a PostToolUse hook for the Write tool (no arguments): reads the hook
#     payload from stdin and checks the file that was just written.
#   - By hand or from the license-header skill: pass file or directory paths.
#     Directories are searched recursively (skipping .git and vendor).
#       bash .claude/hooks/license-header.sh cmd/jxon/foo.go
#       bash .claude/hooks/license-header.sh .

set -euo pipefail

# add_header FILE: adds the header to a .go file without one. Succeeds (exit 0)
# only when it changed the file.
add_header() {
	local file=$1
	case "$file" in
	*.go | *.GO) ;;
	*) return 1 ;;
	esac
	if grep -q 'Licensed under the Apache License' "$file"; then
		return 1
	fi

	local year tmp bom
	year=$(date +%Y)
	tmp=$(mktemp)
	bom=$(printf '\357\273\277')
	{
		printf '// Copyright %s Farzan Hajian\n//\n// Licensed under the Apache License, Version 2.0.\n// See LICENSE.txt in the project root.\n\n' "$year"
		# LF line endings and no BOM, as gofmt expects.
		if [ "$(head -c 3 "$file")" = "$bom" ]; then
			tail -c +4 "$file" | tr -d '\r'
		else
			tr -d '\r' <"$file"
		fi
	} >"$tmp"
	# Copy rather than mv, so the file keeps its permissions.
	cat "$tmp" >"$file"
	rm -f "$tmp"
}

if [ $# -eq 0 ]; then
	# Hook mode: take tool_input.file_path from the JSON payload on stdin.
	path=$(grep -oE '"file_path"[[:space:]]*:[[:space:]]*"([^"\\]|\\.)*"' | head -n 1 |
		sed -E 's/^"file_path"[[:space:]]*:[[:space:]]*"(.*)"$/\1/' |
		sed 's#\\\\#/#g') || true
	if [ -z "$path" ] || [ ! -f "$path" ]; then
		exit 0
	fi
	if add_header "$path"; then
		printf '{"systemMessage":"Added the Apache 2.0 license header to %s"}\n' "$(basename "$path")"
	fi
	exit 0
fi

# Manual mode.
changed=0
for arg in "$@"; do
	if [ -d "$arg" ]; then
		while IFS= read -r file; do
			if add_header "$file"; then
				echo "Added header: $file"
				changed=1
			fi
		done < <(find "$arg" \( -name .git -o -name vendor \) -prune -o -type f -name '*.go' -print)
	elif [ -f "$arg" ]; then
		if add_header "$arg"; then
			echo "Added header: $arg"
			changed=1
		fi
	else
		echo "Not found: $arg" >&2
	fi
done
if [ "$changed" -eq 0 ]; then
	echo 'No files needed a header.'
fi
