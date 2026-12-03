package main

import (
	"bufio"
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
		day03a(f)
	} else {
		day03b(f)
	}
}

func day03a(r io.Reader) {
	m, _, _ := readMap(r)
	var squaresCount uint
	for y, line := range m {
		for i, topLeftX := range line.sorted {
			for _, topRightX := range line.sorted[i+1:] {
				bottomY := y + topRightX - topLeftX
				if bottomY >= len(m) {
					break // not enough lines
				}
				lineDx := m[bottomY]
				if _, bottomLeftFound := lineDx.set[topLeftX]; !bottomLeftFound {
					continue
				}
				if _, bottomRightFound := lineDx.set[topRightX]; bottomRightFound {
					squaresCount++
				}
			}
		}
	}

	fmt.Println(squaresCount)
}

func day03b(r io.Reader) {
	m, maxX, maxY := readMap(r)
	maxSquareLen := max(maxX, maxY)
	var squaresCount uint
	for topLeftY, line := range m {
		for _, topLeftX := range line.sorted {
			for squareLen := 1; squareLen <= maxSquareLen; squareLen++ {
				for offset := range squareLen {
					topRightX := topLeftX + squareLen - offset
					if topRightX > maxX {
						continue
					}
					topRightY := topLeftY + offset
					if topRightY > maxY {
						continue
					}
					if _, found := m[topRightY].set[topRightX]; !found {
						continue
					}

					bottomRightY := topRightY + squareLen - offset
					if bottomRightY > maxY {
						continue
					}
					bottomRightX := topRightX - offset
					if bottomRightX < 0 {
						continue
					}
					if _, found := m[bottomRightY].set[bottomRightX]; !found {
						continue
					}

					bottomLeftX := topLeftX - offset
					if bottomLeftX < 0 {
						continue
					}
					bottomLeftY := topLeftY + squareLen - offset
					if _, found := m[bottomLeftY].set[bottomLeftX]; !found {
						continue
					}

					squaresCount++
				}
			}
		}
	}

	fmt.Println(squaresCount)
}

func readMap(r io.Reader) (m []mapLine, maxX, maxY int) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		var line mapLine
		line.set = make(map[int]struct{})
		for i, c := range scanner.Text() {
			if c == '#' {
				line.sorted = append(line.sorted, i)
				line.set[i] = struct{}{}
			}
			maxX = max(maxX, i)
		}
		m = append(m, line)
	}

	maxY = len(m) - 1

	return m, maxX, maxY
}

type mapLine struct {
	sorted []int
	set    map[int]struct{}
}
