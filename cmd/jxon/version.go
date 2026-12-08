// Copyright 2026 Farzan Hajian
//
// Licensed under the Apache License, Version 2.0.
// See LICENSE.txt in the project root.

package main

// version is the single source of truth for the jxon release version.
// The release workflow (.github/workflows/ci.yml) reads it and, when no tag
// v<version> exists yet, tags the commit and publishes a GitHub Release.
// Bump it to cut a new release.
const version = "0.1.1"
