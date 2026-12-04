package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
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
		day04a(f)
	} else {
		day04b(f)
	}
}

func day04a(r io.Reader) {
	var instructionCount int
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		shortestPattern := shortestPatternFor(scanner.Text())
		instructionCount += len(shortestPattern)
	}
	fmt.Println(instructionCount)
}

func day04b(r io.Reader) {
	var sb strings.Builder
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if _, err := sb.WriteString(scanner.Text()); err != nil {
			panic(err)
		}
	}
	barcode := sb.String()

	shortestPattern := shortestPatternFor(barcode)
	fmt.Println(len(shortestPattern))
}

func shortestPatternFor(s string) string {
	buf := make([]byte, len(s))

	for n := 1; n <= len(s); n++ {
		for i := range n {
			v := byte('?')
			for offset := 0; (offset+i) < len(s) && v == '?'; offset += n {
				v = s[offset+i]
			}
			if v == '?' {
				v = 'r'
			}
			buf[i] = v
		}

		match := true
		for i := range s {
			if s[i] != '?' && s[i] != buf[i%n] {
				match = false
				break
			}
		}

		if match {
			return string(buf[:n])
		}
	}

	panic("error")
}
