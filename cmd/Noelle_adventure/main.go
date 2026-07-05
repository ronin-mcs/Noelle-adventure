package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/ronin-mcs/Noelle-adventure/internal/physics"
	"github.com/ronin-mcs/Noelle-adventure/internal/player"
	"github.com/ronin-mcs/Noelle-adventure/internal/rooms"
)

const (
	ScreenWidth  = 320
	ScreenHeight = 240
	WindowScale  = 2
)

type heldKeys struct {
	W, A, S, D int
}

type Game struct {
	player player.Player
	room   rooms.Room
	keys   heldKeys
}

func (g *Game) Update() error {
	g.updateHeldKeys()

	g.player.ApplyInput(player.Input{
		Left:  g.keys.A > 0,
		Right: g.keys.D > 0,
		Up:    g.keys.W == 1,
		Down:  g.keys.S > 0,
	})
	g.player.ApplyGravity()
	physics.Move(&g.player, &g.room)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 18, G: 18, B: 24, A: 255})
	drawRoom(screen, &g.room)
	ebitenutil.DrawRect(screen, g.player.X, g.player.Y, g.player.W, g.player.H, color.RGBA{R: 220, G: 70, B: 95, A: 255})
	ebitenutil.DebugPrint(screen, "A/D: move  W: jump")
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) updateHeldKeys() {
	g.keys.W = updateHeldKey(g.keys.W, ebiten.IsKeyPressed(ebiten.KeyW))
	g.keys.A = updateHeldKey(g.keys.A, ebiten.IsKeyPressed(ebiten.KeyA))
	g.keys.S = updateHeldKey(g.keys.S, ebiten.IsKeyPressed(ebiten.KeyS))
	g.keys.D = updateHeldKey(g.keys.D, ebiten.IsKeyPressed(ebiten.KeyD))
}

func updateHeldKey(current int, pressed bool) int {
	if !pressed {
		return 0
	}

	return current + 1
}

func drawRoom(screen *ebiten.Image, room *rooms.Room) {
	for tileY, row := range room.Tiles {
		for tileX, tile := range row {
			if tile != rooms.TileSolid {
				continue
			}

			ebitenutil.DrawRect(
				screen,
				float64(tileX*rooms.TileSize),
				float64(tileY*rooms.TileSize),
				rooms.TileSize,
				rooms.TileSize,
				color.RGBA{R: 92, G: 96, B: 110, A: 255},
			)
		}
	}
}

func newGame() *Game {
	return &Game{
		player: player.Player{
			X: 32,
			Y: 160,
			W: 12,
			H: 24,
		},
		room: rooms.Room{
			Tiles: [][]rooms.Tile{
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
				{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
				{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			},
		},
	}
}

func main() {
	ebiten.SetWindowSize(ScreenWidth*WindowScale, ScreenHeight*WindowScale)
	ebiten.SetWindowTitle("Noelle Adventure")
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
