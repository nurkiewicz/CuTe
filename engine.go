package main

import (
	"math"
	"math/rand"
)

const (
	MaxSpeed             = 9
	MoveForwardPeriodMax = 5.0  // seconds at speed 0
	MoveForwardPeriodMin = 0.15 // seconds at speed 9
	SpeedChangePeriod    = 60.0 // seconds between speed increases
)

type Point3i struct{ X, Y, Z int }

type Block struct {
	Cubes [5][5][5]bool
	Size  int
	Range int
	Pos   Point3i
}

func NewBlockFromDef(def BlockDef, gameSize, gameDepth int) Block {
	b := Block{Size: def.Size, Range: def.Size / 2}
	b.Pos.X = gameSize / 2
	b.Pos.Y = gameSize / 2
	b.Pos.Z = gameDepth - 1
	r := b.Range
	idx := 0
	for z := r; z >= -r; z-- {
		for y := r; y >= -r; y-- {
			if idx < len(def.Data) {
				line := def.Data[idx]
				for x := 0; x < b.Size && x < len(line); x++ {
					if line[x] == 'X' {
						b.Cubes[x+2-r][y+2][z+2] = true
					}
				}
			}
			idx++
		}
	}
	return b
}

func (b *Block) At(x, y, z int) bool {
	ax, ay, az := x+2, y+2, z+2
	if ax < 0 || ax >= 5 || ay < 0 || ay >= 5 || az < 0 || az >= 5 {
		return false
	}
	return b.Cubes[ax][ay][az]
}

func (b *Block) CountCubes() int {
	count := 0
	for x := -b.Range; x <= b.Range; x++ {
		for y := -b.Range; y <= b.Range; y++ {
			for z := -b.Range; z <= b.Range; z++ {
				if b.At(x, y, z) {
					count++
				}
			}
		}
	}
	return count
}

func shift4(e1, e2, e3, e4 *bool, ccw bool) {
	tmp := *e1
	if ccw {
		*e1 = *e4; *e4 = *e3; *e3 = *e2; *e2 = tmp
	} else {
		*e1 = *e2; *e2 = *e3; *e3 = *e4; *e4 = tmp
	}
}

func (b *Block) RotateX(ccw bool) {
	if b.Range > 0 {
		for x := 2 - b.Range; x <= 2+b.Range; x++ {
			shift4(&b.Cubes[x][3][3], &b.Cubes[x][1][3], &b.Cubes[x][1][1], &b.Cubes[x][3][1], ccw)
			shift4(&b.Cubes[x][3][2], &b.Cubes[x][2][3], &b.Cubes[x][1][2], &b.Cubes[x][2][1], ccw)
		}
	}
	if b.Range > 1 {
		for x := 2 - b.Range; x <= 2+b.Range; x++ {
			shift4(&b.Cubes[x][4][4], &b.Cubes[x][0][4], &b.Cubes[x][0][0], &b.Cubes[x][4][0], ccw)
			shift4(&b.Cubes[x][3][4], &b.Cubes[x][0][3], &b.Cubes[x][1][0], &b.Cubes[x][4][1], ccw)
			shift4(&b.Cubes[x][2][4], &b.Cubes[x][0][2], &b.Cubes[x][2][0], &b.Cubes[x][4][2], ccw)
			shift4(&b.Cubes[x][1][4], &b.Cubes[x][0][1], &b.Cubes[x][3][0], &b.Cubes[x][4][3], ccw)
		}
	}
}

func (b *Block) RotateY(ccw bool) {
	if b.Range > 0 {
		for y := 2 - b.Range; y <= 2+b.Range; y++ {
			shift4(&b.Cubes[3][y][3], &b.Cubes[3][y][1], &b.Cubes[1][y][1], &b.Cubes[1][y][3], ccw)
			shift4(&b.Cubes[3][y][2], &b.Cubes[2][y][1], &b.Cubes[1][y][2], &b.Cubes[2][y][3], ccw)
		}
	}
	if b.Range > 1 {
		for y := 2 - b.Range; y <= 2+b.Range; y++ {
			shift4(&b.Cubes[4][y][0], &b.Cubes[0][y][0], &b.Cubes[0][y][4], &b.Cubes[4][y][4], ccw)
			shift4(&b.Cubes[4][y][1], &b.Cubes[1][y][0], &b.Cubes[0][y][3], &b.Cubes[3][y][4], ccw)
			shift4(&b.Cubes[4][y][2], &b.Cubes[2][y][0], &b.Cubes[0][y][2], &b.Cubes[2][y][4], ccw)
			shift4(&b.Cubes[4][y][3], &b.Cubes[3][y][0], &b.Cubes[0][y][1], &b.Cubes[1][y][4], ccw)
		}
	}
}

func (b *Block) RotateZ(ccw bool) {
	if b.Range > 0 {
		for z := 2 - b.Range; z <= 2+b.Range; z++ {
			shift4(&b.Cubes[3][3][z], &b.Cubes[1][3][z], &b.Cubes[1][1][z], &b.Cubes[3][1][z], ccw)
			shift4(&b.Cubes[2][3][z], &b.Cubes[1][2][z], &b.Cubes[2][1][z], &b.Cubes[3][2][z], ccw)
		}
	}
	if b.Range > 1 {
		for z := 2 - b.Range; z <= 2+b.Range; z++ {
			shift4(&b.Cubes[4][4][z], &b.Cubes[0][4][z], &b.Cubes[0][0][z], &b.Cubes[4][0][z], ccw)
			shift4(&b.Cubes[3][4][z], &b.Cubes[0][3][z], &b.Cubes[1][0][z], &b.Cubes[4][1][z], ccw)
			shift4(&b.Cubes[2][4][z], &b.Cubes[0][2][z], &b.Cubes[2][0][z], &b.Cubes[4][2][z], ccw)
			shift4(&b.Cubes[1][4][z], &b.Cubes[0][1][z], &b.Cubes[3][0][z], &b.Cubes[4][3][z], ccw)
		}
	}
}

// Engine is the core game logic.
type Engine struct {
	Size  int
	Depth int

	Cuboid  [][][]bool // [x][y][z]
	Current Block
	Next    Block
	Blocks  []BlockDef

	Points       int
	Speed        int
	Multiplier   int
	IsGameOver   bool
	IsPaused     bool
	NeedAnalysis bool
	DemoMode     bool

	// Animation interpolation
	PosShift   [3]float32
	AngleShift [3]float32

	// Plane removal animation (like original's two-phase removal)
	IsRemoving  bool      // true during plane removal animation
	FadeAlpha   float32   // 1.0 -> 0.0 during fade phase
	PlaneZShift []float32 // per-plane Z shift during collapse phase
	FadingAtZ   []int     // original Z positions of planes being faded
}

func NewEngine(size, depth, blockSet int) *Engine {
	e := &Engine{
		Size:       size,
		Depth:      depth,
		Multiplier: 1,
	}
	e.Cuboid = make([][][]bool, size)
	for x := 0; x < size; x++ {
		e.Cuboid[x] = make([][]bool, size)
		for y := 0; y < size; y++ {
			e.Cuboid[x][y] = make([]bool, depth)
		}
	}
	e.PlaneZShift = make([]float32, depth)

	for _, bd := range AllBlocks {
		if bd.Set <= blockSet {
			e.Blocks = append(e.Blocks, bd)
		}
	}

	e.Current = e.RandomBlock()
	e.adjustBlockZ(&e.Current)
	e.Next = e.RandomBlock()
	return e
}

func (e *Engine) RandomBlock() Block {
	return NewBlockFromDef(e.Blocks[rand.Intn(len(e.Blocks))], e.Size, e.Depth)
}

func (e *Engine) adjustBlockZ(b *Block) {
	for z := 0; z <= b.Range; z++ {
		if e.CanPut(b) {
			return
		}
		b.Pos.Z--
	}
}

func (e *Engine) CanPut(b *Block) bool {
	for x := -b.Range; x <= b.Range; x++ {
		for y := -b.Range; y <= b.Range; y++ {
			for z := -b.Range; z <= b.Range; z++ {
				if b.At(x, y, z) {
					gx, gy, gz := b.Pos.X+x, b.Pos.Y+y, b.Pos.Z+z
					if gx < 0 || gx >= e.Size || gy < 0 || gy >= e.Size || gz < 0 || gz >= e.Depth {
						return false
					}
					if e.Cuboid[gx][gy][gz] {
						return false
					}
				}
			}
		}
	}
	return true
}

// ZPlanePos returns the visual Z position of plane z (with collapse shift).
func (e *Engine) ZPlanePos(z int) float32 {
	return float32(z) + e.PlaneZShift[z]
}

func (e *Engine) Move(dx, dy int) bool {
	if e.IsGameOver || e.IsPaused || e.IsRemoving {
		return false
	}
	if dx > 0 && e.PosShift[0] < 0 {
		return false
	}
	if dx < 0 && e.PosShift[0] > 0 {
		return false
	}
	if dy > 0 && e.PosShift[1] < 0 {
		return false
	}
	if dy < 0 && e.PosShift[1] > 0 {
		return false
	}
	e.Current.Pos.X += dx
	e.Current.Pos.Y += dy
	if !e.CanPut(&e.Current) {
		e.Current.Pos.X -= dx
		e.Current.Pos.Y -= dy
		return false
	}
	if dx != 0 {
		e.PosShift[0] -= float32(dx)
	}
	if dy != 0 {
		e.PosShift[1] -= float32(dy)
	}
	return true
}

func (e *Engine) MoveForward() bool {
	if e.IsGameOver || e.IsPaused || e.IsRemoving {
		return false
	}
	if e.PosShift[2] > 0 {
		return false
	}
	e.Current.Pos.Z--
	if e.CanPut(&e.Current) {
		e.PosShift[2] += 1.0
		return true
	}
	e.Current.Pos.Z++
	e.switchBlocks()
	return false
}

func (e *Engine) tryMove(b *Block) bool {
	saved := b.Pos
	for b.Pos.X-b.Range < 0 {
		b.Pos.X++
		if e.CanPut(b) {
			return true
		}
	}
	b.Pos = saved
	for b.Pos.X+b.Range > e.Size-1 {
		b.Pos.X--
		if e.CanPut(b) {
			return true
		}
	}
	b.Pos = saved
	for b.Pos.Y-b.Range < 0 {
		b.Pos.Y++
		if e.CanPut(b) {
			return true
		}
	}
	b.Pos = saved
	for b.Pos.Y+b.Range > e.Size-1 {
		b.Pos.Y--
		if e.CanPut(b) {
			return true
		}
	}
	b.Pos = saved
	for b.Pos.Z+b.Range > e.Depth-1 {
		b.Pos.Z--
		if e.CanPut(b) {
			return true
		}
	}
	b.Pos = saved
	return false
}

func (e *Engine) tryPut(b *Block) bool {
	if e.CanPut(b) || e.tryMove(b) {
		oldPos := e.Current.Pos
		e.Current = *b
		e.PosShift[0] += float32(oldPos.X - b.Pos.X)
		e.PosShift[1] += float32(oldPos.Y - b.Pos.Y)
		e.PosShift[2] += float32(oldPos.Z - b.Pos.Z)
		return true
	}
	return false
}

func (e *Engine) rotate(rotateFn func(*Block, bool), ccw bool, axis int) bool {
	if e.IsGameOver || e.IsPaused || e.IsRemoving {
		return false
	}
	if e.AngleShift[0] != 0 || e.AngleShift[1] != 0 || e.AngleShift[2] != 0 {
		return false
	}
	tmp := e.Current
	rotateFn(&tmp, ccw)
	if e.tryPut(&tmp) {
		if ccw {
			e.AngleShift[axis] = -90.0
		} else {
			e.AngleShift[axis] = 90.0
		}
		return true
	}
	return false
}

func (e *Engine) RotateXCW() bool  { return e.rotate((*Block).RotateX, false, 0) }
func (e *Engine) RotateXCCW() bool { return e.rotate((*Block).RotateX, true, 0) }
func (e *Engine) RotateYCW() bool  { return e.rotate((*Block).RotateY, false, 1) }
func (e *Engine) RotateYCCW() bool { return e.rotate((*Block).RotateY, true, 1) }
func (e *Engine) RotateZCW() bool  { return e.rotate((*Block).RotateZ, false, 2) }
func (e *Engine) RotateZCCW() bool { return e.rotate((*Block).RotateZ, true, 2) }

func (e *Engine) switchBlocks() {
	cubes := e.Current.CountCubes()
	e.Points += (cubes*3 - 2) * e.Multiplier

	// Save block to cuboid
	for z := -e.Current.Range; z <= e.Current.Range; z++ {
		for y := -e.Current.Range; y <= e.Current.Range; y++ {
			for x := -e.Current.Range; x <= e.Current.Range; x++ {
				if e.Current.At(x, y, z) {
					gx, gy, gz := e.Current.Pos.X+x, e.Current.Pos.Y+y, e.Current.Pos.Z+z
					if gx >= 0 && gx < e.Size && gy >= 0 && gy < e.Size && gz >= 0 && gz < e.Depth {
						e.Cuboid[gx][gy][gz] = true
					}
				}
			}
		}
	}

	e.removeFilledPlanes()

	e.Current = e.Next
	e.Next = e.RandomBlock()
	e.adjustBlockZ(&e.Current)

	e.PosShift = [3]float32{0, 0, 3.0}
	e.AngleShift = [3]float32{}
	e.NeedAnalysis = true

	if !e.CanPut(&e.Current) {
		e.IsGameOver = true
	}
}

func (e *Engine) filledPlane(z int) bool {
	for x := 0; x < e.Size; x++ {
		for y := 0; y < e.Size; y++ {
			if !e.Cuboid[x][y][z] {
				return false
			}
		}
	}
	return true
}

func (e *Engine) removeFilledPlanes() {
	// Detect filled planes
	filled := make([]bool, e.Depth)
	for z := 0; z < e.Depth; z++ {
		filled[z] = e.filledPlane(z)
	}

	// Physically remove planes and shift down
	removed := 0
	for z := 0; z < e.Depth; z++ {
		if filled[z] {
			removed++
		} else if removed > 0 {
			for x := 0; x < e.Size; x++ {
				for y := 0; y < e.Size; y++ {
					e.Cuboid[x][y][z-removed] = e.Cuboid[x][y][z]
				}
			}
		}
	}

	if removed > 0 {
		// Clear top planes
		for z := e.Depth - removed; z < e.Depth; z++ {
			for x := 0; x < e.Size; x++ {
				for y := 0; y < e.Size; y++ {
					e.Cuboid[x][y][z] = false
				}
			}
		}
		e.Points += e.Size * e.Size * e.Size * removed * removed * e.Multiplier
		if e.empty() {
			e.Points += e.Size * e.Size * e.Size * e.Size * e.Multiplier
		}

		// Set up fade animation
		e.IsRemoving = true
		e.FadeAlpha = 1.0
		e.FadingAtZ = nil
		for z := 0; z < e.Depth; z++ {
			if filled[z] {
				e.FadingAtZ = append(e.FadingAtZ, z)
			}
		}

		// Set up plane Z shifts for collapse animation (applied after fade)
		shift := 0
		for z := 0; z < e.Depth; z++ {
			if filled[z] {
				shift++
			} else {
				e.PlaneZShift[z-shift] = float32(shift)
			}
		}
	}
}

func (e *Engine) empty() bool {
	for x := 0; x < e.Size; x++ {
		for y := 0; y < e.Size; y++ {
			for z := 0; z < e.Depth; z++ {
				if e.Cuboid[x][y][z] {
					return false
				}
			}
		}
	}
	return true
}

func (e *Engine) Distance() int {
	dist := 0
	e.Current.Pos.Z--
	for e.CanPut(&e.Current) {
		e.Current.Pos.Z--
		dist++
	}
	e.Current.Pos.Z += dist + 1
	return dist
}

func (e *Engine) IncreaseSpeed() {
	if e.Speed < MaxSpeed {
		e.Speed++
		e.Multiplier = e.Speed + 1
	}
}

func (e *Engine) GetMoveForwardPeriod() float64 {
	if e.Speed == 0 {
		return MoveForwardPeriodMax
	}
	coeff := -1.0 / float64(MaxSpeed) * math.Log(MoveForwardPeriodMax/MoveForwardPeriodMin)
	return MoveForwardPeriodMax * math.Exp(coeff*float64(e.Speed))
}

func decAbs(v *float32, amount float32) {
	if *v > 0 {
		*v -= amount
		if *v < 0 {
			*v = 0
		}
	} else if *v < 0 {
		*v += amount
		if *v > 0 {
			*v = 0
		}
	}
}

func (e *Engine) UpdateAnimations(dt float32) {
	moveSpeed := float32(8.0)
	rotSpeed := float32(540.0)
	forwardSpeed := float32(10.0)
	if e.DemoMode {
		forwardSpeed = 4.0
		moveSpeed = 5.0
		rotSpeed = 360.0
	}

	decAbs(&e.PosShift[0], dt*moveSpeed)
	decAbs(&e.PosShift[1], dt*moveSpeed)
	decAbs(&e.PosShift[2], dt*forwardSpeed)
	decAbs(&e.AngleShift[0], dt*rotSpeed)
	decAbs(&e.AngleShift[1], dt*rotSpeed)
	decAbs(&e.AngleShift[2], dt*rotSpeed)

	// Plane removal animation
	if e.IsRemoving {
		if e.FadeAlpha > 0 {
			// Phase 1: fade out removed planes
			e.FadeAlpha -= dt * 3.0
			if e.FadeAlpha < 0 {
				e.FadeAlpha = 0
			}
		} else {
			// Phase 2: collapse remaining planes downward
			allDone := true
			for z := 0; z < e.Depth; z++ {
				if e.PlaneZShift[z] > 0 {
					e.PlaneZShift[z] -= dt * moveSpeed
					if e.PlaneZShift[z] < 0 {
						e.PlaneZShift[z] = 0
					}
					allDone = false
				}
			}
			if allDone {
				e.IsRemoving = false
				e.FadingAtZ = nil
			}
		}
	}
}
