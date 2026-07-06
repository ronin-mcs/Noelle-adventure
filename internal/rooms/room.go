package rooms

const TileSize = 16

type Tile int

const (
	TileEmpty Tile = iota
	TileSolid
)

type Room struct {
	Tiles [][]Tile
}

func NewRoom(width, height int) *Room {
	room := &Room{
		Tiles: make([][]Tile, height),
	}
	for y := 0; y < height; y++ {
		room.Tiles[y] = make([]Tile, width)
		for x := 0; x < width; x++ {
			room.Tiles[y][x] = TileEmpty
			if y >= height-2 {
				room.Tiles[y][x] = TileSolid
			}
		}
	}
	return room
}

func (r *Room) Width() int {
	if len(r.Tiles) == 0 {
		return 0
	}

	return len(r.Tiles[0])
}

func (r *Room) Height() int {
	return len(r.Tiles)
}

func (r *Room) SolidAt(tileX, tileY int) bool {
	if tileY < 0 || tileY >= len(r.Tiles) {
		return true
	}
	if tileX < 0 || tileX >= len(r.Tiles[tileY]) {
		return true
	}

	return r.Tiles[tileY][tileX] == TileSolid
}
