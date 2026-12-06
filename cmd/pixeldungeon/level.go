package main

import (
	"math"
	"math/rand/v2"
)

// Room is a rectangular chamber carved during level generation.
type Room struct {
	X, Y, W, H int
	Kind       string // "normal", "entrance", "exit", "grass", "water", "treasure", "well", "shop", "secret", "boss"
}

func (r Room) Center() Point {
	return Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func (r Room) Overlaps(o Room, pad int) bool {
	return r.X-pad < o.X+o.W && r.X+r.W+pad > o.X &&
		r.Y-pad < o.Y+o.H && r.Y+r.H+pad > o.Y
}

// ShopItem is a piece of merchandise offered by the floor Shopkeeper.
type ShopItem struct {
	Item  Item `json:"item"`
	Price int  `json:"price"`
}

// Level stores all state of one dungeon floor (persistent across stairs).
type Level struct {
	Depth      int            `json:"depth"`
	Width      int            `json:"width"`
	Height     int            `json:"height"`
	Tiles      []Tile         `json:"tiles"`
	Visited    []bool         `json:"visited"`
	Visible    []bool         `json:"visible"`
	Traps      map[int]*Trap  `json:"traps,omitempty"`
	Items      map[int][]Item `json:"items,omitempty"`
	Chests     map[int][]Item `json:"chests,omitempty"`
	Mobs       []*Mob         `json:"mobs,omitempty"`
	Entrance   Point          `json:"entrance"`
	Exit       Point          `json:"exit"`
	Shopkeeper *Point         `json:"shopkeeper,omitempty"`
	ShopStock  []ShopItem     `json:"shop_stock,omitempty"`
	BossDefeat bool           `json:"boss_defeat"`
	BossPhase  int            `json:"boss_phase"`
	SpawnTimer int            `json:"spawn_timer"`
	Region     Region         `json:"region"`
	Feeling    string         `json:"feeling,omitempty"`
	AmuletPos  *Point         `json:"amulet_pos,omitempty"`
}

func (l *Level) Idx(x, y int) int { return y*l.Width + x }

func (l *Level) InBounds(x, y int) bool {
	return x >= 0 && y >= 0 && x < l.Width && y < l.Height
}

func (l *Level) TileAt(x, y int) Tile {
	if !l.InBounds(x, y) {
		return TileWall
	}
	return l.Tiles[l.Idx(x, y)]
}

func (l *Level) SetTile(x, y int, t Tile) {
	if l.InBounds(x, y) {
		l.Tiles[l.Idx(x, y)] = t
	}
}

func (l *Level) MobAt(x, y int) *Mob {
	for _, m := range l.Mobs {
		if m.Alive() && m.Pos.X == x && m.Pos.Y == y {
			return m
		}
	}
	return nil
}

func (l *Level) IsShopkeeperAt(x, y int) bool {
	return l.Shopkeeper != nil && l.Shopkeeper.X == x && l.Shopkeeper.Y == y
}

func (l *Level) DropItem(p Point, it Item) {
	if l.Items == nil {
		l.Items = make(map[int][]Item)
	}
	idx := l.Idx(p.X, p.Y)
	// Stack gold or stackable items of the same kind
	if it.Stackable() {
		for i := range l.Items[idx] {
			if l.Items[idx][i].CanStackWith(it) {
				l.Items[idx][i].Qty += it.Qty
				return
			}
		}
	}
	l.Items[idx] = append(l.Items[idx], it)
}

// GenerateLevel creates a new dungeon level for the given depth (1..26).
func GenerateLevel(depth int, rng *rand.Rand) *Level {
	l := &Level{
		Depth:   depth,
		Width:   MapW,
		Height:  MapH,
		Tiles:   make([]Tile, MapW*MapH),
		Visited: make([]bool, MapW*MapH),
		Visible: make([]bool, MapW*MapH),
		Traps:   make(map[int]*Trap),
		Items:   make(map[int][]Item),
		Chests:  make(map[int][]Item),
		Region:  RegionForDepth(depth),
	}
	for i := range l.Tiles {
		l.Tiles[i] = TileWall
	}

	switch depth {
	case 5:
		l.buildGooBoss(rng)
	case 10:
		l.buildTenguBoss(rng)
	case 15:
		l.buildDM300Boss(rng)
	case 20:
		l.buildDwarfKingBoss(rng)
	case 25:
		l.buildYogBoss(rng)
	case 26:
		l.buildAmuletFloor()
	default:
		l.buildStandardFloor(rng)
	}

	// Decorate random wall tiles for visual richness
	for y := 1; y < l.Height-1; y++ {
		for x := 1; x < l.Width-1; x++ {
			if l.TileAt(x, y) == TileWall && l.TileAt(x, y+1).Passable() && rng.IntN(7) == 0 {
				l.SetTile(x, y, TileWallDeco)
			}
		}
	}

	return l
}

func (l *Level) carveRect(x, y, w, h int, t Tile) {
	for ry := y; ry < y+h; ry++ {
		for rx := x; rx < x+w; rx++ {
			if rx > 0 && ry > 0 && rx < l.Width-1 && ry < l.Height-1 {
				l.SetTile(rx, ry, t)
			}
		}
	}
}

func (l *Level) buildStandardFloor(rng *rand.Rand) {
	var rooms []Room
	targetRooms := 9 + rng.IntN(5)
	for tries := 0; tries < 220 && len(rooms) < targetRooms; tries++ {
		rw := 4 + rng.IntN(5)
		rh := 4 + rng.IntN(4)
		rx := 2 + rng.IntN(l.Width-rw-4)
		ry := 2 + rng.IntN(l.Height-rh-4)
		cand := Room{X: rx, Y: ry, W: rw, H: rh, Kind: "normal"}
		ok := true
		for _, r := range rooms {
			if cand.Overlaps(r, 2) {
				ok = false
				break
			}
		}
		if ok {
			rooms = append(rooms, cand)
		}
	}
	if len(rooms) < 4 {
		// Guaranteed fallback layout
		rooms = []Room{
			{X: 3, Y: 3, W: 6, H: 5, Kind: "normal"},
			{X: 14, Y: 4, W: 7, H: 6, Kind: "normal"},
			{X: 25, Y: 6, W: 6, H: 6, Kind: "normal"},
			{X: 8, Y: 17, W: 7, H: 6, Kind: "normal"},
			{X: 22, Y: 18, W: 7, H: 6, Kind: "normal"},
		}
	}

	// Pick entrance & exit as the farthest pair of rooms
	entIdx, extIdx := 0, len(rooms)-1
	bestD := -1
	for i := range rooms {
		for j := i + 1; j < len(rooms); j++ {
			d := rooms[i].Center().DistManh(rooms[j].Center())
			if d > bestD {
				bestD = d
				entIdx, extIdx = i, j
			}
		}
	}
	rooms[entIdx].Kind = "entrance"
	rooms[extIdx].Kind = "exit"

	// Assign special room flavors
	assignedShop := false
	assignedTreasure := false
	assignedWell := false
	assignedGarden := false
	for i := range rooms {
		if i == entIdx || i == extIdx {
			continue
		}
		if IsShopDepth(l.Depth) && !assignedShop {
			rooms[i].Kind = "shop"
			assignedShop = true
			continue
		}
		if !assignedTreasure && rng.IntN(100) < 55 {
			rooms[i].Kind = "treasure"
			assignedTreasure = true
			continue
		}
		if !assignedWell && rng.IntN(100) < 35 {
			rooms[i].Kind = "well"
			assignedWell = true
			continue
		}
		if !assignedGarden && rng.IntN(100) < 55 {
			rooms[i].Kind = "grass"
			assignedGarden = true
			continue
		}
		if rng.IntN(100) < 35 {
			rooms[i].Kind = "water"
		}
	}

	// Carve all rooms
	for _, r := range rooms {
		floor := TileFloor
		if r.Kind == "shop" || r.Kind == "treasure" || r.Kind == "well" {
			floor = TileFloorSP
		}
		l.carveRect(r.X, r.Y, r.W, r.H, floor)
	}

	// Connect rooms via minimum spanning tree + 2 extra loop corridors
	connected := make([]bool, len(rooms))
	connected[0] = true
	for count := 1; count < len(rooms); count++ {
		bestA, bestB, bestDist := 0, 0, 999999
		for i := range rooms {
			if !connected[i] {
				continue
			}
			for j := range rooms {
				if connected[j] {
					continue
				}
				d := rooms[i].Center().DistManh(rooms[j].Center())
				if d < bestDist {
					bestDist = d
					bestA, bestB = i, j
				}
			}
		}
		connected[bestB] = true
		l.carveCorridor(rooms[bestA].Center(), rooms[bestB].Center(), rng)
	}
	// Add 2 extra loops so floors feel like real Pixel Dungeon (not linear tunnels)
	for k := 0; k < 2 && len(rooms) > 3; k++ {
		a := rng.IntN(len(rooms))
		b := rng.IntN(len(rooms))
		if a != b {
			l.carveCorridor(rooms[a].Center(), rooms[b].Center(), rng)
		}
	}

	// Place doors at room entries
	for _, r := range rooms {
		l.placeDoorsForRoom(r)
	}

	// Apply room interiors
	var keyRoom *Room
	for i := range rooms {
		r := &rooms[i]
		c := r.Center()
		switch r.Kind {
		case "entrance":
			l.Entrance = c
			l.SetTile(c.X, c.Y, TileEntrance)
		case "exit":
			l.Exit = c
			l.SetTile(c.X, c.Y, TileExit)
		case "grass":
			for ry := r.Y; ry < r.Y+r.H; ry++ {
				for rx := r.X; rx < r.X+r.W; rx++ {
					if rng.IntN(100) < 68 {
						l.SetTile(rx, ry, TileHighGrass)
					} else {
						l.SetTile(rx, ry, TileGrass)
					}
				}
			}
		case "water":
			for ry := r.Y + 1; ry < r.Y+r.H-1; ry++ {
				for rx := r.X + 1; rx < r.X+r.W-1; rx++ {
					l.SetTile(rx, ry, TileWater)
				}
			}
		case "well":
			l.SetTile(c.X, c.Y, TileWell)
			if r.W >= 5 {
				l.SetTile(r.X, r.Y, TileStatue)
				l.SetTile(r.X+r.W-1, r.Y, TileStatue)
			}
		case "shop":
			sp := c
			l.Shopkeeper = &sp
			l.ShopStock = generateShopStock(l.Depth, rng)
		case "treasure":
			l.SetTile(c.X, c.Y, TilePedestal)
			loot := []Item{
				GenerateEquipment(l.Depth+1, rng),
				NewGold(35 + l.Depth*12 + rng.IntN(30)),
			}
			l.Chests[l.Idx(c.X, c.Y)] = loot
			// Lock one door if there's only one entrance; otherwise leave chest unlocked or mimic
			doors := l.roomDoors(*r)
			if len(doors) == 1 {
				l.SetTile(doors[0].X, doors[0].Y, TileLockedDoor)
				// Remember to drop an iron key in another normal room
				for j := range rooms {
					if j != i && rooms[j].Kind != "treasure" && rooms[j].Kind != "shop" {
						keyRoom = &rooms[j]
						break
					}
				}
			}
		default:
			// Region-flavored patches of water, grass, or embers
			if l.Region == RegionSewers && rng.IntN(100) < 45 {
				for ry := r.Y; ry < r.Y+r.H; ry++ {
					for rx := r.X; rx < r.X+r.W; rx++ {
						if rng.IntN(100) < 35 {
							l.SetTile(rx, ry, TileWater)
						}
					}
				}
			} else if l.Region == RegionHalls && rng.IntN(100) < 35 {
				l.SetTile(c.X, c.Y, TileEmbers)
			} else if rng.IntN(100) < 18 {
				l.SetTile(c.X, c.Y, TileAlchemy)
			}
		}
	}

	if keyRoom != nil {
		kp := l.randomPassableInRoom(*keyRoom, rng)
		l.DropItem(kp, NewKeyItem(false))
	}

	// Place a few random floor traps (hidden until stepped on or searched!)
	nTraps := 3 + l.Depth/4 + rng.IntN(3)
	for i := 0; i < nTraps; i++ {
		r := rooms[rng.IntN(len(rooms))]
		if r.Kind == "entrance" || r.Kind == "shop" {
			continue
		}
		p := l.randomPassableInRoom(r, rng)
		if p == l.Entrance || p == l.Exit || l.TileAt(p.X, p.Y) == TileWater {
			continue
		}
		l.Traps[l.Idx(p.X, p.Y)] = &Trap{
			Kind:    randomTrapForRegion(l.Region, rng),
			Visible: rng.IntN(3) == 0,
			Active:  true,
		}
	}

	// Scatter guaranteed SPD floor essentials:
	// - 1 Potion of Strength every 2-3 floors (guaranteed on depths 2,4,7,9,12,14,17,19,22,24)
	// - 1 Scroll of Upgrade on most floors (guaranteed on depths 1,3,6,8,11,13,16,18,21,23)
	// - 1 Ration of Food on every floor
	// - Plus random loot (weapons, armor, potions, scrolls, wands, rings, thrown, gold, dewdrops)
	dropInRandomRoom := func(it Item) {
		for tries := 0; tries < 20; tries++ {
			r := rooms[rng.IntN(len(rooms))]
			if r.Kind == "shop" || r.Kind == "treasure" {
				continue
			}
			p := l.randomPassableInRoom(r, rng)
			if p != l.Entrance && p != l.Exit {
				l.DropItem(p, it)
				return
			}
		}
	}

	if isStrengthDepth(l.Depth) {
		dropInRandomRoom(NewPotion(PotionStrength))
	}
	if isUpgradeDepth(l.Depth) {
		dropInRandomRoom(NewScroll(ScrollUpgrade))
	}
	// Food on every standard floor
	if rng.IntN(4) == 0 {
		dropInRandomRoom(NewFood(FoodPasty))
	} else {
		dropInRandomRoom(NewFood(FoodRation))
	}

	// Extra loot piles
	nLoot := 4 + rng.IntN(4)
	for i := 0; i < nLoot; i++ {
		dropInRandomRoom(GenerateRandomLoot(l.Depth, rng))
	}
	// Dewdrops in grass/rooms
	for i := 0; i < 2+rng.IntN(3); i++ {
		dropInRandomRoom(NewDewdrop())
	}
	// Occasional Mimic chest!
	if l.Depth >= 2 && rng.IntN(100) < 28 {
		r := rooms[rng.IntN(len(rooms))]
		if r.Kind != "entrance" && r.Kind != "shop" {
			p := l.randomPassableInRoom(r, rng)
			if p != l.Entrance && p != l.Exit && l.MobAt(p.X, p.Y) == nil {
				m := NewMob(MobMimic, l.Depth, p)
				m.State = AIStateSleep
				l.Mobs = append(l.Mobs, m)
			}
		}
	}

	// Populate monsters (never in entrance or shop room)
	nMobs := 5 + l.Depth/5 + rng.IntN(3)
	for i := 0; i < nMobs; i++ {
		for tries := 0; tries < 25; tries++ {
			r := rooms[rng.IntN(len(rooms))]
			if r.Kind == "entrance" || r.Kind == "shop" {
				continue
			}
			p := l.randomPassableInRoom(r, rng)
			if p == l.Entrance || p == l.Exit || l.MobAt(p.X, p.Y) != nil {
				continue
			}
			kind := PickMobForDepth(l.Depth, rng)
			m := NewMob(kind, l.Depth, p)
			if rng.IntN(3) == 0 {
				m.State = AIStateSleep
			}
			l.Mobs = append(l.Mobs, m)
			break
		}
	}

	// Floor feeling flavor text
	switch {
	case assignedGarden && rng.IntN(2) == 0:
		l.Feeling = "The air is damp and thick with overgrown foliage."
	case assignedShop:
		l.Feeling = "A merchant has set up shop near the stairs."
	case l.Depth == 1:
		l.Feeling = "The dungeon stretches deep beneath you. Find the Amulet of Yendor!"
	}
}

func isStrengthDepth(d int) bool {
	// 2 Potions of Strength per region (10 total -> 20 STR by Demon Halls!)
	switch d {
	case 2, 4, 7, 9, 12, 14, 17, 19, 22, 24:
		return true
	}
	return false
}

func isUpgradeDepth(d int) bool {
	// 3 Scrolls of Upgrade per region (15 total, matching Shattered Pixel Dungeon!)
	switch d {
	case 1, 3, 4, 6, 8, 9, 11, 13, 14, 16, 18, 19, 21, 23, 24:
		return true
	}
	return false
}

func (l *Level) carveCorridor(a, b Point, rng *rand.Rand) {
	x, y := a.X, a.Y
	horizFirst := rng.IntN(2) == 0
	step := func(nx, ny int) {
		if l.TileAt(nx, ny) == TileWall {
			l.SetTile(nx, ny, TileFloor)
		}
	}
	if horizFirst {
		for x != b.X {
			if b.X > x {
				x++
			} else {
				x--
			}
			step(x, y)
		}
		for y != b.Y {
			if b.Y > y {
				y++
			} else {
				y--
			}
			step(x, y)
		}
	} else {
		for y != b.Y {
			if b.Y > y {
				y++
			} else {
				y--
			}
			step(x, y)
		}
		for x != b.X {
			if b.X > x {
				x++
			} else {
				x--
			}
			step(x, y)
		}
	}
}

func (l *Level) placeDoorsForRoom(r Room) {
	tryDoor := func(x, y int, horizWalls bool) {
		if l.TileAt(x, y) != TileFloor {
			return
		}
		if horizWalls {
			if l.TileAt(x-1, y).IsWallLike() && l.TileAt(x+1, y).IsWallLike() &&
				l.TileAt(x, y-1).Passable() && l.TileAt(x, y+1).Passable() &&
				!l.TileAt(x, y-1).IsDoor() && !l.TileAt(x, y+1).IsDoor() {
				l.SetTile(x, y, TileDoor)
			}
		} else {
			if l.TileAt(x, y-1).IsWallLike() && l.TileAt(x, y+1).IsWallLike() &&
				l.TileAt(x-1, y).Passable() && l.TileAt(x+1, y).Passable() &&
				!l.TileAt(x-1, y).IsDoor() && !l.TileAt(x+1, y).IsDoor() {
				l.SetTile(x, y, TileDoor)
			}
		}
	}
	for x := r.X; x < r.X+r.W; x++ {
		tryDoor(x, r.Y-1, true)
		tryDoor(x, r.Y+r.H, true)
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		tryDoor(r.X-1, y, false)
		tryDoor(r.X+r.W, y, false)
	}
}

func (l *Level) roomDoors(r Room) []Point {
	var out []Point
	for x := r.X; x < r.X+r.W; x++ {
		if l.TileAt(x, r.Y-1).IsDoor() {
			out = append(out, Point{x, r.Y - 1})
		}
		if l.TileAt(x, r.Y+r.H).IsDoor() {
			out = append(out, Point{x, r.Y + r.H})
		}
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		if l.TileAt(r.X-1, y).IsDoor() {
			out = append(out, Point{r.X - 1, y})
		}
		if l.TileAt(r.X+r.W, y).IsDoor() {
			out = append(out, Point{r.X + r.W, y})
		}
	}
	return out
}

func (l *Level) randomPassableInRoom(r Room, rng *rand.Rand) Point {
	for tries := 0; tries < 30; tries++ {
		x := r.X + rng.IntN(r.W)
		y := r.Y + rng.IntN(r.H)
		if l.TileAt(x, y).Passable() {
			return Point{x, y}
		}
	}
	return r.Center()
}

func randomTrapForRegion(r Region, rng *rand.Rand) TrapKind {
	switch r {
	case RegionSewers:
		list := []TrapKind{TrapDart, TrapAlarm, TrapToxic, TrapFrost, TrapTeleport}
		return list[rng.IntN(len(list))]
	case RegionPrison:
		list := []TrapKind{TrapDart, TrapFire, TrapParalytic, TrapAlarm, TrapGripping, TrapTeleport}
		return list[rng.IntN(len(list))]
	case RegionCaves:
		list := []TrapKind{TrapLightning, TrapFrost, TrapFire, TrapToxic, TrapGripping, TrapParalytic}
		return list[rng.IntN(len(list))]
	case RegionCity:
		list := []TrapKind{TrapLightning, TrapFire, TrapParalytic, TrapDisintegration, TrapTeleport}
		return list[rng.IntN(len(list))]
	default:
		list := []TrapKind{TrapDisintegration, TrapLightning, TrapFire, TrapGripping, TrapParalytic}
		return list[rng.IntN(len(list))]
	}
}

// ---- 5 Boss Arenas & Depth 26 Amulet Sanctum ----

func (l *Level) buildGooBoss(rng *rand.Rand) {
	// Entry antechamber -> main flooded sewer boss room -> locked exit
	l.carveRect(15, 22, 6, 5, TileFloor)
	l.carveRect(9, 7, 18, 13, TileFloor)
	l.carveRect(17, 20, 2, 2, TileFloor)
	l.SetTile(17, 21, TileDoor)
	l.SetTile(18, 21, TileDoor)

	// Pillars to break Goo's line of sight & dodge pump-up
	for _, p := range []Point{{13, 10}, {22, 10}, {13, 16}, {22, 16}} {
		l.SetTile(p.X, p.Y, TileWall)
	}
	// Water channels (heals Goo if standing in it, washes off Caustic Ooze!)
	for x := 10; x < 26; x++ {
		if x%2 == 0 {
			l.SetTile(x, 13, TileWater)
		}
	}
	for y := 9; y < 18; y++ {
		if y%3 == 0 {
			l.SetTile(17, y, TileWater)
			l.SetTile(18, y, TileWater)
		}
	}
	// Tall grass patches for surprise attacks
	l.SetTile(10, 8, TileHighGrass)
	l.SetTile(25, 8, TileHighGrass)
	l.SetTile(10, 18, TileHighGrass)
	l.SetTile(25, 18, TileHighGrass)

	l.Entrance = Point{17, 24}
	l.SetTile(l.Entrance.X, l.Entrance.Y, TileEntrance)
	l.Exit = Point{17, 8}
	l.SetTile(l.Exit.X, l.Exit.Y, TileLockedExit)

	goo := NewMob(MobGoo, 5, Point{17, 12})
	goo.State = AIStateSleep
	l.Mobs = append(l.Mobs, goo)
	l.DropItem(Point{15, 24}, NewDewdrop())
	l.Feeling = "A foul, pulsing sludge oozes from the shadows ahead... Goo awaits!"
	_ = rng
}

func (l *Level) buildTenguBoss(rng *rand.Rand) {
	l.carveRect(15, 22, 6, 5, TileFloorSP)
	l.carveRect(8, 6, 20, 14, TileFloorSP)
	l.SetTile(17, 20, TileDoor)
	l.SetTile(17, 21, TileFloorSP)

	// Pillars and visible dart/fire traps across the arena
	for _, p := range []Point{{12, 9}, {23, 9}, {12, 16}, {23, 16}} {
		l.SetTile(p.X, p.Y, TileStatue)
	}
	for i := 0; i < 8; i++ {
		tx := 10 + rng.IntN(16)
		ty := 8 + rng.IntN(10)
		if l.TileAt(tx, ty) == TileFloorSP {
			tk := TrapDart
			if i%2 == 0 {
				tk = TrapFire
			}
			l.Traps[l.Idx(tx, ty)] = &Trap{Kind: tk, Visible: true, Active: true}
		}
	}

	l.Entrance = Point{17, 24}
	l.SetTile(l.Entrance.X, l.Entrance.Y, TileEntrance)
	l.Exit = Point{17, 7}
	l.SetTile(l.Exit.X, l.Exit.Y, TileLockedExit)

	tengu := NewMob(MobTengu, 10, Point{17, 12})
	tengu.State = AIStateSleep
	l.Mobs = append(l.Mobs, tengu)
	l.Feeling = "Shadowy shurikens glint in the prison courtyard... Tengu awaits!"
}

func (l *Level) buildDM300Boss(rng *rand.Rand) {
	// Entry + large cavern + 4 corner Power Pylon alcoves
	l.carveRect(15, 23, 6, 4, TileFloor)
	l.carveRect(7, 5, 22, 16, TileFloor)
	l.SetTile(17, 21, TileDoor)
	l.SetTile(17, 22, TileFloor)

	// Stone pillars & water puddles
	for _, p := range []Point{{13, 10}, {22, 10}, {13, 15}, {22, 15}} {
		l.SetTile(p.X, p.Y, TileWall)
	}
	for x := 15; x <= 20; x++ {
		l.SetTile(x, 12, TileWater)
	}
	// Power Pylons in corners (destroy them when DM-300 supercharges!)
	pylons := []Point{{8, 6}, {27, 6}, {8, 19}, {27, 19}}
	for _, pp := range pylons {
		l.SetTile(pp.X, pp.Y, TilePedestal)
		pylon := NewMob(MobPylon, 15, pp)
		pylon.State = AIStateSleep
		l.Mobs = append(l.Mobs, pylon)
	}

	l.Entrance = Point{17, 25}
	l.SetTile(l.Entrance.X, l.Entrance.Y, TileEntrance)
	l.Exit = Point{17, 6}
	l.SetTile(l.Exit.X, l.Exit.Y, TileLockedExit)

	dm := NewMob(MobDM300, 15, Point{17, 13})
	dm.State = AIStateSleep
	l.Mobs = append(l.Mobs, dm)
	l.Feeling = "Heavy iron footsteps shake the cavern floor... DM-300 awaits!"
	_ = rng
}

func (l *Level) buildDwarfKingBoss(rng *rand.Rand) {
	l.carveRect(15, 23, 6, 4, TileFloorSP)
	l.carveRect(8, 5, 20, 16, TileFloorSP)
	l.SetTile(17, 21, TileDoor)
	l.SetTile(17, 22, TileFloorSP)

	// Throne room pillars & 4 summoning pedestals
	for _, p := range []Point{{10, 8}, {25, 8}, {10, 17}, {25, 17}} {
		l.SetTile(p.X, p.Y, TilePedestal)
	}
	for _, p := range []Point{{14, 11}, {21, 11}, {14, 15}, {21, 15}} {
		l.SetTile(p.X, p.Y, TileStatue)
	}

	l.Entrance = Point{17, 25}
	l.SetTile(l.Entrance.X, l.Entrance.Y, TileEntrance)
	l.Exit = Point{17, 6}
	l.SetTile(l.Exit.X, l.Exit.Y, TileLockedExit)

	king := NewMob(MobDwarfKing, 20, Point{17, 9})
	king.State = AIStateSleep
	l.Mobs = append(l.Mobs, king)
	l.Feeling = "The undead King of Dwarves rises from his gilded throne!"
	_ = rng
}

func (l *Level) buildYogBoss(rng *rand.Rand) {
	l.carveRect(15, 23, 6, 4, TileFloor)
	l.carveRect(7, 5, 22, 16, TileFloor)
	l.SetTile(17, 21, TileDoor)
	l.SetTile(17, 22, TileFloor)

	// Ember ring around Yog-Dzewa
	for y := 9; y <= 15; y++ {
		for x := 14; x <= 21; x++ {
			if (x == 14 || x == 21 || y == 9 || y == 15) && (x+y)%2 == 0 {
				l.SetTile(x, y, TileEmbers)
			}
		}
	}
	// Water pools for extinguishing fire
	l.SetTile(10, 18, TileWater)
	l.SetTile(11, 18, TileWater)
	l.SetTile(24, 18, TileWater)
	l.SetTile(25, 18, TileWater)

	l.Entrance = Point{17, 25}
	l.SetTile(l.Entrance.X, l.Entrance.Y, TileEntrance)
	l.Exit = Point{17, 6}
	l.SetTile(l.Exit.X, l.Exit.Y, TileLockedExit)

	yog := NewMob(MobYog, 25, Point{17, 12})
	yog.State = AIStateSleep
	l.Mobs = append(l.Mobs, yog)
	l.Feeling = "An ancient, all-seeing eye opens in the abyss... Yog-Dzewa awaits!"
	_ = rng
}

func (l *Level) buildAmuletFloor() {
	l.carveRect(12, 8, 12, 14, TileFloorSP)
	for _, p := range []Point{{14, 10}, {21, 10}, {14, 18}, {21, 18}} {
		l.SetTile(p.X, p.Y, TileStatue)
	}
	l.Entrance = Point{17, 20}
	l.SetTile(l.Entrance.X, l.Entrance.Y, TileEntrance)
	l.Exit = Point{-1, -1}
	ap := Point{17, 13}
	l.SetTile(ap.X, ap.Y, TilePedestal)
	l.AmuletPos = &ap
	l.DropItem(ap, NewAmulet())
	l.Feeling = "The legendary Amulet of Yendor rests upon the marble pedestal!"
}

// ComputeFOV computes line-of-sight visibility from origin with the given radius.
func (l *Level) ComputeFOV(origin Point, radius int, mindVision bool) {
	for i := range l.Visible {
		l.Visible[i] = false
	}
	mark := func(x, y int) {
		if l.InBounds(x, y) {
			idx := l.Idx(x, y)
			l.Visible[idx] = true
			l.Visited[idx] = true
		}
	}
	mark(origin.X, origin.Y)

	// Cast rays to every cell on the bounding square of radius+1
	minX := max(0, origin.X-radius)
	maxX := min(l.Width-1, origin.X+radius)
	minY := max(0, origin.Y-radius)
	maxY := min(l.Height-1, origin.Y+radius)

	r2 := float64(radius*radius) + 0.5
	for ty := minY; ty <= maxY; ty++ {
		for tx := minX; tx <= maxX; tx++ {
			if tx != minX && tx != maxX && ty != minY && ty != maxY {
				continue
			}
			l.castRay(origin.X, origin.Y, tx, ty, r2, mark)
		}
	}

	if mindVision {
		for _, m := range l.Mobs {
			if m.Alive() {
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						mark(m.Pos.X+dx, m.Pos.Y+dy)
					}
				}
			}
		}
	}
}

func (l *Level) castRay(x0, y0, x1, y1 int, maxR2 float64, mark func(int, int)) {
	dx := x1 - x0
	dy := y1 - y0
	steps := max(absInt(dx), absInt(dy))
	if steps == 0 {
		return
	}
	fx := float64(x0) + 0.5
	fy := float64(y0) + 0.5
	sx := float64(dx) / float64(steps)
	sy := float64(dy) / float64(steps)
	for i := 1; i <= steps; i++ {
		fx += sx
		fy += sy
		cx := int(math.Floor(fx))
		cy := int(math.Floor(fy))
		ddx := float64(cx - x0)
		ddy := float64(cy - y0)
		if ddx*ddx+ddy*ddy > maxR2 {
			return
		}
		if !l.InBounds(cx, cy) {
			return
		}
		mark(cx, cy)
		if l.TileAt(cx, cy).BlocksSight() {
			return
		}
	}
}

// LineOfSight returns the cells along the Bresenham line from a to b (excluding a),
// stopping at the first solid wall (or opaque tile if stopOpaque is true).
func (l *Level) TraceLine(a, b Point, stopAtMob bool) []Point {
	var pts []Point
	x0, y0 := a.X, a.Y
	x1, y1 := b.X, b.Y
	dx := absInt(x1 - x0)
	dy := absInt(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy
	for x0 != x1 || y0 != y1 {
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
		if !l.InBounds(x0, y0) {
			break
		}
		t := l.TileAt(x0, y0)
		if !t.Passable() && t != TileChasm {
			break
		}
		p := Point{x0, y0}
		pts = append(pts, p)
		if stopAtMob && l.MobAt(x0, y0) != nil {
			break
		}
	}
	return pts
}

func (l *Level) HasLOS(a, b Point) bool {
	if a == b {
		return true
	}
	pts := l.TraceLine(a, b, false)
	if len(pts) == 0 {
		return false
	}
	last := pts[len(pts)-1]
	return last == b
}

// NextStepToward computes a single 8-directional step from src toward dst using bounded BFS.
func (l *Level) NextStepToward(src, dst Point, canFly bool) (Point, bool) {
	if src == dst {
		return src, false
	}
	type node struct {
		p     Point
		first Point
	}
	visited := make([]bool, l.Width*l.Height)
	visited[l.Idx(src.X, src.Y)] = true
	q := make([]node, 0, 64)

	dirs := [8]Point{
		{0, -1}, {0, 1}, {-1, 0}, {1, 0},
		{-1, -1}, {1, -1}, {-1, 1}, {1, 1},
	}
	for _, d := range dirs {
		np := Point{src.X + d.X, src.Y + d.Y}
		if !l.InBounds(np.X, np.Y) {
			continue
		}
		if np == dst {
			return np, true
		}
		t := l.TileAt(np.X, np.Y)
		if !t.Passable() && !(canFly && t == TileChasm) {
			continue
		}
		if l.MobAt(np.X, np.Y) != nil || l.IsShopkeeperAt(np.X, np.Y) {
			continue
		}
		idx := l.Idx(np.X, np.Y)
		visited[idx] = true
		q = append(q, node{p: np, first: np})
	}

	limit := 180
	for len(q) > 0 && limit > 0 {
		limit--
		cur := q[0]
		q = q[1:]
		for _, d := range dirs {
			np := Point{cur.p.X + d.X, cur.p.Y + d.Y}
			if !l.InBounds(np.X, np.Y) {
				continue
			}
			if np == dst {
				return cur.first, true
			}
			idx := l.Idx(np.X, np.Y)
			if visited[idx] {
				continue
			}
			t := l.TileAt(np.X, np.Y)
			if !t.Passable() && !(canFly && t == TileChasm) {
				continue
			}
			visited[idx] = true
			q = append(q, node{p: np, first: cur.first})
		}
	}
	return src, false
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
