---
name: license-header
description: Add the project's Apache 2.0 license header to source files that don't have one yet, such as Go files the user created by hand. Use when the user asks to add or check license headers on given files, a folder, or the whole project.
argument-hint: "[file or folder ...] (default: the whole project)"
allowed-tools: Bash(bash .claude/hooks/license-header.sh *)
---

Add the Apache 2.0 license header to the files in `$ARGUMENTS`. If no paths were given, use `.` (the whole project).

Run the shared script, which the Write hook in `.claude/settings.json` also uses, so the header text lives in one place. It's a bash script, so it runs the same on Linux, macOS and Windows (Git Bash):

```
bash .claude/hooks/license-header.sh <paths...>
```

- Paths can be files or folders; folders are searched recursively (skipping `.git` and `vendor`).
- Only `.go` files get a header. Files that already contain "Licensed under the Apache License" are left alone, so upstream-derived files keep their `Copyright 2018 Máté Gulyás` / `Modified 2026 by Farzan Hajian (jxon project).` header.
- New headers use the "written from scratch" form from CLAUDE.md: `// Copyright <current year> Farzan Hajian`, then the license lines and a blank line before `package`.

If the user says the file was derived from upstream jsonui code rather than written from scratch, don't use the script: add the upstream form by hand instead (the `Copyright 2018 Máté Gulyás` line plus the `Modified` line, see CLAUDE.md).

Afterwards, run `gofmt -l` on the changed files and report which files got a header and which were already fine. Don't commit.
