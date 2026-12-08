package main

import (
	"fmt"
	"io"
	"os"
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
		day08a(f)
	} else {
		day08b(f)
	}
}

func day08a(r io.Reader) {
	seed, start, length := parseTask(r)
	start-- // 0 based
	buf := []byte(seed)
	n := 0
	for len(buf) < (start + length) {
		chunk := buf[n : 2*n+1]
		for i := len(chunk) - 1; i >= 0; i-- {
			buf = append(buf, chunk[i])
		}
		n++
	}
	password := string(buf[start : start+length])
	fmt.Println(password)
}

func day08b(r io.Reader) {
	seed, start, length := parseTask(r)
	start-- // 0 based
	start += 100000000000000
	bufLen := len(seed)
	n := 0
	for (start + length) > bufLen {
		bufLen += n + 1
		n++
	}

	var password []byte
	for i := start; i < (start + length); i++ {
		password = append(password, lookup(n, i, seed))
	}
	fmt.Println(string(password))
}

func lookup(n, i int, seed string) byte {
	for ; n > 0; n-- { // Go has no tail recursion, so a for loop is needed here
		nStart := (n*(n-1))/2 + len(seed)
		if i < nStart {
			continue
		}
		i -= nStart
		i = 2*n - i - 2
	}
	return seed[i]
}

func parseTask(r io.Reader) (seed string, start, length int) {
	_, err := fmt.Fscanf(r, "Seed: %s\nPassword start: %d\nPassword length: %d", &seed, &start, &length)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid input: ", err)
		os.Exit(1)
	}
	return
}
