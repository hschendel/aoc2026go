package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Printf("usage: %s (a|b) <input file name>\n", os.Args[0])
		os.Exit(2)
	}

	runA := os.Args[1] == "a"
	f, err := os.Open(os.Args[2])
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if runA {
		day02a(f)
	} else {
		day02b(f)
	}
}

func day02a(r io.Reader) {
	waypointOrder := "roygbv"
	data, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	program := strings.TrimSpace(string(data))
	dist := totalDist(waypointOrder, program)
	fmt.Println(dist)
}

func day02b(r io.Reader) {
	waypointOrder := "roygbv"
	first := rune(waypointOrder[0])
	data, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	program := strings.TrimSpace(string(data))

	runes := []rune(program)
	f := makeDistFunc(waypointOrder)
	sort.Slice(runes, func(i, j int) bool {
		return f(first, runes[i]) >= f(first, runes[j])
	})

	rearrangedProgram := string(runes)
	dist := totalDist(waypointOrder, rearrangedProgram)
	fmt.Println(dist)
}

func totalDist(waypointOrder, program string) uint {
	f := makeDistFunc(waypointOrder)
	var dist uint
	lastWaypoint := rune(waypointOrder[0])

	for _, c := range program {
		if !strings.Contains(waypointOrder, string(c)) {
			continue
		}

		dist += f(lastWaypoint, c)
		lastWaypoint = c
	}

	return dist
}

func makeDistFunc(waypointOrder string) func(a, b rune) uint {
	m := make(map[rune]uint, len(waypointOrder))
	for i, c := range waypointOrder {
		m[c] = uint(i)
	}
	l := uint(len(waypointOrder))

	return func(a, b rune) uint {
		if a == b {
			return l
		}
		ma := m[a]
		mb := m[b]
		if ma < mb {
			return mb - ma
		}
		return l - ma + mb
	}
}
