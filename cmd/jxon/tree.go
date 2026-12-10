// Copyright 2018 Máté Gulyás
// Modified 2026 by Farzan Hajian (jxon project).
//
// Licensed under the Apache License, Version 2.0.
// See LICENSE.txt in the project root.

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

const (
	treeSignDash     = "─"
	treeSignVertical = "│"
	treeSignUpMiddle = "├"
	treeSignUpEnding = "└"
)

type treePosition []string

func (t treePosition) empty() bool {
	return len(t) == 0
}
func (t treePosition) shift() treePosition {
	newLength := len(t) - 1
	newPosition := make([]string, newLength)
	for i := range newLength {
		newPosition[i] = t[i+1]
	}
	return newPosition
}

type treeNode interface {
	String(int, int) string
	draw(io.Writer, int, int) error
	// filter returns a pruned copy of the node that keeps only the matches and
	// the ancestors leading to them, and false when nothing under it matches.
	// A key match keeps the key's whole value. term must be lowercase.
	filter(term string, keys, values bool) (treeNode, bool)
	// clone returns a deep copy, so changing the expanded state of a filtered
	// tree never touches the tree it was filtered from.
	clone() treeNode
	find(treePosition) treeNode
	isCollapsable() bool
	toggleExpanded()
	collapseAll()
	expandAll()
	isExpanded() bool
	expand()
	collapse()
}

// filterTree filters root by term, ignoring case. See treeNode.filter.
func filterTree(root treeNode, term string, keys, values bool) (treeNode, bool) {
	return root.filter(strings.ToLower(term), keys, values)
}

// matchesValue reports whether a leaf's displayed text contains term.
func matchesValue(text, term string, values bool) bool {
	return values && strings.Contains(strings.ToLower(text), term)
}

type baseTreeNode struct {
	expanded bool
}

func (n *baseTreeNode) isExpanded() bool {
	return n.expanded
}

func (n *baseTreeNode) toggleExpanded() {
	n.expanded = !n.expanded
}

func (n *baseTreeNode) expand() {
	n.expanded = true
}

func (n *baseTreeNode) collapse() {
	n.expanded = false
}

type complexNode struct {
	baseTreeNode
	data map[string]treeNode
}

func (n *complexNode) collapseAll() {
	n.expanded = false
	for _, v := range n.data {
		v.collapseAll()
	}
}
func (n *complexNode) expandAll() {
	n.expanded = true
	for _, v := range n.data {
		v.expandAll()
	}
}
func (n complexNode) isCollapsable() bool {
	return true
}
func (n complexNode) filter(term string, keys, values bool) (treeNode, bool) {
	kept := map[string]treeNode{}
	for key, value := range n.data {
		if keys && strings.Contains(strings.ToLower(key), term) {
			kept[key] = value.clone()
			continue
		}
		if filtered, ok := value.filter(term, keys, values); ok {
			kept[key] = filtered
		}
	}
	return &complexNode{baseTreeNode{true}, kept}, len(kept) > 0
}
func (n complexNode) clone() treeNode {
	data := make(map[string]treeNode, len(n.data))
	for key, value := range n.data {
		data[key] = value.clone()
	}
	return &complexNode{n.baseTreeNode, data}
}
func (n complexNode) find(tp treePosition) treeNode {
	if tp.empty() {
		return &n
	}
	e, ok := n.data[tp[0]]
	newTp := tp.shift()
	if !ok {
		// This can't happen in theory
		return nil
	}
	if newTp.empty() {
		return e
	}
	return e.find(newTp)
}

func (n complexNode) stringChildren(padding, lvl int) string {
	s := []string{}
	keys := []string{}
	for key := range n.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value, _ := n.data[key]
		s = append(s, fmt.Sprintf("%s\"%s\": %s", strings.Repeat(" ", padding+lvl*padding), key, value.String(padding, lvl+1)))
	}
	result := strings.Join(s, ",\n")
	return result
}

func (n complexNode) String(padding, lvl int) string {
	return fmt.Sprintf("{\n%s\n%s}", n.stringChildren(padding, lvl), strings.Repeat(" ", lvl*padding))
}

func (n complexNode) draw(writer io.Writer, padding, lvl int) error {
	if lvl == 0 {
		fmt.Fprintf(writer, "%s\n", "root")
	}
	keys := []string{}
	for key := range n.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	length := len(keys)
	for i, key := range keys {
		value, _ := n.data[key]
		var char string
		if i < length-1 {
			char = treeSignUpMiddle
		} else {
			char = treeSignUpEnding
		}
		char += treeSignDash
		expendedCharacter := ""
		if value.isCollapsable() && !value.isExpanded() {
			expendedCharacter += " (+)"
		}
		fmt.Fprintf(writer,
			"%s%s %s%s\n",
			strings.Repeat("│  ", lvl),
			char,
			key,
			expendedCharacter,
		)
		if value.isExpanded() {
			value.draw(writer, padding, lvl+1)
		}
	}
	return nil

}

type listNode struct {
	baseTreeNode
	data []treeNode
	// indices holds each element's index in the unfiltered array, so a
	// filtered array is still drawn and found by its original indices.
	// nil means the elements are at indices 0..len(data)-1.
	indices []int
}

func (n *listNode) collapseAll() {
	n.expanded = false
	for _, v := range n.data {
		v.collapseAll()
	}
}
func (n *listNode) expandAll() {
	n.expanded = true
	for _, v := range n.data {
		v.expandAll()
	}
}
func (n listNode) isCollapsable() bool {
	return true
}

// index returns the original array index of the element at position i.
func (n listNode) index(i int) int {
	if n.indices == nil {
		return i
	}
	return n.indices[i]
}

func (n listNode) filter(term string, keys, values bool) (treeNode, bool) {
	result := &listNode{baseTreeNode: baseTreeNode{true}}
	for i, value := range n.data {
		if filtered, ok := value.filter(term, keys, values); ok {
			result.data = append(result.data, filtered)
			result.indices = append(result.indices, n.index(i))
		}
	}
	return result, len(result.data) > 0
}
func (n listNode) clone() treeNode {
	data := make([]treeNode, len(n.data))
	for i, value := range n.data {
		data[i] = value.clone()
	}
	var indices []int
	if n.indices != nil {
		indices = append([]int(nil), n.indices...)
	}
	return &listNode{n.baseTreeNode, data, indices}
}
func (n listNode) find(tp treePosition) treeNode {
	if tp.empty() {
		return &n
	}
	idx, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(tp[0], "["), "]"))
	if err != nil {
		return nil
	}
	pos := -1
	for i := range n.data {
		if n.index(i) == idx {
			pos = i
			break
		}
	}
	if pos < 0 {
		return nil
	}
	newTp := tp.shift()
	if newTp.empty() {
		return n.data[pos]
	}
	return n.data[pos].find(newTp)
}

func (n listNode) stringChildren(padding, lvl int) string {
	s := []string{}
	for _, value := range n.data {
		s = append(s, strings.Repeat(" ", lvl*padding)+value.String(padding, lvl+1))
	}
	result := strings.Join(s, ",\n")
	return result
}

func (n listNode) String(padding, lvl int) string {
	return fmt.Sprintf("[\n%s\n%s]", n.stringChildren(padding, lvl+1), strings.Repeat(" ", lvl*padding))
}

func (n listNode) draw(writer io.Writer, padding, lvl int) error {
	if lvl == 0 {
		fmt.Fprintf(writer, "%s\n", "root")
	}
	length := len(n.data)
	for i, value := range n.data {
		var char string
		if i < length-1 {
			char = treeSignUpMiddle
		} else {
			char = treeSignUpEnding
		}
		char += treeSignDash
		expendedCharacter := ""

		if value.isCollapsable() && !value.isExpanded() {
			expendedCharacter += " (+)"
		}

		fmt.Fprintf(writer,
			"%s%s [%d]%s\n",
			strings.Repeat("│  ", lvl),
			char,
			n.index(i),
			expendedCharacter,
		)
		if value.isExpanded() {
			value.draw(writer, padding, lvl+1)
		}
	}
	return nil

}

type floatNode struct {
	baseTreeNode
	data float64
}

func (n *floatNode) collapseAll() {
}
func (n *floatNode) expandAll() {
}
func (n floatNode) isCollapsable() bool {
	return false
}
func (n floatNode) find(tp treePosition) treeNode {
	return nil

}

func (n floatNode) String(int, int) string {
	return fmt.Sprintf("%g", n.data)
}

func (n floatNode) draw(writer io.Writer, padding, lvl int) error {
	return nil

}
func (n floatNode) filter(term string, keys, values bool) (treeNode, bool) {
	return n.clone(), matchesValue(n.String(0, 0), term, values)
}
func (n floatNode) clone() treeNode {
	return &n
}

type stringNode struct {
	baseTreeNode
	data string
}

func (n *stringNode) collapseAll() {
}
func (n *stringNode) expandAll() {
}

func (n stringNode) isCollapsable() bool {
	return false
}

func (n stringNode) find(tp treePosition) treeNode {
	return nil
}

func (n stringNode) String(_, _ int) string {
	return fmt.Sprintf("%q", n.data)
}

func (n stringNode) draw(writer io.Writer, padding, lvl int) error {
	return nil
}
func (n stringNode) filter(term string, keys, values bool) (treeNode, bool) {
	return n.clone(), matchesValue(n.data, term, values)
}
func (n stringNode) clone() treeNode {
	return &n
}

type boolNode struct {
	baseTreeNode
	data bool
}

func (n *boolNode) collapseAll() {
}
func (n *boolNode) expandAll() {
}

func (n boolNode) isCollapsable() bool {
	return false
}

func (n boolNode) find(tp treePosition) treeNode {
	return nil
}

func (n boolNode) String(_, _ int) string {
	return fmt.Sprintf("%t", n.data)
}

func (n boolNode) draw(writer io.Writer, padding, lvl int) error {
	return nil
}
func (n boolNode) filter(term string, keys, values bool) (treeNode, bool) {
	return n.clone(), matchesValue(n.String(0, 0), term, values)
}
func (n boolNode) clone() treeNode {
	return &n
}

type nilNode struct {
	baseTreeNode
}

func (n *nilNode) collapseAll() {
}
func (n *nilNode) expandAll() {
}

func (n nilNode) isCollapsable() bool {
	return false
}

func (n nilNode) find(tp treePosition) treeNode {
	return nil
}

func (n nilNode) String(_, _ int) string {
	return "null"
}

func (n nilNode) draw(writer io.Writer, padding, lvl int) error {
	return nil

}
func (n nilNode) filter(term string, keys, values bool) (treeNode, bool) {
	return n.clone(), matchesValue(n.String(0, 0), term, values)
}
func (n nilNode) clone() treeNode {
	return &n
}
func newTree(y interface{}) (treeNode, error) {
	var tree treeNode
	switch v := y.(type) {
	case bool:
		tree = &boolNode{
			baseTreeNode{true},
			v,
		}
	case string:
		tree = &stringNode{
			baseTreeNode{true},
			v,
		}

	case nil:
		tree = &nilNode{baseTreeNode{true}}

	case float64:
		tree = &floatNode{
			baseTreeNode{true},
			v,
		}
	case map[string]interface{}:
		data := map[string]treeNode{}
		for key, childInterface := range v {
			childNode, err := newTree(childInterface)
			if err != nil {
				return nil, err
			}
			data[key] = childNode
		}
		tree = &complexNode{
			baseTreeNode{true},
			data,
		}
	case []interface{}:
		data := []treeNode{}
		for _, listItemInterface := range v {
			listItem, err := newTree(listItemInterface)
			if err != nil {
				return nil, err
			}
			data = append(data, listItem)
		}
		tree = &listNode{
			baseTreeNode: baseTreeNode{true},
			data:         data,
		}
	default:
		tree = &stringNode{baseTreeNode{true}, "TODO"}

	}
	return tree, nil

}

func fromBytes(b []byte) (treeNode, error) {
	var y interface{}
	if err := json.Unmarshal(b, &y); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return newTree(y)
}

func fromReader(r io.Reader) (treeNode, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return fromBytes(b)
}
