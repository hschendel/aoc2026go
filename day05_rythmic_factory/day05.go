package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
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
		day05a(f)
	} else {
		day05b(f)
	}
}

func day05a(r io.Reader) {
	buttons := parseButtons(r)
	reachedNumbers := make(map[uint64]struct{})

	tryMaxButtonPresses(0, 3, &reachedNumbers, buttons)

	var sum uint64
	for n := range reachedNumbers {
		sum += n
	}

	fmt.Println(sum)
}

func day05b(r io.Reader) {
	buttons := parseButtons(r)
	reachedNumbers := make(map[uint64]struct{})

	tryButtonPresses(0, &reachedNumbers, buttons)

	var sum uint64
	for n := range reachedNumbers {
		sum += n
	}

	fmt.Println(sum)
}

func tryMaxButtonPresses(startNumber uint64, maxPresses int, reachedNumbers *map[uint64]struct{}, buttons []button) {
	if maxPresses <= 0 {
		return
	}

	for _, btn := range buttons {
		result := btn(startNumber)
		if result == startNumber {
			continue
		}

		(*reachedNumbers)[result] = struct{}{}

		tryMaxButtonPresses(result, maxPresses-1, reachedNumbers, buttons)
	}
}

func tryButtonPresses(startNumber uint64, reachedNumbers *map[uint64]struct{}, buttons []button) {
	for _, btn := range buttons {
		result := btn(startNumber)
		if result == startNumber || result > 9999 {
			continue
		}

		if _, alreadyReached := (*reachedNumbers)[result]; alreadyReached {
			continue
		}

		(*reachedNumbers)[result] = struct{}{}

		tryButtonPresses(result, reachedNumbers, buttons)
	}
}

func parseButtons(r io.Reader) []button {
	var buttons []button
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		label := strings.TrimSuffix(strings.TrimPrefix(scanner.Text(), "["), "]")
		btn := parseButton(label)
		buttons = append(buttons, btn)
	}

	return buttons
}

func parseButton(label string) button {
	switch {
	case label == "oct":
		return oct
	case label == "bksp":
		return bksp
	case strings.HasPrefix(label, "*"):
		return multiply(strings.TrimPrefix(label, "*"))
	case strings.HasPrefix(label, "/"):
		return divide(strings.TrimPrefix(label, "/"))
	case strings.Contains(label, "->"):
		var searchDigit, replaceDigit uint64
		_, err := fmt.Sscanf(label, "%d->%d", &searchDigit, &replaceDigit)
		if err != nil {
			panic(err)
		}
		return replace(searchDigit, replaceDigit)
	default:
		return appendDigit(label)
	}
}

type button func(n uint64) uint64

func oct(n uint64) uint64 {
	s := strconv.FormatUint(n, 8)
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		panic(err)
	}
	return v
}

func bksp(n uint64) uint64 {
	return n / 10
}

func replace(search, replace uint64) button {
	searchS := strconv.FormatUint(search, 10)
	replaceS := strconv.FormatUint(replace, 10)
	return func(n uint64) uint64 {
		s := strconv.FormatUint(n, 10)
		s = strings.ReplaceAll(s, searchS, replaceS)
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			panic(err)
		}
		return v
	}
}

func appendDigit(digit string) button {
	digitNum, err := strconv.ParseUint(digit, 10, 64)
	if err != nil {
		panic(err)
	}

	return func(n uint64) uint64 {
		return n*10 + digitNum
	}
}

func multiply(factor string) button {
	factorNum, err := strconv.ParseUint(factor, 10, 64)
	if err != nil {
		panic(err)
	}

	return func(n uint64) uint64 {
		return n * factorNum
	}
}

func divide(divisor string) button {
	divisorNum, err := strconv.ParseUint(divisor, 10, 64)
	if err != nil {
		panic(err)
	}
	if divisorNum == 0 {
		panic("division by zero")
	}

	return func(n uint64) uint64 {
		return n / divisorNum
	}
}
