package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/ronin-mcs/Noelle-adventure/internal/player"
	"github.com/ronin-mcs/Noelle-adventure/internal/rooms"
)

func drawRoom(screen *ebiten.Image, room *rooms.Room, camera camera) {
	viewWidth := ScreenWidth / rooms.TileSize
	viewHeight := ScreenHeight / rooms.TileSize
	endY := minInt(camera.TileY+viewHeight-1, len(room.Tiles)-1)

	for tileY := camera.TileY; tileY <= endY; tileY++ {
		row := room.Tiles[tileY]
		endX := minInt(camera.TileX+viewWidth-1, len(row)-1)

		for tileX := camera.TileX; tileX <= endX; tileX++ {
			tile := row[tileX]
			if tile != rooms.TileSolid {
				continue
			}
			tileColor := color.RGBA{
				R: uint8(70 + (tileX*17)%90),
				G: uint8(80 + (tileY*23)%90),
				B: uint8(100 + ((tileX+tileY)*11)%80),
				A: 255,
			}

			ebitenutil.DrawRect(
				screen,
				float64((tileX-camera.TileX)*rooms.TileSize),
				float64((tileY-camera.TileY)*rooms.TileSize),
				rooms.TileSize,
				rooms.TileSize,
				tileColor,
			)
		}
	}
}

func drawPlayer(screen *ebiten.Image, p player.Player, camera camera) {
	screenX := p.X - float64(camera.TileX*rooms.TileSize)
	screenY := p.Y - float64(camera.TileY*rooms.TileSize)

	ebitenutil.DrawRect(screen, screenX, screenY, p.W, p.H, color.RGBA{R: 220, G: 70, B: 95, A: 255})
}
