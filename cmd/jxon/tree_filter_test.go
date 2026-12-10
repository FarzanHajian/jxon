// Copyright 2026 Farzan Hajian
//
// Licensed under the Apache License, Version 2.0.
// See LICENSE.txt in the project root.

package main

import (
	"bytes"
	"strings"
	"testing"
)

const filterSample = `{
	"name": "Barack",
	"age": 12,
	"active": true,
	"spouse": null,
	"address": {"city": "Honolulu", "zip": "96813"},
	"tags": ["good", "excellent", "ceu"]
}`

func mustTree(t *testing.T, raw string) treeNode {
	t.Helper()
	tree, err := fromBytes([]byte(raw))
	if err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	return tree
}

func mustFilter(t *testing.T, raw, term string, keys, values bool) treeNode {
	t.Helper()
	result, ok := filterTree(mustTree(t, raw), term, keys, values)
	if !ok {
		t.Fatalf("filter %q found no match", term)
	}
	return result
}

func keysOf(t *testing.T, n treeNode) []string {
	t.Helper()
	c, ok := n.(*complexNode)
	if !ok {
		t.Fatalf("expected an object, got %T", n)
	}
	var keys []string
	for k := range c.data {
		keys = append(keys, k)
	}
	return keys
}

func TestFilterKeyMatchKeepsWholeSubtree(t *testing.T) {
	result := mustFilter(t, filterSample, "address", true, true)
	if keys := keysOf(t, result); len(keys) != 1 || keys[0] != "address" {
		t.Fatalf("expected only address, got %v", keys)
	}
	if got := keysOf(t, result.find(treePosition{"address"})); len(got) != 2 {
		t.Fatalf("address should keep both its keys, got %v", got)
	}
}

func TestFilterValueMatchKeepsOnlyThePath(t *testing.T) {
	result := mustFilter(t, filterSample, "honolulu", true, true)
	if keys := keysOf(t, result); len(keys) != 1 || keys[0] != "address" {
		t.Fatalf("expected only address, got %v", keys)
	}
	if got := keysOf(t, result.find(treePosition{"address"})); len(got) != 1 || got[0] != "city" {
		t.Fatalf("address should keep only city, got %v", got)
	}
}

func TestFilterKeysOnlyAndValuesOnly(t *testing.T) {
	// "name" is a key; "Barack" is the value under it.
	if _, ok := filterTree(mustTree(t, filterSample), "barack", true, false); ok {
		t.Fatalf("keys-only search matched a value")
	}
	if _, ok := filterTree(mustTree(t, filterSample), "name", false, true); ok {
		t.Fatalf("values-only search matched a key")
	}
	mustFilter(t, filterSample, "barack", false, true)
	mustFilter(t, filterSample, "name", true, false)
}

func TestFilterScalarValues(t *testing.T) {
	for term, key := range map[string]string{"12": "age", "true": "active", "null": "spouse"} {
		result := mustFilter(t, filterSample, term, false, true)
		if keys := keysOf(t, result); len(keys) != 1 || keys[0] != key {
			t.Errorf("filter %q: expected only %s, got %v", term, key, keys)
		}
	}
}

func TestFilterIgnoresCase(t *testing.T) {
	mustFilter(t, filterSample, "HONO", true, true)
	mustFilter(t, filterSample, "ADDRESS", true, true)
}

func TestFilterNoMatch(t *testing.T) {
	if _, ok := filterTree(mustTree(t, filterSample), "nothing-like-this", true, true); ok {
		t.Fatalf("expected no match")
	}
}

func TestFilterKeepsOriginalArrayIndices(t *testing.T) {
	result := mustFilter(t, `[{"a": 1}, {"b": 2}, {"a": 3}]`, "a", true, false)

	var out bytes.Buffer
	result.draw(&out, 2, 0)
	drawn := out.String()
	if !strings.Contains(drawn, "[0]") || !strings.Contains(drawn, "[2]") || strings.Contains(drawn, "[1]") {
		t.Fatalf("expected labels [0] and [2] only, got:\n%s", drawn)
	}

	node := result.find(treePosition{"[2]", "a"})
	if node == nil || node.String(0, 0) != "3" {
		t.Fatalf("[2].a should be 3, got %v", node)
	}
	if result.find(treePosition{"[1]"}) != nil {
		t.Fatalf("[1] was filtered out and should not be found")
	}
}

func TestFilterNestedArrayIndices(t *testing.T) {
	result := mustFilter(t, `{"x": [[0, 1], [2, 3]]}`, "3", false, true)
	node := result.find(treePosition{"x", "[1]", "[1]"})
	if node == nil || node.String(0, 0) != "3" {
		t.Fatalf("x[1][1] should be 3, got %v", node)
	}
}

func TestFilterDoesNotChangeOriginal(t *testing.T) {
	original := mustTree(t, filterSample)
	original.collapseAll()

	result, ok := filterTree(original, "address", true, false)
	if !ok {
		t.Fatalf("expected a match")
	}
	result.expandAll()

	if original.find(treePosition{"address"}).isExpanded() {
		t.Fatalf("expanding the filtered tree expanded the original")
	}
}
