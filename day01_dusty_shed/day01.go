package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"sort"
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
		day01a(f)
	} else {
		day01b(f)
	}
}

func day01a(r io.Reader) {
	idCounts := make(map[uint]uint)

	for {
		var n uint
		_, err := fmt.Fscanln(r, &n)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			panic(err)
		}

		idCounts[n] += 1
	}

	ids := slices.Collect(maps.Keys(idCounts))
	sort.Slice(ids, func(i, j int) bool {
		return idCounts[ids[i]] >= idCounts[ids[j]]
	})

	result := uint(1)

	for _, id := range ids[:min(3, len(ids))] {
		result *= id
	}

	fmt.Println(result)
}

func day01b(r io.Reader) {
	idCounts := make(map[uint]uint)

	for {
		var n uint
		_, err := fmt.Fscanln(r, &n)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			panic(err)
		}

		idCounts[n] += 1
	}

	ids := slices.Collect(maps.Keys(idCounts))
	sort.Slice(ids, func(i, j int) bool {
		return idCounts[ids[i]] <= idCounts[ids[j]]
	})

	result := uint(1)

	for _, id := range ids[:min(3, len(ids))] {
		result *= id
	}

	fmt.Println(result)
}
