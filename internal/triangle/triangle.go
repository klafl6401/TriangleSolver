package triangle

import (
	"fmt"
	"math"
)

type Triangle struct {
	Sides  map[byte]float64
	Angles map[byte]float64
}

var ALL_ANGLES = []byte{'A', 'B', 'C'}
var ALL_SIDES = []byte{'a', 'b', 'c'}

/*
    A
 c / \ b
  /   \
 B-----C
    a
*/

func (t Triangle) View() string {
	tri := `
    %.0f
 %.0f / \ %.0f
  /   \
 %.0f-----%.0f
    %.0f
`
	newTriString := fmt.Sprintf(tri, t.Angles['A'], t.Sides['c'], t.Sides['b'], t.Angles['B'], t.Angles['C'], t.Sides['a'])
	return newTriString
}

// check for AAS, ASA, SSA then use law of sines
// check for SSS, SAS then use law of cosines
func (t Triangle) Solve() (success bool) {
	for i := 0; i < 6; i++ {
		if t.IsSolved() {
			return true
		}

		progress := false

		if t.inferThirdAngle() {
			progress = true
		}

		if t.lawOfSine() {
			progress = true
		}

		if t.lawOfCosine() {
			progress = true
		}

		if !progress {
			break
		}
	}

	return false
}

// A + B + C = 180 egor 180-A-B = C
func (t Triangle) inferThirdAngle() bool {
	unknowns := []byte{}
	var sum float64 = 0

	for _, v := range ALL_ANGLES {
		if a := t.Angles[v]; a != 0 {
			sum += a
		} else {
			unknowns = append(unknowns, v)
		}
	}

	if len(unknowns) == 1 {
		t.Angles[unknowns[0]] = 180 - sum
		return true
	}

	return false
}

func (t Triangle) lawOfSine() bool {
	var completeRatio float64 = 0
	for i, anglePair := range ALL_ANGLES {
		sidePair := ALL_SIDES[i]

		angle := t.Angles[anglePair]
		side := t.Sides[sidePair]
		if angle != 0 && side != 0 {
			completeRatio = side / math.Sin(angle*(math.Pi/180))
		}
	}

	// no side/angle pair
	if completeRatio == 0 {
		return false
	}

	progress := false
	for i, anglePair := range ALL_ANGLES {
		sidePair := ALL_SIDES[i]

		angle := t.Angles[anglePair]
		side := t.Sides[sidePair]

		if side == 0 && angle != 0 { // angle without a side
			t.Sides[sidePair] = completeRatio * math.Sin(angle*(math.Pi/180))
			progress = true
		} else if side != 0 && angle == 0 {
			v := side / completeRatio

			if v >= -1 && v <= 1 {
				t.Angles[anglePair] = math.Asin(v) * (180 / math.Pi)
				progress = true
			}
		}
	}

	return progress
}

// a^2=b^2+c^2-2bccosA
func (t Triangle) lawOfCosine() bool {
	progress := false

	pairs := []struct{ sideA, sideB, sideC, angleA byte }{
		{'a', 'b', 'c', 'A'},
		{'b', 'a', 'c', 'B'},
		{'c', 'a', 'b', 'C'},
	}

	for _, p := range pairs {
		a := t.Sides[p.sideA]
		b := t.Sides[p.sideB]
		c := t.Sides[p.sideC]
		A := t.Angles[p.angleA]

		if a == 0 && b != 0 && c != 0 && A != 0 { // SAS
			t.Sides[p.sideA] = math.Sqrt(b*b + c*c - 2*b*c*math.Cos(A*(math.Pi/180)))
			progress = true
		} else if a != 0 && b != 0 && c != 0 && A == 0 { // SSS
			result := math.Acos(
				(a*a-b*b-c*c)/(-2*b*c),
			) * (180 / math.Pi)
			if math.IsNaN(result) == false {
				t.Angles[p.angleA] = result
				progress = true
			}
		}
	}

	return progress
}

func (t Triangle) IsSolved() bool {
	for _, v := range ALL_SIDES {
		if t.Sides[v] == 0 {
			return false
		}
	}

	for _, v := range ALL_ANGLES {
		if t.Angles[v] == 0 {
			return false
		}
	}

	return true
}

func NewTriangle(sides map[byte]float64, angles map[byte]float64) Triangle {
	t := Triangle{
		Sides:  sides,
		Angles: angles,
	}

	return t
}
