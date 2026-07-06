package player

const (
	DefaultAcceleration = 0.35
	DefaultFriction     = 0.28
	DefaultGravity      = 0.35
	DefaultMaxSpeedX    = 2.0
	DefaultMaxFallSpeed = 6.0
	DefaultJumpSpeed    = 5.5
)

type Input struct {
	Left, Right bool
	Up, Down    bool
}

type Player struct {
	X, Y   float64
	VX, VY float64
	W, H   float64

	OnGround bool
}

func (p *Player) ApplyInput(input Input) {
	if input.Left {
		p.VX -= DefaultAcceleration
	}
	if input.Right {
		p.VX += DefaultAcceleration
	}

	if !input.Left && !input.Right {
		p.applyFriction()
	}

	p.VX = clamp(p.VX, -DefaultMaxSpeedX, DefaultMaxSpeedX)

	if input.Up && p.OnGround {
		p.VY = -DefaultJumpSpeed
		p.OnGround = false
	}
}

func (p *Player) ApplyGravity() {
	p.VY += DefaultGravity
	p.VY = clamp(p.VY, -DefaultJumpSpeed, DefaultMaxFallSpeed)
}

func (p *Player) applyFriction() {
	if p.VX > 0 {
		p.VX -= DefaultFriction
		if p.VX < 0 {
			p.VX = 0
		}
	} else if p.VX < 0 {
		p.VX += DefaultFriction
		if p.VX > 0 {
			p.VX = 0
		}
	}
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}

	return value
}
