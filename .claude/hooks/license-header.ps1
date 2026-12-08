# Adds the project's Apache 2.0 license header to source files that lack one.
# Files that already have a header (including the upstream-derived ones with the
# "Copyright 2018 Máté Gulyás" line) are left alone.
#
# Two ways to run it:
#   - As a PostToolUse hook for the Write tool (no arguments): reads the hook
#     payload from stdin and checks the file that was just written.
#   - By hand or from the license-header skill: pass file or directory paths.
#     Directories are searched recursively.
#       pwsh -NoProfile -File .claude/hooks/license-header.ps1 cmd/jxon/foo.go
#       pwsh -NoProfile -File .claude/hooks/license-header.ps1 .

$ErrorActionPreference = 'Stop'

# File types that need the header.
$extensions = @('.go')

function Add-Header([string]$path) {
    if ($extensions -notcontains [IO.Path]::GetExtension($path).ToLowerInvariant()) { return $null }
    $content = [IO.File]::ReadAllText($path)
    if ($content -match 'Licensed under the Apache License') { return $null }

    $year = (Get-Date).Year
    $header = "// Copyright $year Farzan Hajian`n//`n// Licensed under the Apache License, Version 2.0.`n// See LICENSE.txt in the project root.`n`n"

    # LF line endings and UTF-8 without BOM, as gofmt expects.
    $content = $content -replace "`r`n", "`n"
    [IO.File]::WriteAllText($path, $header + $content, [Text.UTF8Encoding]::new($false))
    return $path
}

if ($args.Count -eq 0) {
    # Hook mode.
    $payload = [Console]::In.ReadToEnd() | ConvertFrom-Json
    $path = $payload.tool_input.file_path
    if (-not $path -or -not (Test-Path -LiteralPath $path -PathType Leaf)) { exit 0 }
    if (Add-Header $path) {
        @{ systemMessage = "Added the Apache 2.0 license header to $([IO.Path]::GetFileName($path))" } | ConvertTo-Json -Compress
    }
    exit 0
}

# Manual mode.
$files = foreach ($arg in $args) {
    if (Test-Path -LiteralPath $arg -PathType Container) {
        Get-ChildItem -LiteralPath $arg -Recurse -File |
            Where-Object { $_.FullName -notmatch '[\\/](\.git|vendor)[\\/]' } |
            ForEach-Object FullName
    } elseif (Test-Path -LiteralPath $arg -PathType Leaf) {
        (Resolve-Path -LiteralPath $arg).Path
    } else {
        Write-Error "Not found: $arg" -ErrorAction Continue
    }
}
$changed = @($files | ForEach-Object { Add-Header $_ } | Where-Object { $_ })
if ($changed.Count -eq 0) {
    'No files needed a header.'
} else {
    $changed | ForEach-Object { "Added header: $_" }
}
