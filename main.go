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
