package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"slices"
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
		day06a(f)
	} else {
		day06b(f)
	}
}

func day06a(r io.Reader) {
	g := parseGraph(r)
	centerID := g.walkToCenter()
	fmt.Println(centerID)
}

func day06b(r io.Reader) {
	g := parseGraph(r)
	m := g.toGrid()

	expectedPos := [3][2]int{{47, 30}, {29, 59}, {56, 35}}
	maxShift := 55
	origPos := [3][2]int{m.mustFindID(1), m.mustFindID(2), m.mustFindID(3)}
	searchPos := m.mustFindID(2026)

	var t trafo

	currentPos := origPos
	for currentPos != expectedPos {
		t.inc(maxShift)
		expect(!t.isIdentity())
		currentPos = t.apply(origPos, len(m))
	}

	searchPos = t.applyToCoord(searchPos, len(m))
	fmt.Printf("%d,%d\n", searchPos[0], searchPos[1])
}

func parseGraph(r io.Reader) graph {
	scanner := bufio.NewScanner(r)
	var g graph
	for scanner.Scan() {
		var id uint
		var connectsStr string
		_, err := fmt.Sscanf(scanner.Text(), "%d-%s", &id, &connectsStr)
		if err != nil {
			panic(err)
		}
		neighborIDStrs := strings.Split(connectsStr, ",")
		connects := make([]uint, 0, len(neighborIDStrs))
		for _, neighborIDStr := range neighborIDStrs {
			v, parseErr := strconv.ParseUint(neighborIDStr, 10, 64)
			if parseErr != nil {
				panic(parseErr)
			}
			connects = append(connects, uint(v))
		}
		g.add(id, connects)
	}
	return g
}

type graph struct {
	nodes map[uint]node
}

type node struct {
	id       uint
	connects []uint
}

type grid [][]uint

func (g *graph) walkToCenter() uint {
	width := uint(math.Sqrt(float64(g.nodeCount())))
	if width == 1 {
		expect(len(g.nodes) == 1)
		for id := range g.nodes {
			return id
		}
	}

	expect(width%2 == 1)
	halfWidth := width/2 + 1
	var usedNodes nodeSet

	corners := g.findCorners()
	winTopLeft := corners[0]
	usedNodes.add(winTopLeft)

	bottomAndRight := g.filteredNeighbors(winTopLeft, 3, &usedNodes)
	expect(len(bottomAndRight) == 2)
	usedNodes.add(bottomAndRight...)
	winCenter := g.firstCommonNeighborNot(bottomAndRight[0], bottomAndRight[1], winTopLeft.id)
	usedNodes.add(winCenter)

	for i := uint(3); i <= halfWidth; i++ {
		bottomAndRight = g.filteredNeighbors(winCenter, 4, &usedNodes)
		expect(len(bottomAndRight) == 2)
		usedNodes.add(bottomAndRight...)
		winCenter = g.firstCommonNeighborNot(bottomAndRight[0], bottomAndRight[1], winCenter.id)
		usedNodes.add(winCenter)
	}

	return winCenter.id
}

func (g *graph) toGrid() grid {
	width := uint(math.Sqrt(float64(g.nodeCount())))
	r := make(grid, width)
	for i := range r {
		r[i] = make([]uint, width)
	}

	var usedNodes nodeSet
	corners := g.findCorners()
	topLeft := corners[0]
	usedNodes.add(topLeft)

	r[0][0] = topLeft.id
	if width == 1 {
		return r
	}

	lastNode := topLeft
	for x := uint(1); x < width-1; x++ {
		candidates := g.filteredNeighbors(lastNode, 3, &usedNodes)
		expect(x == 1 && len(candidates) == 2 || len(candidates) == 1)
		r[0][x] = candidates[0].id
		usedNodes.add(candidates[0])
		lastNode = candidates[0]
	}
	topRightCandidates := g.filteredNeighbors(lastNode, 2, &usedNodes)
	expect(len(topRightCandidates) == 1)
	topRight := topRightCandidates[0]
	expect(slices.ContainsFunc(corners, func(n node) bool {
		return n.id == topRight.id
	}))
	r[0][width-1] = topRight.id
	usedNodes.add(topRight)

	for y := uint(1); y < width; y++ {
		requiredConns := uint(3)
		if y == (width - 1) {
			requiredConns = 2
		}
		leftCandidates := g.filteredNeighbors(g.mustGetNode(r[y-1][0]), requiredConns, &usedNodes)
		expect(len(leftCandidates) == 1)
		left := leftCandidates[0]
		r[y][0] = left.id
		usedNodes.add(left)
		lastNode = left

		for x := uint(1); x < width; x++ {
			n := g.firstCommonNeighborNot(lastNode, g.mustGetNode(r[y-1][x]), r[y-1][x-1])
			r[y][x] = n.id
			usedNodes.add(n)
			lastNode = n
		}
		expect(y < (width-1) && len(lastNode.connects) == 3 || y == (width-1) && len(lastNode.connects) == 2)
	}

	return r
}

func (g *graph) add(nodeID uint, connects []uint) {
	if g.nodes == nil {
		g.nodes = make(map[uint]node)
	}

	for _, neighborID := range connects {
		neighbor := g.nodes[neighborID]
		neighbor.id = neighborID
		neighbor.connects = append(neighbor.connects, nodeID)
		g.nodes[neighborID] = neighbor
	}

	n := g.nodes[nodeID]
	n.id = nodeID
	n.connects = sliceUnion(connects, n.connects)
	g.nodes[nodeID] = n
}

func (g *graph) nodeCount() uint {
	return uint(len(g.nodes))
}

func (g *graph) findCorners() []node {
	corners := make([]node, 0, 4)
	for _, n := range g.nodes {
		if len(n.connects) == 2 {
			corners = append(corners, n)
		}
	}
	expect(len(corners) == 4)
	return corners
}

func (g *graph) filteredNeighbors(from node, conns uint, notIn *nodeSet) []node {
	r := make([]node, 0, 4)
	for _, nodeID := range from.connects {
		if notIn.contains(nodeID) {
			continue
		}
		n := g.mustGetNode(nodeID)
		if uint(len(n.connects)) != conns {
			continue
		}
		r = append(r, n)
	}
	return r
}

func expect(cond bool) {
	if !cond {
		panic("expectation failed")
	}
}

type nodeSet struct {
	m map[uint]struct{}
}

func (ns *nodeSet) ensure() {
	if ns.m == nil {
		ns.m = make(map[uint]struct{})
	}
}

func (ns *nodeSet) add(nodes ...node) {
	ns.ensure()
	for _, n := range nodes {
		ns.m[n.id] = struct{}{}
	}
}

func (ns *nodeSet) contains(nodeID uint) bool {
	if ns.m == nil {
		return false
	}
	_, ok := ns.m[nodeID]
	return ok
}

func (g *graph) firstCommonNeighborNot(a, b node, notID uint) node {
	for _, av := range a.connects {
		if av == notID {
			continue
		}
		for _, bv := range b.connects {
			if bv == notID {
				continue
			}
			if av == bv {
				return g.mustGetNode(av)
			}
		}
	}
	panic("no intersect")
}

func (g *graph) mustGetNode(id uint) node {
	n, ok := g.nodes[id]
	if !ok {
		panic(fmt.Sprintf("node with id %d not found", id))
	}
	return n
}

func (g grid) mustFindID(id uint) [2]int {
	for y, row := range g {
		for x, xyID := range row {
			if xyID == id {
				return [2]int{y, x}
			}
		}
	}
	log.Fatalf("id %d not found in grid", id)
	return [2]int{-1, -1}
}

func sliceUnion[T comparable](a, b []T) []T {
	var v, t []T
	if len(a) > len(b) {
		v = a
		t = b
	} else {
		v = b
		t = a
	}
	u := make([]T, len(v), len(a)+len(b))
	copy(u, v)
	for _, tv := range t {
		if !slices.Contains(v, tv) {
			u = append(u, tv)
		}
	}
	return u
}

type trafo struct {
	shiftY int
	shiftX int
	flip   uint8
}

const (
	maskFlipTopLeftBottomRight = uint8(1)
	maskFlipY                  = uint8(2)
	maskFlipX                  = uint8(4)
	modFlip                    = 8
)

func (t *trafo) applyToCoord(coord [2]int, width int) [2]int {
	if (t.flip & maskFlipY) != 0 {
		coord[0] = width - 1 - coord[0]
	}
	if (t.flip & maskFlipX) != 0 {
		coord[1] = width - 1 - coord[1]
	}
	if (t.flip & maskFlipTopLeftBottomRight) != 0 {
		coord = [2]int{coord[1], coord[0]}
	}
	coord[0] += t.shiftY
	coord[1] += t.shiftX
	return coord
}

func (t *trafo) apply(coords [3][2]int, width int) [3][2]int {
	var r [3][2]int
	for i, coord := range coords {
		r[i] = t.applyToCoord(coord, width)
	}
	return r
}

func (t *trafo) isIdentity() bool {
	return t.flip == 0 && t.shiftY == 0 && t.shiftX == 0
}

func (t *trafo) inc(maxShift int) {
	t.shiftX = (t.shiftX + 1) % maxShift
	if t.shiftX == 0 {
		t.shiftY = (t.shiftY + 1) % maxShift
	}
	if t.shiftX != 0 || t.shiftY != 0 {
		return
	}

	t.flip = (t.flip + 1) % modFlip
}
