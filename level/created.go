package level

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

var (
	reCreated    = regexp.MustCompile(`(?i)\bif\s*\(\s*(?:[^()&]*\|\|\s*)?created\s*(?:\|\|[^()&]*)?\)|\bfunction\s+oncreated\s*\(\s*\)`)
	reMove       = regexp.MustCompile(`(?is)^(?:this\.)?([xy])\s*(\+\+|--|[-+*/]?=)\s*(.*)$`)
	reOperand    = regexp.MustCompile(`(?i)^(?:(?:this\.)?[xy]\b|\d+(?:\.\d*)?|\.\d+)`)
	createdMoves = map[string][]move{}
)

type move struct {
	y    bool
	op   byte
	expr string
}

func readImagePart(code string) []string {
	return reImgPart.FindStringSubmatch(reScriptComment.ReplaceAllString(code, ""))
}

// createdStatements returns the unconditional statements of every block that runs when the NPC is created.
func createdStatements(code string) (out []string) {
	for _, at := range reCreated.FindAllStringIndex(code, -1) {
		body := strings.TrimSpace(code[at[1]:])
		if !strings.HasPrefix(body, "{") {
			statement, _, _ := strings.Cut(body, ";")
			out = append(out, statement)
			continue
		}
		depth, start, quoted := 0, 1, false
		for i := 0; i < len(body); i++ {
			switch ch := body[i]; {
			case ch == '"':
				quoted = !quoted
			case quoted:
			case ch == '{':
				depth, start = depth+1, i+1
			case ch == '}':
				if depth == 1 {
					out = append(out, body[start:i])
				}
				depth, start = depth-1, i+1
			case ch == ';' && depth == 1:
				out, start = append(out, body[start:i]), i+1
			}
			if depth == 0 {
				break
			}
		}
	}
	return out
}

func readCreatedMoves(code string) (moves []move) {
	for _, statement := range createdStatements(reScriptComment.ReplaceAllString(code, "")) {
		m := reMove.FindStringSubmatch(strings.TrimSpace(statement))
		if m == nil {
			continue
		}
		next := move{y: strings.EqualFold(m[1], "y"), op: m[2][0], expr: m[3]}
		if m[2] == "++" || m[2] == "--" {
			next.expr = "1"
		}
		moves = append(moves, next)
	}
	return moves
}

// Placed returns the object where its created script moves it, leaving the saved position unchanged.
func (e *Editor) Placed(o levelfmt.Object) levelfmt.Object {
	if o.Type != levelfmt.ObjNPC {
		return o
	}
	moves := Memo(createdMoves, o.Code, readCreatedMoves)
	if len(moves) == 0 {
		return o
	}
	left, top := 0.0, 0.0
	if e.GMap != nil {
		left, top = math.Floor(o.X/MemberSize)*MemberSize, math.Floor(o.Y/MemberSize)*MemberSize
	}
	x, y := o.X-left, o.Y-top
	for _, m := range moves {
		target := &x
		if m.y {
			target = &y
		}
		c := calc{text: m.expr, x: x, y: y}
		if v := apply(*target, m.op, c.sum()); !c.bad && strings.TrimSpace(c.text) == "" && !math.IsNaN(v) && !math.IsInf(v, 0) {
			*target = v
		}
	}
	o.X, o.Y = x+left, y+top
	return o
}

type calc struct {
	text string
	x, y float64
	bad  bool
}

func apply(a float64, op byte, b float64) float64 {
	switch op {
	case '+':
		return a + b
	case '-':
		return a - b
	case '*':
		return a * b
	case '/':
		return a / b
	}
	return b
}

func (c *calc) next(ops string) byte {
	c.text = strings.TrimLeft(c.text, " \t\r\n")
	if c.text == "" || strings.IndexByte(ops, c.text[0]) < 0 {
		return 0
	}
	op := c.text[0]
	c.text = c.text[1:]
	return op
}

func (c *calc) sum() float64 {
	v := c.product()
	for op := c.next("+-"); op != 0; op = c.next("+-") {
		v = apply(v, op, c.product())
	}
	return v
}

func (c *calc) product() float64 {
	v := c.value()
	for op := c.next("*/"); op != 0; op = c.next("*/") {
		v = apply(v, op, c.value())
	}
	return v
}

func (c *calc) value() float64 {
	switch c.next("-+(") {
	case '-':
		return -c.value()
	case '+':
		return c.value()
	case '(':
		v := c.sum()
		c.bad = c.next(")") == 0 || c.bad
		return v
	}
	token := reOperand.FindString(c.text)
	c.text = c.text[len(token):]
	switch strings.TrimPrefix(strings.ToLower(token), "this.") {
	case "x":
		return c.x
	case "y":
		return c.y
	}
	v, err := strconv.ParseFloat(token, 64)
	c.bad = c.bad || err != nil
	return v
}
