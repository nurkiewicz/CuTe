package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const CubeGap = 0.04

// Game states
const (
	StateMenu = iota
	StatePlaying
	StateDemo
)

// Board presets: {size, depth}
var boardPresets = [][2]int{{4, 8}, {5, 10}, {6, 12}, {8, 16}}
var boardNames = []string{"4x4x8", "5x5x10", "6x6x12", "8x8x16"}
var diffNames = []string{"Easy", "Medium", "Hard"}

// Camera for orbiting around the cuboid
type Camera struct {
	angleX, angleY float32
	distance       float32
	targetX, targetY, targetZ float32
}

func newCamera(gameSize, gameDepth int) *Camera {
	return &Camera{
		distance: float32(gameSize) + 10,
		targetX:  float32(gameSize) / 2.0,
		targetY:  float32(gameSize) / 2.0,
		targetZ:  float32(gameDepth) / 2.0,
	}
}

func (c *Camera) reset(gameSize, gameDepth int) {
	c.angleX = 0
	c.angleY = 0
	c.distance = float32(gameSize) + 10
}

func (c *Camera) toRaylib() rl.Camera3D {
	angX := float64(c.angleX) * math.Pi / 180.0
	angY := float64(c.angleY) * math.Pi / 180.0
	dist := float64(c.distance)
	return rl.Camera3D{
		Position: rl.Vector3{
			X: c.targetX + float32(dist*math.Cos(angX)*math.Sin(angY)),
			Y: c.targetY + float32(dist*math.Sin(angX)),
			Z: c.targetZ + float32(dist*math.Cos(angX)*math.Cos(angY)),
		},
		Target:     rl.Vector3{X: c.targetX, Y: c.targetY, Z: c.targetZ},
		Up:         rl.Vector3{Y: 1},
		Fovy:       45,
		Projection: rl.CameraPerspective,
	}
}

// Cube model with bevel texture
var cubeModel rl.Model
var cubeTexture rl.Texture2D

func initCubeModel() {
	size := 64
	img := rl.GenImageColor(size, size, rl.White)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			d := x
			if size-1-x < d { d = size - 1 - x }
			if y < d { d = y }
			if size-1-y < d { d = size - 1 - y }
			var v uint8
			switch {
			case d < 2:  v = 20
			case d < 5:  v = 70
			case d < 8:  v = 130
			case d < 12: v = 190
			default:     v = 240
			}
			rl.ImageDrawPixel(img, int32(x), int32(y), rl.NewColor(v, v, v, 255))
		}
	}
	cubeTexture = rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	mesh := rl.GenMeshCube(1.0, 1.0, 1.0)
	cubeModel = rl.LoadModelFromMesh(mesh)
	rl.SetMaterialTexture(cubeModel.Materials, rl.MapDiffuse, cubeTexture)
}

func darken(c rl.Color, amount uint8) rl.Color {
	r, g, b := max(int(c.R)-int(amount), 0), max(int(c.G)-int(amount), 0), max(int(c.B)-int(amount), 0)
	return rl.NewColor(uint8(r), uint8(g), uint8(b), c.A)
}

func drawTexturedCube(pos rl.Vector3, size float32, color rl.Color) {
	rl.DrawModelEx(cubeModel, pos, rl.Vector3{}, 0,
		rl.Vector3{X: size, Y: size, Z: size}, color)
	rl.DrawCubeWires(pos, size, size, size, darken(color, 120))
}

// cubeColor returns HSV color for a given Z position (float for gradual change).
func cubeColor(z float32) rl.Color {
	hue := float32(math.Mod(float64(z)*60.0, 360.0))
	if hue < 0 { hue += 360 }
	return rl.ColorFromHSV(hue, 1.0, 1.0)
}

func cubeColorAlpha(z float32, alpha uint8) rl.Color {
	c := cubeColor(z)
	c.A = alpha
	return c
}

// ============ Drawing functions ============

func drawCuboidFrame(e *Engine) {
	s, d := float32(e.Size), float32(e.Depth)
	c := rl.NewColor(50, 50, 80, 255)
	gc := rl.NewColor(35, 35, 55, 255)

	edges := [][2]rl.Vector3{
		{{0, 0, 0}, {s, 0, 0}}, {{s, 0, 0}, {s, 0, d}}, {{s, 0, d}, {0, 0, d}}, {{0, 0, d}, {0, 0, 0}},
		{{0, s, 0}, {s, s, 0}}, {{s, s, 0}, {s, s, d}}, {{s, s, d}, {0, s, d}}, {{0, s, d}, {0, s, 0}},
		{{0, 0, 0}, {0, s, 0}}, {{s, 0, 0}, {s, s, 0}}, {{s, 0, d}, {s, s, d}}, {{0, 0, d}, {0, s, d}},
	}
	for _, e := range edges {
		rl.DrawLine3D(e[0], e[1], c)
	}
	for i := float32(1); i < s; i++ {
		rl.DrawLine3D(rl.Vector3{i, 0, 0}, rl.Vector3{i, s, 0}, gc)
		rl.DrawLine3D(rl.Vector3{0, i, 0}, rl.Vector3{s, i, 0}, gc)
		rl.DrawLine3D(rl.Vector3{i, 0, 0}, rl.Vector3{i, 0, d}, gc)
		rl.DrawLine3D(rl.Vector3{0, i, 0}, rl.Vector3{0, i, d}, gc)
	}
	for i := float32(1); i < d; i++ {
		rl.DrawLine3D(rl.Vector3{0, 0, i}, rl.Vector3{s, 0, i}, gc)
		rl.DrawLine3D(rl.Vector3{0, 0, i}, rl.Vector3{0, s, i}, gc)
	}
}

func drawCuboid(e *Engine) {
	sz := float32(1.0 - CubeGap)
	for z := 0; z < e.Depth; z++ {
		// Use shifted Z position for gradual color during collapse animation
		zPos := e.ZPlanePos(z)
		for y := 0; y < e.Size; y++ {
			for x := 0; x < e.Size; x++ {
				if e.Cuboid[x][y][z] {
					pos := rl.Vector3{X: float32(x) + 0.5, Y: float32(y) + 0.5, Z: zPos + 0.5}
					drawTexturedCube(pos, sz, cubeColor(zPos))
				}
			}
		}
	}

	// Draw fading planes (filled planes that are being removed)
	if e.IsRemoving && e.FadeAlpha > 0 {
		for _, fz := range e.FadingAtZ {
			alpha := uint8(e.FadeAlpha * 255)
			c := cubeColorAlpha(float32(fz), alpha)
			for y := 0; y < e.Size; y++ {
				for x := 0; x < e.Size; x++ {
					pos := rl.Vector3{X: float32(x) + 0.5, Y: float32(y) + 0.5, Z: float32(fz) + 0.5}
					drawTexturedCube(pos, sz, c)
				}
			}
		}
	}
}

func drawCurrentBlock(e *Engine) {
	b := &e.Current
	bx := float32(b.Pos.X) + 0.5 + e.PosShift[0]
	by := float32(b.Pos.Y) + 0.5 + e.PosShift[1]
	bz := float32(b.Pos.Z) + 0.5 + e.PosShift[2]

	sz := float32(1.0 - CubeGap)
	for z := -b.Range; z <= b.Range; z++ {
		for y := -b.Range; y <= b.Range; y++ {
			for x := -b.Range; x <= b.Range; x++ {
				if b.At(x, y, z) {
					fx, fy, fz := rotatePoint(float32(x), float32(y), float32(z), e.AngleShift)
					pos := rl.Vector3{X: bx + fx, Y: by + fy, Z: bz + fz}
					// Gradual color: use floating-point Z for smooth color transitions
					colorZ := float32(b.Pos.Z+z) + e.PosShift[2]
					c := cubeColorAlpha(colorZ, 200)
					drawTexturedCube(pos, sz, c)
					rl.DrawCubeWires(pos, 1.0, 1.0, 1.0, rl.NewColor(255, 255, 255, 120))
				}
			}
		}
	}

	// Ghost at landing position
	dist := e.Distance()
	if dist > 0 {
		for z := -b.Range; z <= b.Range; z++ {
			for y := -b.Range; y <= b.Range; y++ {
				for x := -b.Range; x <= b.Range; x++ {
					if b.At(x, y, z) {
						pos := rl.Vector3{
							X: float32(b.Pos.X+x) + 0.5,
							Y: float32(b.Pos.Y+y) + 0.5,
							Z: float32(b.Pos.Z+z-dist) + 0.5,
						}
						rl.DrawCubeWires(pos, 1.0, 1.0, 1.0, rl.NewColor(255, 255, 255, 30))
					}
				}
			}
		}
	}
}

func rotatePoint(x, y, z float32, angles [3]float32) (float32, float32, float32) {
	if angles[0] != 0 {
		a := float64(angles[0]) * math.Pi / 180.0
		c, s := float32(math.Cos(a)), float32(math.Sin(a))
		y, z = y*c-z*s, y*s+z*c
	}
	if angles[1] != 0 {
		a := float64(angles[1]) * math.Pi / 180.0
		c, s := float32(math.Cos(a)), float32(math.Sin(a))
		x, z = x*c+z*s, -x*s+z*c
	}
	if angles[2] != 0 {
		a := float64(angles[2]) * math.Pi / 180.0
		c, s := float32(math.Cos(a)), float32(math.Sin(a))
		x, y = x*c-y*s, x*s+y*c
	}
	return x, y, z
}

func drawSidebar(e *Engine, state int) {
	x := int32(rl.GetScreenWidth()) - 210
	rl.DrawRectangle(x-10, 0, 220, int32(rl.GetScreenHeight()), rl.NewColor(15, 15, 30, 200))

	y := int32(20)
	rl.DrawText("CuTe", x, y, 30, rl.NewColor(100, 200, 255, 255))
	rl.DrawText("Cubic Tetris", x, y+32, 14, rl.NewColor(100, 150, 200, 255))
	y += 70

	if state == StateDemo {
		rl.DrawText("DEMO MODE", x, y, 18, rl.NewColor(255, 150, 50, 255))
		y += 28
	}

	rl.DrawText(fmt.Sprintf("Score: %d", e.Points), x, y, 18, rl.Yellow)
	y += 28
	rl.DrawText(fmt.Sprintf("Speed: %d", e.Speed), x, y, 18, rl.Green)
	y += 28
	rl.DrawText(fmt.Sprintf("Board: %dx%dx%d", e.Size, e.Size, e.Depth), x, y, 14, rl.NewColor(150, 180, 200, 255))
	y += 22
	rl.DrawText(fmt.Sprintf("Distance: %d", e.Distance()), x, y, 16, rl.SkyBlue)
	y += 35

	rl.DrawText("Next:", x, y, 18, rl.White)
	y += 25
	drawNextBlockPreview(e, float32(x+10), float32(y))
	y += 100

	rl.DrawText("Controls:", x, y, 16, rl.NewColor(150, 150, 180, 255))
	y += 20
	controls := [][2]string{
		{"Arrows", "Move"}, {"Space", "Drop"}, {"Q/A", "Rot X"},
		{"W/S", "Rot Y"}, {"E/D", "Rot Z"}, {"R.Mouse", "Camera"},
		{"Ctrl+Arr", "Camera"}, {"Scroll", "Zoom"}, {"Tab", "Reset cam"},
		{"F11", "Fullscreen"}, {"Esc", "Pause"},
	}
	for _, c := range controls {
		rl.DrawText(c[0], x, y, 11, rl.NewColor(200, 200, 100, 255))
		rl.DrawText(c[1], x+75, y, 11, rl.NewColor(150, 150, 150, 255))
		y += 15
	}
}

func drawNextBlockPreview(e *Engine, ox, oy float32) {
	b := &e.Next
	scale := float32(15.0)
	for z := -b.Range; z <= b.Range; z++ {
		for y := b.Range; y >= -b.Range; y-- {
			for x := -b.Range; x <= b.Range; x++ {
				if b.At(x, y, z) {
					sx := ox + float32(x)*scale + float32(z)*scale*0.5
					sy := oy + float32(b.Range-y)*scale - float32(z)*scale*0.3
					c := cubeColor(float32(z + 3))
					rl.DrawRectangle(int32(sx), int32(sy), int32(scale*0.85), int32(scale*0.85), c)
					rl.DrawRectangleLines(int32(sx), int32(sy), int32(scale*0.85), int32(scale*0.85), rl.NewColor(255, 255, 255, 80))
				}
			}
		}
	}
}

func drawPauseOverlay() {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	rl.DrawRectangle(0, 0, w, h, rl.NewColor(0, 0, 0, 150))
	t := "PAUSED"
	rl.DrawText(t, (w-rl.MeasureText(t, 50))/2, h/2-40, 50, rl.White)
	s := "ESC resume | ENTER menu"
	rl.DrawText(s, (w-rl.MeasureText(s, 20))/2, h/2+20, 20, rl.Gray)
}

func drawGameOverOverlay(e *Engine) {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	rl.DrawRectangle(0, 0, w, h, rl.NewColor(0, 0, 0, 180))
	t := "GAME OVER"
	rl.DrawText(t, (w-rl.MeasureText(t, 50))/2, h/2-50, 50, rl.Red)
	s := fmt.Sprintf("Score: %d", e.Points)
	rl.DrawText(s, (w-rl.MeasureText(s, 24))/2, h/2+10, 24, rl.Yellow)
	s2 := "ENTER to return to menu"
	rl.DrawText(s2, (w-rl.MeasureText(s2, 20))/2, h/2+50, 20, rl.Gray)
}

// ============ Main Menu ============

type MenuState struct {
	index      int
	difficulty int // 0=easy, 1=medium, 2=hard
	boardSize  int // index into boardPresets
	angle      float32
}

func drawMainMenu(m *MenuState) {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())

	rl.BeginDrawing()
	rl.ClearBackground(rl.NewColor(8, 8, 18, 255))

	cam := rl.Camera3D{
		Position: rl.Vector3{X: 0, Y: 0, Z: 8}, Target: rl.Vector3{},
		Up: rl.Vector3{Y: 1}, Fovy: 45, Projection: rl.CameraPerspective,
	}
	rl.BeginMode3D(cam)
	m.angle += rl.GetFrameTime() * 30.0
	for i := 0; i < 5; i++ {
		rad := float64(m.angle+float32(i)*72.0) * math.Pi / 180.0
		drawTexturedCube(rl.Vector3{
			X: float32(math.Cos(rad)) * 3.0,
			Y: float32(math.Sin(rad*0.7)) * 1.5,
			Z: float32(math.Sin(rad)) * 3.0,
		}, 0.6, cubeColor(float32(i)*2.0))
	}
	rl.EndMode3D()

	// Title
	t := "CuTe"
	rl.DrawText(t, (w-rl.MeasureText(t, 80))/2, h/4-60, 80, rl.NewColor(80, 180, 255, 255))
	s := "Cubic Tetris"
	rl.DrawText(s, (w-rl.MeasureText(s, 24))/2, h/4+30, 24, rl.NewColor(80, 140, 200, 200))

	// Menu items
	items := []string{
		"New Game",
		"Demo Mode",
		fmt.Sprintf("Blocks:  < %s >", diffNames[m.difficulty]),
		fmt.Sprintf("Board:   < %s >", boardNames[m.boardSize]),
		"Quit",
	}
	startY := h/2 - 10
	for i, item := range items {
		iw := rl.MeasureText(item, 26)
		ix := (w - iw) / 2
		iy := startY + int32(i)*42
		if i == m.index {
			rl.DrawRectangle(ix-20, iy-5, iw+40, 36, rl.NewColor(40, 60, 100, 200))
			rl.DrawText(item, ix, iy, 26, rl.Yellow)
			rl.DrawText(">", ix-25, iy, 26, rl.Yellow)
		} else {
			rl.DrawText(item, ix, iy, 26, rl.NewColor(150, 150, 180, 255))
		}
	}

	foot := "Up/Down select, Left/Right adjust, Enter confirm"
	rl.DrawText(foot, (w-rl.MeasureText(foot, 14))/2, h-35, 14, rl.NewColor(100, 100, 120, 200))
	rl.EndDrawing()
}

// ============ Input ============

func handlePlayInput(e *Engine, cam *Camera) {
	if !rl.IsKeyDown(rl.KeyLeftControl) && !rl.IsKeyDown(rl.KeyRightControl) {
		if rl.IsKeyPressed(rl.KeyLeft) { e.Move(-1, 0) }
		if rl.IsKeyPressed(rl.KeyRight) { e.Move(1, 0) }
		if rl.IsKeyPressed(rl.KeyUp) { e.Move(0, 1) }
		if rl.IsKeyPressed(rl.KeyDown) { e.Move(0, -1) }
	}
	if rl.IsKeyPressed(rl.KeySpace) { e.MoveForward() }
	if rl.IsKeyPressed(rl.KeyQ) { e.RotateXCW() }
	if rl.IsKeyPressed(rl.KeyA) { e.RotateXCCW() }
	if rl.IsKeyPressed(rl.KeyW) { e.RotateYCW() }
	if rl.IsKeyPressed(rl.KeyS) { e.RotateYCCW() }
	if rl.IsKeyPressed(rl.KeyE) { e.RotateZCW() }
	if rl.IsKeyPressed(rl.KeyD) { e.RotateZCCW() }
	handleCameraInput(cam, e.Size, e.Depth)
}

func handleCameraInput(cam *Camera, gameSize, gameDepth int) {
	if rl.IsMouseButtonDown(rl.MouseButtonRight) {
		d := rl.GetMouseDelta()
		cam.angleY -= d.X * 0.3
		cam.angleX += d.Y * 0.3
	}
	if rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) {
		sp := float32(90.0) * rl.GetFrameTime()
		if rl.IsKeyDown(rl.KeyUp) { cam.angleX += sp }
		if rl.IsKeyDown(rl.KeyDown) { cam.angleX -= sp }
		if rl.IsKeyDown(rl.KeyLeft) { cam.angleY += sp }
		if rl.IsKeyDown(rl.KeyRight) { cam.angleY -= sp }
	}
	if cam.angleX > 89 { cam.angleX = 89 }
	if cam.angleX < -89 { cam.angleX = -89 }
	if w := rl.GetMouseWheelMove(); w != 0 {
		cam.distance -= w * 2.0
		if cam.distance < 5 { cam.distance = 5 }
		if cam.distance > 60 { cam.distance = 60 }
	}
	if rl.IsKeyPressed(rl.KeyTab) { cam.reset(gameSize, gameDepth) }
}

// ============ Main ============

func main() {
	rand.Seed(time.Now().UnixNano())
	screenshotMode := len(os.Args) > 1 && os.Args[1] == "--screenshot"

	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagWindowHighdpi | rl.FlagMsaa4xHint)
	rl.InitWindow(1000, 700, "CuTe - Cubic Tetris (Go/Raylib)")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)
	rl.SetExitKey(0)
	initCubeModel()

	gameState := StateMenu
	menu := &MenuState{boardSize: 2, difficulty: 0} // default: 6x6x12, Easy

	var engine *Engine
	var cam *Camera
	var analyzer *Analyzer

	forwardTimer := time.Now()
	speedTimer := time.Now()
	frameCount := 0
	demoCamTimer := time.Now()
	demoCamTargetX, demoCamTargetY := float32(0), float32(0)

	startGame := func(demo bool) {
		bp := boardPresets[menu.boardSize]
		engine = NewEngine(bp[0], bp[1], menu.difficulty)
		engine.DemoMode = demo
		cam = newCamera(bp[0], bp[1])
		forwardTimer = time.Now()
		speedTimer = time.Now()
		if demo {
			analyzer = NewAnalyzer(engine)
			analyzer.FindBestPosition()
			demoCamTimer = time.Now()
			gameState = StateDemo
		} else {
			gameState = StatePlaying
		}
	}

	if screenshotMode {
		menu.boardSize = 2
		menu.difficulty = 0
		startGame(true)
		cam.angleX = 25
		cam.angleY = 20
	}

	for !rl.WindowShouldClose() {
		if rl.IsKeyPressed(rl.KeyF11) {
			rl.ToggleBorderlessWindowed()
		}

		switch gameState {
		case StateMenu:
			numItems := 5
			if rl.IsKeyPressed(rl.KeyUp) { menu.index = (menu.index - 1 + numItems) % numItems }
			if rl.IsKeyPressed(rl.KeyDown) { menu.index = (menu.index + 1) % numItems }

			// Left/Right adjust settings
			if menu.index == 2 { // Difficulty
				if rl.IsKeyPressed(rl.KeyLeft) { menu.difficulty = (menu.difficulty - 1 + 3) % 3 }
				if rl.IsKeyPressed(rl.KeyRight) { menu.difficulty = (menu.difficulty + 1) % 3 }
			}
			if menu.index == 3 { // Board size
				if rl.IsKeyPressed(rl.KeyLeft) { menu.boardSize = (menu.boardSize - 1 + len(boardPresets)) % len(boardPresets) }
				if rl.IsKeyPressed(rl.KeyRight) { menu.boardSize = (menu.boardSize + 1) % len(boardPresets) }
			}

			if rl.IsKeyPressed(rl.KeyEnter) {
				switch menu.index {
				case 0: startGame(false)
				case 1: startGame(true)
				case 4: return
				}
			}
			drawMainMenu(menu)

		case StatePlaying:
			dt := rl.GetFrameTime()
			if !engine.IsPaused && !engine.IsGameOver {
				handlePlayInput(engine, cam)
				if rl.IsKeyPressed(rl.KeyEscape) { engine.IsPaused = true }
				elapsed := time.Since(forwardTimer).Seconds()
				if elapsed >= engine.GetMoveForwardPeriod() {
					engine.MoveForward()
					forwardTimer = time.Now()
				}
				if time.Since(speedTimer).Seconds() >= SpeedChangePeriod {
					engine.IncreaseSpeed()
					speedTimer = time.Now()
				}
			} else {
				if engine.IsPaused && !engine.IsGameOver {
					if rl.IsKeyPressed(rl.KeyEscape) { engine.IsPaused = false }
					if rl.IsKeyPressed(rl.KeyEnter) { gameState = StateMenu }
				}
				if engine.IsGameOver && rl.IsKeyPressed(rl.KeyEnter) { gameState = StateMenu }
			}
			engine.UpdateAnimations(dt)
			drawGameScene(engine, cam, StatePlaying)

		case StateDemo:
			dt := rl.GetFrameTime()
			if rl.IsKeyPressed(rl.KeyEscape) { gameState = StateMenu; continue }

			if !engine.IsGameOver {
				switch analyzer.state {
				case AIIdle:
					engine.MoveForward()
					if engine.IsGameOver {
						bp := boardPresets[menu.boardSize]
						engine = NewEngine(bp[0], bp[1], menu.difficulty)
						engine.DemoMode = true
						cam = newCamera(bp[0], bp[1])
						analyzer = NewAnalyzer(engine)
						analyzer.FindBestPosition()
						forwardTimer = time.Now()
					}
				case AITransforming:
					noAnim := engine.AngleShift == [3]float32{} && engine.PosShift[0] == 0 && engine.PosShift[1] == 0
					if noAnim { analyzer.TransformStep() }
				}
				if engine.NeedAnalysis {
					analyzer.FindBestPosition()
					engine.NeedAnalysis = false
				}
				if time.Since(forwardTimer).Seconds() >= engine.GetMoveForwardPeriod() && analyzer.state == AIIdle {
					engine.MoveForward()
					forwardTimer = time.Now()
				}
				// Auto camera orbit
				if time.Since(demoCamTimer).Seconds() > 4.0 {
					demoCamTimer = time.Now()
					demoCamTargetX = (rand.Float32() - 0.5) * 40
					demoCamTargetY = (rand.Float32() - 0.5) * 60
				}
				cam.angleX += (demoCamTargetX - cam.angleX) * dt * 0.8
				cam.angleY += (demoCamTargetY - cam.angleY) * dt * 0.8
			} else {
				bp := boardPresets[menu.boardSize]
				engine = NewEngine(bp[0], bp[1], menu.difficulty)
				engine.DemoMode = true
				cam = newCamera(bp[0], bp[1])
				analyzer = NewAnalyzer(engine)
				analyzer.FindBestPosition()
				forwardTimer = time.Now()
			}

			engine.UpdateAnimations(dt)
			handleCameraInput(cam, engine.Size, engine.Depth)
			drawGameScene(engine, cam, StateDemo)

			if screenshotMode {
				frameCount++
				if frameCount >= 600 {
					rl.TakeScreenshot("cute-screenshot.png")
					return
				}
			}
		}
	}
}

func drawGameScene(engine *Engine, cam *Camera, state int) {
	rl.BeginDrawing()
	rl.ClearBackground(rl.NewColor(8, 8, 18, 255))

	rl.BeginMode3D(cam.toRaylib())
	drawCuboidFrame(engine)
	drawCuboid(engine)
	if !engine.IsGameOver {
		drawCurrentBlock(engine)
	}
	rl.EndMode3D()

	drawSidebar(engine, state)
	if engine.IsPaused && !engine.IsGameOver { drawPauseOverlay() }
	if engine.IsGameOver { drawGameOverOverlay(engine) }
	if state == StateDemo {
		rl.DrawText("Press ESC to return to menu", 10, int32(rl.GetScreenHeight())-30, 16, rl.NewColor(150, 150, 150, 200))
	}
	rl.DrawFPS(10, 10)
	rl.EndDrawing()
}
