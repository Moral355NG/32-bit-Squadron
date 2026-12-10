// Copyright (C) 2026 Moral355NG
// GPL-3.0-or-later

// 32-bit-Squadron is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

// 32-bit-Squadron is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// See <https://www.gnu.org/licenses/> for more details.

package main

import (
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	baseWidth    int     = 1280
	baseHeight   int     = 720
	spriteWidth  float64 = 64
	spriteHeight float64 = 64
	velocity     float64 = 10
	frameCount   int     = 2
	mainMenu     int     = iota
	gameWorld
	gameOver
)

var (
	scene          int
	points         int
	windowWidth    int
	windowHeight   int
	animationIndex int
	biome          int
	bgColour       color.RGBA
	icon           *ebiten.Image
	player         *ebiten.Image
	enemies        *ebiten.Image
	trees          *ebiten.Image
	p              *Player
	e              *Enemy
	obj            *Object
	g              *Game
	op             *ebiten.DrawImageOptions
)

func init() {
	var err error
	// define window size
	windowWidth, windowHeight = 1280, 720
	windowWidth = windowWidth * baseHeight / windowHeight
	// load images
	icon, _, err = ebitenutil.NewImageFromFile("assets/base.png")
	player, _, err = ebitenutil.NewImageFromFile("assets/sprites/player.png")
	enemies, _, err = ebitenutil.NewImageFromFile("assets/sprites/enemies.png")
	trees, _, err = ebitenutil.NewImageFromFile("assets/sprites/trees.png")
	if err != nil {
		log.Fatal(err)
	}
}

type Game struct {
	tick        int
	objects     Objects
	enemies     Enemies
	initialised bool
}

func collide(a image.Rectangle, b image.Rectangle) bool {
	return a.Min.X < b.Max.X &&
		a.Max.X > b.Min.X &&
		a.Min.Y < b.Max.Y &&
		a.Max.Y > b.Min.Y
}

func (g *Game) Init() {
	defer func() {
		g.initialised = true
	}()

	op = &ebiten.DrawImageOptions{}
	scene = mainMenu
	biome = rand.Intn(3)
	switch biome {
	case 0:
		bgColour = color.RGBA{8, 54, 0, 255}
	case 1:
		bgColour = color.RGBA{218, 218, 218, 255}
	case 2:
		bgColour = color.RGBA{189, 167, 101, 255}
	}

	// initialise world
	obj = &Object{}
	g.objects.objects = make([]*Object, 2048)
	g.objects.count = 256 * windowWidth / baseWidth
	for i := range g.objects.objects {
		x := float64(rand.Intn(1280))
		y := float64(rand.Intn(windowHeight)*3) - float64(windowHeight)
		state := rand.Intn(4)
		width := 64.0
		height := 64.0
		vel := 7.0
		g.objects.objects[i] = &Object{
			x:      x,
			y:      y,
			width:  width,
			height: height,
			state:  state,
			vel:    vel,
		}
	}

	// initialise enemies
	e = &Enemy{}
	g.enemies.enemies = make([]*Enemy, 2048)
	g.enemies.count = 12 * windowWidth / baseWidth
	for i := range g.enemies.enemies {
		x := float64(rand.Intn(1280))
		y := -float64(windowHeight) - float64(rand.Intn(windowHeight))
		state := rand.Intn(5)
		width := 64.0
		height := 64.0
		var vel float64
		switch state {
		case 1:
			vel = 11
		case 3:
			vel = 16
		case 4:
			vel = 12
		default:
			vel = 10
		}
		g.enemies.enemies[i] = &Enemy{
			x:      x,
			y:      y,
			width:  width,
			height: height,
			state:  state,
			vel:    vel,
		}
	}

	// initialise player
	p = &Player{}
	p.x = float64(windowWidth) / 2
	p.y = float64(windowHeight)
	p.width = 64
	p.height = 64
	p.vel = 10
}

func (g *Game) start() bool {
	if scene != gameWorld && inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		return true
	}
	return false
}

func (g *Game) Update() error {
	if !g.initialised {
		g.Init()
	}
	g.tick++
	animationIndex = (g.tick / 5) % frameCount
	windowWidth, windowHeight = ebiten.WindowSize()
	windowWidth = windowWidth * baseHeight / windowHeight
	g.objects.count = 256 * windowWidth / baseWidth
	g.objects.Update()
	g.enemies.count = 12 * windowWidth / baseWidth
	g.enemies.Update()
	p.Update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch scene {
	case mainMenu:
		screen.Fill(color.RGBA{0, 0, 0, 255})
		ebitenutil.DebugPrint(screen, "32-bit Squadron v1.1.0-alpha.1 - Start Menu (Press Space to Start) - Needs Proper UI")
	case gameWorld:
		screen.Fill(bgColour)

		for i := range g.objects.count {
			obj := g.objects.objects[i]
			op.GeoM.Reset()
			op.GeoM.Translate(-obj.width/2, -obj.height)
			op.GeoM.Scale(1, 1)
			op.GeoM.Translate(obj.x, obj.y)
			screen.DrawImage(trees.SubImage(image.Rect(obj.sheetX, obj.sheetY, obj.sheetX+int(spriteWidth), obj.sheetY+int(spriteHeight))).(*ebiten.Image), op)
		}

		// draw enemies
		for i := range g.enemies.count {
			e := g.enemies.enemies[i]
			op.GeoM.Reset()
			op.GeoM.Translate(-e.width/2, -e.height)
			op.GeoM.Scale(1, 1)
			op.GeoM.Translate(e.x, e.y)
			screen.DrawImage(enemies.SubImage(image.Rect(e.sheetX, e.sheetY, e.sheetX+int(spriteWidth), e.sheetY+int(spriteHeight))).(*ebiten.Image), op)
		}

		// draw player
		op.GeoM.Reset()
		op.GeoM.Translate(-p.width/2, -p.height)
		op.GeoM.Scale(1, 1)
		op.GeoM.Translate(p.x, p.y)
		screen.DrawImage(player.SubImage(image.Rect(p.sheetX, p.sheetY, p.sheetX+int(spriteWidth), p.sheetY+int(spriteHeight))).(*ebiten.Image), op)
		ebitenutil.DebugPrint(screen, "32-bit Squadron v1.1.0-alpha.1 - In Game - "+fmt.Sprintf("Points: %d", points))
	case gameOver:
		screen.Fill(color.RGBA{0, 0, 0, 255})
		ebitenutil.DebugPrint(screen, "32-bit Squadron v1.1.0-alpha.1 - Game Over (Press Space to Restart) - "+fmt.Sprintf("Points: %d", points))
	default:
		scene = mainMenu
	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return windowWidth, baseHeight
}

func main() {
	ebiten.SetWindowSize(windowWidth, windowHeight)
	ebiten.SetWindowTitle("32-bit Squadron")
	ebiten.SetWindowIcon([]image.Image{icon})
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	// main game loop
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
