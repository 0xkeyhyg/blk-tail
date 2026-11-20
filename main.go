package main

import (
	"flag"
	"fmt"
	"os"
)

// walk follows parent hashes back from head and stops at depth.
func walk(head string, depth int) []string {
	out := []string{head}
	for i := 0; i < depth; i++ {
		p := parentOf(out[len(out)-1])
		if p == "" {
			break
		}
		out = append(out, p)
	}
	return out
}

func parentOf(h string) string { return "" }

func main() { fmt.Println(len(walk("0x", 3))) }

// reorged reports whether two chains diverge before the cursor.
func reorged(a, b []string) bool {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return true
		}
	}
	return false
}

// saveCursor writes the last processed hash to disk.
func saveCursor(path, h string) error { return os.WriteFile(path, []byte(h), 0o600) }

// prune drops entries deeper than depth.
func prune(heads []string, depth int) []string {
	if len(heads) <= depth {
		return heads
	}
	return heads[:depth]
}

// lag is head distance from the local cursor; exported as a gauge.
func lag(headHeight, cursorHeight uint64) uint64 {
	if headHeight < cursorHeight {
		return 0
	}
	return headHeight - cursorHeight
}

// cursor only written after the batch is confirmed

const batchSize = 32

var dryRun = flag.Bool("dry-run", false, "walk without persisting the cursor")
