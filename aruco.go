package aruco

import (
	"errors"
	"fmt"
	"io"
	"math/bits"
	"strings"

	"zappem.net/pub/graphics/svgof"
)

// dictionary holds the code mapping.
var dictionary = []uint64{
	0b10000,
	0b10111,
	0b01001,
	0b01110,
}

// Array holds a code [rows][cols] (false=0 true=1).
type Array [7][7]bool

func (a Array) String() string {
	var lines []string
	for i := 0; i < 7; i++ {
		var bits []string
		for j := 0; j < 7; j++ {
			bit := "."
			if a[i][j] {
				bit = "#"
			}
			bits = append(bits, bit)
		}
		lines = append(lines, strings.Join(bits, ""))
	}
	return strings.Join(lines, "\n")
}

var ErrInvalidCode = errors.New("invalid aruco code")

// Encode encodes a code in the range [0,1023].
func Encode(code int) (a Array, err error) {
	if code > 1023 || code < 0 {
		err = ErrInvalidCode
		return
	}
	for i := 1; i < 6; i++ {
		val := (code >> (2 * (5 - i))) & 3
		enc := dictionary[val]
		for j := 0; j < 5; j++ {
			if enc&1 != 0 {
				a[i][5-j] = true
			}
			enc = enc >> 1
		}
	}
	return
}

// Turn performs a clockwise 90 degree rotation of the inner 5x5 grid
// of the array.
func (a *Array) Turn() {
	a[1][1], a[1][5], a[5][5], a[5][1] = a[1][5], a[5][5], a[5][1], a[1][1]
	a[1][2], a[2][5], a[5][4], a[4][1] = a[2][5], a[5][4], a[4][1], a[1][2]
	a[1][3], a[3][5], a[5][3], a[3][1] = a[3][5], a[5][3], a[3][1], a[1][3]
	a[1][4], a[4][5], a[5][2], a[2][1] = a[4][5], a[5][2], a[2][1], a[1][4]
	a[2][2], a[2][4], a[4][4], a[4][2] = a[2][4], a[4][4], a[4][2], a[2][2]
	a[2][3], a[3][4], a[4][3], a[3][2] = a[3][4], a[4][3], a[3][2], a[2][3]
}

// Decode decodes a code from an Array. It returns how many times the
// array was rotated by 90 degress (counter clockwise?). If no code is
// recognized, the value is considered invalid.
func (a Array) Decode() (code, turns int, err error) {
	bad := 0
	for i := 0; i < 6; i++ {
		if a[0][i] {
			bad++
		}
		if a[6][i+1] {
			bad++
		}
		if a[i][6] {
			bad++
		}
		if a[i+1][0] {
			bad++
		}
	}
	if bad > 3 {
		err = ErrInvalidCode
		return
	}

	for turns = 0; turns < 4; turns++ {
		diffs := 0
		code = 0
		for i := 1; i < 6; i++ {
			var val uint64
			for j := 1; j < 6; j++ {
				val <<= 1
				if a[i][j] {
					val = val | 1
				}
			}
			best := 6
			bestj := -1
			for j := 0; j < 4; j++ {
				dist := bits.OnesCount64(dictionary[j] ^ val)
				if j == 0 || dist < best {
					best = dist
					bestj = j
					if best == 0 {
						break
					}
				}
			}
			diffs += best
			code = (code << 2) | int(bestj)
		}
		if diffs < 2 {
			return
		}
		a.Turn()
	}
	err = ErrInvalidCode
	return
}

// SVG writes an SVG of an Array with total dimension edge x edge (mm).
func (a Array) SVG(out io.Writer, edge float64) {
	outline := edge * 0.01
	block := edge * 0.1
	margin := (edge - 7*block) * 0.5
	canvas := svgof.New(out)
	canvas.Decimals = 3
	canvas.StartviewUnit(edge, edge, "mm", 0, 0, edge, edge)
	canvas.Rect(0, 0, edge, edge, `fill="white"`)
	canvas.Polygon([]float64{0, edge, edge, 0}, []float64{0, 0, edge, edge}, fmt.Sprintf(`fill="none" stroke="black" stroke-width="%.3f"`, outline))
	for i := 0; i < 7; i++ {
		y0 := margin + float64(i)*block
		for j := 0; j < 7; j++ {
			if !a[i][j] {
				x0 := margin + float64(j)*block
				canvas.Rect(x0, y0, block, block, fmt.Sprintf(`fill="black" stroke="black" stroke-width="%.3f"`, outline))
			}
		}
	}
	canvas.End()
}
