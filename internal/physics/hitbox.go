package physics

import (
	"math"

	"github.com/ronin-mcs/Noelle-adventure/internal/player"
	"github.com/ronin-mcs/Noelle-adventure/internal/rooms"
)

func overlapsSolid(p *player.Player, room *rooms.Room) bool {
	left := int(math.Floor(p.X / rooms.TileSize))
	right := int(math.Floor((p.X + p.W - 1) / rooms.TileSize))
	top := int(math.Floor(p.Y / rooms.TileSize))
	bottom := int(math.Floor((p.Y + p.H - 1) / rooms.TileSize))

	for tileY := top; tileY <= bottom; tileY++ {
		for tileX := left; tileX <= right; tileX++ {
			if room.SolidAt(tileX, tileY) {
				return true
			}
		}
	}

	return false
}

func resolveX(p *player.Player) {
	if p.VX > 0 {
		rightTile := int(math.Floor((p.X + p.W - 1) / rooms.TileSize))
		p.X = float64(rightTile*rooms.TileSize) - p.W
	} else if p.VX < 0 {
		leftTile := int(math.Floor(p.X / rooms.TileSize))
		p.X = float64((leftTile + 1) * rooms.TileSize)
	}

	p.VX = 0
}

func resolveY(p *player.Player) {
	if p.VY > 0 {
		bottomTile := int(math.Floor((p.Y + p.H - 1) / rooms.TileSize))
		p.Y = float64(bottomTile*rooms.TileSize) - p.H
		p.OnGround = true
	} else if p.VY < 0 {
		topTile := int(math.Floor(p.Y / rooms.TileSize))
		p.Y = float64((topTile + 1) * rooms.TileSize)
	}

	p.VY = 0
}
