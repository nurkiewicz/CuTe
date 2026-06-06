package main

import "math"

// BlockAnalyzer AI for finding the best block placement.
// Used in demo mode and cheat feature.

const (
	HeightsWeight = -8
	DistsWeight   = -256
	EdgesWeight   = 1
	AllRotations  = 24
)

// 24 unique rotation codes - minimal rotations to reach each orientation
var rotCodes = [AllRotations]string{
	"", "x", "XX", "X", "yZ", "y", "yz", "zzY", "zz", "YYX", "YY", "YYx",
	"Zy", "ZYY", "ZY", "Z", "YZ", "Y", "Yz", "Yzz", "zy", "zyy", "zY", "z",
}

// Sequence to iterate through all 24 unique rotations
const rotationSequence = "xxxyzzzyxxxzyyyxzzzxyyyz"

const (
	AIIdle = iota
	AITransforming
)

type Analyzer struct {
	engine       *Engine
	bestX, bestY int
	bestRotation int
	bestFactor   int
	transformRot int
	state        int

	block         Block
	cuboidHeights [][]int
}

func NewAnalyzer(engine *Engine) *Analyzer {
	return &Analyzer{
		engine: engine,
		state:  AIIdle,
	}
}

// FindBestPosition analyzes all possible positions and rotations.
func (a *Analyzer) FindBestPosition() {
	a.block = a.engine.Current
	a.block.Pos.Z = a.engine.Depth - 3
	a.bestFactor = math.MinInt32

	a.countCuboidHeights()

	for rot := 0; rot < AllRotations; rot++ {
		a.checkAllPositions(rot)
		if rot < AllRotations-1 {
			a.rotateAnalysisBlock(rotationSequence[rot])
		}
	}

	a.transformRot = 0
	a.state = AITransforming
}

// TransformStep performs one step of block transformation toward best position.
// Returns true when transformation is complete.
func (a *Analyzer) TransformStep() bool {
	codes := rotCodes[a.bestRotation]

	// Perform pending rotations
	if a.transformRot < len(codes) {
		if a.rotateCurrentBlock(codes[a.transformRot]) {
			a.transformRot++
		}
		return false
	}

	// Move block to target position
	cur := &a.engine.Current
	if cur.Pos.X > a.bestX {
		a.engine.Move(-1, 0)
		return false
	}
	if cur.Pos.X < a.bestX {
		a.engine.Move(1, 0)
		return false
	}
	if cur.Pos.Y > a.bestY {
		a.engine.Move(0, -1)
		return false
	}
	if cur.Pos.Y < a.bestY {
		a.engine.Move(0, 1)
		return false
	}

	a.state = AIIdle
	return true
}

func (a *Analyzer) countCuboidHeights() {
	a.cuboidHeights = make([][]int, a.engine.Size)
	for x := 0; x < a.engine.Size; x++ {
		a.cuboidHeights[x] = make([]int, a.engine.Size)
		for y := 0; y < a.engine.Size; y++ {
			h := -1
			for z := a.engine.Depth - 1; z >= 0; z-- {
				if a.engine.Cuboid[x][y][z] {
					h = z
					break
				}
			}
			a.cuboidHeights[x][y] = h
		}
	}
}

func (a *Analyzer) checkAllPositions(rotation int) {
	for y := 0; y < a.engine.Size; y++ {
		for x := 0; x < a.engine.Size; x++ {
			a.block.Pos.X = x
			a.block.Pos.Y = y
			if a.engine.CanPut(&a.block) {
				factor := a.countFactor()
				if factor > a.bestFactor ||
					(factor == a.bestFactor && len(rotCodes[rotation]) < len(rotCodes[a.bestRotation])) {
					a.bestX = x
					a.bestY = y
					a.bestFactor = factor
					a.bestRotation = rotation
				}
			}
		}
	}
}

func (a *Analyzer) distance() int {
	dist := a.engine.Depth
	for x := -a.block.Range; x <= a.block.Range; x++ {
		for y := -a.block.Range; y <= a.block.Range; y++ {
			for z := -a.block.Range; z <= a.block.Range; z++ {
				if a.block.At(x, y, z) {
					gx := a.block.Pos.X + x
					gy := a.block.Pos.Y + y
					if gx >= 0 && gx < a.engine.Size && gy >= 0 && gy < a.engine.Size {
						h := a.cuboidHeights[gx][gy]
						curDist := a.block.Pos.Z + z - h - 1
						if curDist < dist {
							dist = curDist
						}
					}
					break // only lowest cube per (x,y) column
				}
			}
		}
	}
	return dist
}

func (a *Analyzer) countFactor() int {
	dist := a.distance()
	a.block.Pos.Z -= dist

	heightsFactor := 0
	distsFactor := 0
	edgeFactor := 0

	for x := -a.block.Range; x <= a.block.Range; x++ {
		for y := -a.block.Range; y <= a.block.Range; y++ {
			for z := -a.block.Range; z <= a.block.Range; z++ {
				if a.block.At(x, y, z) {
					heightsFactor += a.block.Pos.Z + z

					bx := a.block.Pos.X + x
					by := a.block.Pos.Y + y
					bz := a.block.Pos.Z + z

					// Edge fitting: touching walls or existing cubes
					if bx-1 < 0 || a.engine.Cuboid[bx-1][by][bz] {
						edgeFactor++
					}
					if bx+1 >= a.engine.Size || a.engine.Cuboid[bx+1][by][bz] {
						edgeFactor++
					}
					if by-1 < 0 || a.engine.Cuboid[bx][by-1][bz] {
						edgeFactor++
					}
					if by+1 >= a.engine.Size || a.engine.Cuboid[bx][by+1][bz] {
						edgeFactor++
					}

					// Holes below block cubes
					belowEmpty := !a.block.At(x, y, z-1)
					if belowEmpty && bz-1 >= 0 && !a.engine.Cuboid[bx][by][bz-1] {
						distsFactor++
					}
				}
			}
		}
	}

	a.block.Pos.Z += dist
	return heightsFactor*HeightsWeight + distsFactor*DistsWeight + edgeFactor*EdgesWeight
}

func (a *Analyzer) rotateAnalysisBlock(axis byte) {
	switch axis {
	case 'x':
		a.block.RotateX(false)
	case 'X':
		a.block.RotateX(true)
	case 'y':
		a.block.RotateY(false)
	case 'Y':
		a.block.RotateY(true)
	case 'z':
		a.block.RotateZ(false)
	case 'Z':
		a.block.RotateZ(true)
	}
}

func (a *Analyzer) rotateCurrentBlock(axis byte) bool {
	switch axis {
	case 'x':
		return a.engine.RotateXCW()
	case 'X':
		return a.engine.RotateXCCW()
	case 'y':
		return a.engine.RotateYCW()
	case 'Y':
		return a.engine.RotateYCCW()
	case 'z':
		return a.engine.RotateZCW()
	case 'Z':
		return a.engine.RotateZCCW()
	}
	return false
}
