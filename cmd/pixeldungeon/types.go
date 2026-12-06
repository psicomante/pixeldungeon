package main

import "image/color"

const (
	MaxDepth = 26
	MapW     = 36
	MapH     = 30
)

// Region represents one of the five chapters of Shattered Pixel Dungeon.
type Region int

const (
	RegionSewers Region = iota
	RegionPrison
	RegionCaves
	RegionCity
	RegionHalls
)

func RegionForDepth(depth int) Region {
	switch {
	case depth <= 5:
		return RegionSewers
	case depth <= 10:
		return RegionPrison
	case depth <= 15:
		return RegionCaves
	case depth <= 20:
		return RegionCity
	default:
		return RegionHalls
	}
}

func (r Region) Name() string {
	switch r {
	case RegionSewers:
		return "Sewers"
	case RegionPrison:
		return "Prison"
	case RegionCaves:
		return "Caves"
	case RegionCity:
		return "Dwarven City"
	case RegionHalls:
		return "Demon Halls"
	default:
		return "Dungeon"
	}
}

func (r Region) Accent() color.RGBA {
	switch r {
	case RegionSewers:
		return color.RGBA{112, 198, 128, 255}
	case RegionPrison:
		return color.RGBA{130, 165, 214, 255}
	case RegionCaves:
		return color.RGBA{214, 158, 96, 255}
	case RegionCity:
		return color.RGBA{228, 194, 110, 255}
	default:
		return color.RGBA{226, 98, 110, 255}
	}
}

func IsBossDepth(depth int) bool {
	return depth == 5 || depth == 10 || depth == 15 || depth == 20 || depth == 25
}

func IsShopDepth(depth int) bool {
	return depth == 6 || depth == 11 || depth == 16 || depth == 21
}

// Tile represents terrain at a dungeon cell.
type Tile uint8

const (
	TileChasm Tile = iota
	TileWall
	TileWallDeco
	TileFloor
	TileFloorSP
	TileGrass
	TileHighGrass
	TileFurrowedGrass
	TileWater
	TileEmbers
	TileDoor
	TileOpenDoor
	TileLockedDoor
	TileSecretDoor
	TileEntrance
	TileExit
	TileLockedExit
	TilePedestal
	TileWell
	TileEmptyWell
	TileAlchemy
	TileStatue
	TileBookshelf
)

func (t Tile) Passable() bool {
	switch t {
	case TileWall, TileWallDeco, TileLockedDoor, TileSecretDoor, TileStatue, TileBookshelf, TileChasm:
		return false
	default:
		return true
	}
}

func (t Tile) BlocksSight() bool {
	switch t {
	case TileWall, TileWallDeco, TileDoor, TileLockedDoor, TileSecretDoor, TileHighGrass, TileBookshelf:
		return true
	default:
		return false
	}
}

func (t Tile) IsWallLike() bool {
	switch t {
	case TileWall, TileWallDeco, TileSecretDoor, TileBookshelf:
		return true
	default:
		return false
	}
}

func (t Tile) IsDoor() bool {
	return t == TileDoor || t == TileOpenDoor || t == TileLockedDoor
}

// TrapKind represents floor traps.
type TrapKind uint8

const (
	TrapNone TrapKind = iota
	TrapDart
	TrapFire
	TrapFrost
	TrapToxic
	TrapParalytic
	TrapAlarm
	TrapTeleport
	TrapGripping
	TrapLightning
	TrapDisintegration
)

type Trap struct {
	Kind    TrapKind `json:"kind"`
	Visible bool     `json:"visible"`
	Active  bool     `json:"active"`
}

func (k TrapKind) Name() string {
	switch k {
	case TrapDart:
		return "Dart Trap"
	case TrapFire:
		return "Burning Trap"
	case TrapFrost:
		return "Frost Trap"
	case TrapToxic:
		return "Toxic Gas Trap"
	case TrapParalytic:
		return "Paralytic Trap"
	case TrapAlarm:
		return "Alarm Trap"
	case TrapTeleport:
		return "Teleportation Trap"
	case TrapGripping:
		return "Gripping Trap"
	case TrapLightning:
		return "Lightning Trap"
	case TrapDisintegration:
		return "Disintegration Trap"
	default:
		return "Trap"
	}
}

// HeroClass represents the 4 playable classes from Shattered Pixel Dungeon.
type HeroClass int

const (
	ClassWarrior HeroClass = iota
	ClassMage
	ClassRogue
	ClassHuntress
)

func (c HeroClass) Name() string {
	switch c {
	case ClassWarrior:
		return "Warrior"
	case ClassMage:
		return "Mage"
	case ClassRogue:
		return "Rogue"
	case ClassHuntress:
		return "Huntress"
	default:
		return "Hero"
	}
}

func (c HeroClass) Tagline() string {
	switch c {
	case ClassWarrior:
		return "Broken Seal grants regenerating shield & melee grit."
	case ClassMage:
		return "Mage's Staff fires bolts & recharges wands faster."
	case ClassRogue:
		return "Cloak of Shadows grants stealth & surprise crits."
	case ClassHuntress:
		return "Spirit Bow shoots infinite arrows & finds grass cover."
	default:
		return ""
	}
}

func (c HeroClass) StartingGearDesc() string {
	switch c {
	case ClassWarrior:
		return "Shortsword, Cloth Armor + Seal, Ration, Healing"
	case ClassMage:
		return "Mage's Staff, Cloth Armor, Ration, Upgrade Scroll"
	case ClassRogue:
		return "Dagger, Shadow Cloak, Cloth Armor, 3 Knives"
	case ClassHuntress:
		return "Studded Gloves, Spirit Bow, Cloth Armor, Waterskin"
	default:
		return ""
	}
}

// BuffKind represents active buffs and debuffs.
type BuffKind string

const (
	BuffBurning    BuffKind = "burning"
	BuffPoison     BuffKind = "poison"
	BuffChilled    BuffKind = "chilled"
	BuffParalyzed  BuffKind = "paralyzed"
	BuffInvisible  BuffKind = "invisible"
	BuffHaste      BuffKind = "haste"
	BuffLevitation BuffKind = "levitation"
	BuffMindVision BuffKind = "mind_vision"
	BuffOoze       BuffKind = "ooze"
	BuffBleeding   BuffKind = "bleeding"
	BuffBlinded    BuffKind = "blinded"
	BuffBarkskin   BuffKind = "barkskin"
	BuffBlessed    BuffKind = "blessed"
	BuffTerror     BuffKind = "terror"
	BuffSleep      BuffKind = "sleep"
	BuffCharmed    BuffKind = "charmed"
	BuffCrippled   BuffKind = "crippled"
	BuffDegraded   BuffKind = "degraded"
)

func (b BuffKind) ShortLabel() string {
	switch b {
	case BuffBurning:
		return "BURN"
	case BuffPoison:
		return "POIS"
	case BuffChilled:
		return "COLD"
	case BuffParalyzed:
		return "PARA"
	case BuffInvisible:
		return "INVS"
	case BuffHaste:
		return "FAST"
	case BuffLevitation:
		return "LEVI"
	case BuffMindVision:
		return "MIND"
	case BuffOoze:
		return "OOZE"
	case BuffBleeding:
		return "BLED"
	case BuffBlinded:
		return "BLND"
	case BuffBarkskin:
		return "BARK"
	case BuffBlessed:
		return "BLES"
	case BuffTerror:
		return "FEAR"
	case BuffSleep:
		return "ZZZ"
	case BuffCharmed:
		return "CHRM"
	case BuffCrippled:
		return "CRIP"
	case BuffDegraded:
		return "WEAK"
	default:
		return string(b)
	}
}

func (b BuffKind) Color() color.RGBA {
	switch b {
	case BuffBurning, BuffBleeding:
		return color.RGBA{240, 100, 68, 255}
	case BuffPoison, BuffOoze:
		return color.RGBA{112, 214, 96, 255}
	case BuffChilled:
		return color.RGBA{118, 206, 255, 255}
	case BuffParalyzed, BuffCrippled, BuffBlinded, BuffDegraded:
		return color.RGBA{235, 198, 92, 255}
	case BuffInvisible, BuffMindVision, BuffLevitation:
		return color.RGBA{176, 152, 255, 255}
	case BuffHaste, BuffBarkskin, BuffBlessed:
		return color.RGBA{102, 224, 178, 255}
	default:
		return color.RGBA{200, 200, 210, 255}
	}
}

// Point is an integer dungeon coordinate.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (p Point) DistCheb(o Point) int {
	dx := p.X - o.X
	if dx < 0 {
		dx = -dx
	}
	dy := p.Y - o.Y
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}

func (p Point) DistManh(o Point) int {
	dx := p.X - o.X
	if dx < 0 {
		dx = -dx
	}
	dy := p.Y - o.Y
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

// FloatingText is a transient damage/status popup on the map (not saved).
type FloatingText struct {
	X, Y  float64
	Text  string
	Col   color.RGBA
	Timer float64
	MaxT  float64
}

// Projectile is a transient visual bolt/arrow animation (not saved).
type Projectile struct {
	FromX, FromY float64
	ToX, ToY     float64
	Col          color.RGBA
	Timer        float64
	MaxT         float64
}

// LogEntry is a line in the combat/event log.
type LogEntry struct {
	Text string `json:"text"`
	Tone int    `json:"tone"` // 0=normal, 1=good, 2=warn, 3=bad, 4=special
}

const (
	ToneNormal = iota
	ToneGood
	ToneWarn
	ToneBad
	ToneSpecial
)

func ToneColor(tone int) color.RGBA {
	switch tone {
	case ToneGood:
		return color.RGBA{128, 232, 138, 255}
	case ToneWarn:
		return color.RGBA{248, 212, 108, 255}
	case ToneBad:
		return color.RGBA{246, 114, 114, 255}
	case ToneSpecial:
		return color.RGBA{152, 212, 255, 255}
	default:
		return color.RGBA{228, 228, 236, 255}
	}
}
