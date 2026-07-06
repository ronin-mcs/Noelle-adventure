package main

import (
	"math"

	"github.com/ronin-mcs/Noelle-adventure/internal/player"
	"github.com/ronin-mcs/Noelle-adventure/internal/rooms"
)

type camera struct {
	TileX, TileY int
}

func newCamera(p player.Player, room *rooms.Room) camera {
	viewWidth := ScreenWidth / rooms.TileSize
	viewHeight := ScreenHeight / rooms.TileSize
	playerTileX := int(math.Floor((p.X + p.W/2) / rooms.TileSize))
	playerTileY := int(math.Floor((p.Y + p.H/2) / rooms.TileSize))

	return camera{
		TileX: clampInt(playerTileX-viewWidth/2, 0, maxInt(0, room.Width()-viewWidth)),
		TileY: clampInt(playerTileY-viewHeight/2, 0, maxInt(0, room.Height()-viewHeight)),
	}
}

func clampInt(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}

	return value
}

func minInt(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}

	return b
}
