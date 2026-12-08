package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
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
		day07a(f)
	} else {
		day07b(f)
	}
}

func day07a(r io.Reader) {
	readAndSolve(r, "SHOVEL")
}

func day07b(r io.Reader) {
	readAndSolve(r, "X")
}

func readAndSolve(r io.Reader, searchVar string) {
	scanner := bufio.NewScanner(r)
	var clauses []clause
	for scanner.Scan() {
		c := parseClause(scanner.Text())
		clauses = append(clauses, c)
	}
	x, y, ok := solve(clauses, searchVar)
	if !ok {
		fmt.Println("no solution")
	} else {
		fmt.Printf("%d,%d\n", x, y)
	}
}

type clause struct {
	Name string
	Type clauseType
	X    int
	Y    int
	Op1  string
	Op2  string
}

type clauseType uint8

const (
	at clauseType = iota
	relative
	between
)

func parseClause(s string) clause {
	var c clause

	if _, err := fmt.Sscanf(s, "%s is at %d,%d", &c.Name, &c.X, &c.Y); err == nil {
		c.Type = at
		return c
	}

	if _, err := fmt.Sscanf(s, "%s is %d,%d from %s", &c.Name, &c.X, &c.Y, &c.Op1); err == nil {
		c.Type = relative
		return c
	}

	if _, err := fmt.Sscanf(s, "%s is between %s and %s", &c.Name, &c.Op1, &c.Op2); err == nil {
		c.Type = between
		return c
	}

	log.Fatalf("cannot parse clause: %s", s)
	return c
}

type equation struct {
	T   []term
	RHS int
}

type term struct{ V, K int }

func (c *clause) toEquations(vm *varMap) []equation {
	switch c.Type {
	case at:
		lhX := vm.put(c.Name + ".X")
		lhY := vm.put(c.Name + ".Y")
		return []equation{
			{[]term{{lhX, 1}}, c.X},
			{[]term{{lhY, 1}}, c.Y},
		}
	case relative:
		// lh is op1 + C <=> lh - op1 = C
		lhX := vm.put(c.Name + ".X")
		lhY := vm.put(c.Name + ".Y")
		op1X := vm.put(c.Op1 + ".X")
		op1Y := vm.put(c.Op1 + ".Y")
		return []equation{
			{[]term{{lhX, 1}, {op1X, -1}}, c.X},
			{[]term{{lhY, 1}, {op1Y, -1}}, c.Y},
		}
	case between:
		lhX := vm.put(c.Name + ".X")
		lhY := vm.put(c.Name + ".Y")
		op1X := vm.put(c.Op1 + ".X")
		op1Y := vm.put(c.Op1 + ".Y")
		op2X := vm.put(c.Op2 + ".X")
		op2Y := vm.put(c.Op2 + ".Y")
		// a + 2 * (x - a) - b = 0 <=> -a + 2x - b = 0
		return []equation{
			{[]term{{op1X, -1}, {lhX, 2}, {op2X, -1}}, 0},
			{[]term{{op1Y, -1}, {lhY, 2}, {op2Y, -1}}, 0},
		}
	default:
		panic("unreachable")
	}
}

type varMap struct {
	m   map[string]int
	ctr int
}

func (v *varMap) put(s string) int {
	if v.m == nil {
		v.m = make(map[string]int)
	}
	i, found := v.m[s]
	if found {
		return i
	}
	i = v.ctr
	v.m[s] = i
	v.ctr++
	return i
}

func (v *varMap) count() int {
	return len(v.m)
}

func solve(clauses []clause, searchVar string) (v1, v2 int, ok bool) {
	var eqs []equation
	var vm varMap
	for _, c := range clauses {
		eqs = append(eqs, c.toEquations(&vm)...)
	}
	n := vm.count()

	// Build augmented matrix [A | rhs]
	m := make([][]float64, len(eqs))
	for i, e := range eqs {
		row := make([]float64, n+1)
		for _, t := range e.T {
			row[t.V] += float64(t.K)
		}
		row[n] = float64(e.RHS)
		m[i] = row
	}

	// Gauss-Jordan to reduced row echelon form with partial pivoting (built with help from Claude for laziness)
	pivotRow := make([]int, n)
	for i := range pivotRow {
		pivotRow[i] = -1
	}
	const eps = 1e-9
	r := 0
	for c := 0; c < n && r < len(m); c++ {
		p := r
		for i := r + 1; i < len(m); i++ {
			if math.Abs(m[i][c]) > math.Abs(m[p][c]) {
				p = i
			}
		}
		if math.Abs(m[p][c]) < eps {
			continue
		}
		m[r], m[p] = m[p], m[r]
		inv := 1 / m[r][c]
		for j := c; j <= n; j++ {
			m[r][j] *= inv
		}
		m[r][c] = 1
		for i := range m {
			if i == r || math.Abs(m[i][c]) < eps {
				continue
			}
			f := m[i][c]
			for j := c; j <= n; j++ {
				m[i][j] -= f * m[r][j]
			}
			m[i][c] = 0
		}
		pivotRow[c] = r
		r++
	}

	get := func(t int) (float64, bool) {
		pr := pivotRow[t]
		if pr < 0 {
			return 0, false
		}
		for c := 0; c < n; c++ {
			if c != t && math.Abs(m[pr][c]) > eps {
				return 0, false // depends on a free variable
			}
		}
		return m[pr][n], true
	}

	r1, r1ok := get(vm.put(searchVar + ".X"))
	r2, r2ok := get(vm.put(searchVar + ".Y"))
	if !r1ok || !r2ok {
		return 0, 0, false
	}
	return int(math.Round(r1)), int(math.Round(r2)), true
}
