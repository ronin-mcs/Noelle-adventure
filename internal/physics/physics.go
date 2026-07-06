package physics

import (
	"github.com/ronin-mcs/Noelle-adventure/internal/player"
	"github.com/ronin-mcs/Noelle-adventure/internal/rooms"
)

func Move(p *player.Player, room *rooms.Room) {
	p.OnGround = false

	p.X += p.VX
	if overlapsSolid(p, room) {
		resolveX(p)
	}

	p.Y += p.VY
	if overlapsSolid(p, room) {
		resolveY(p)
	}
}
