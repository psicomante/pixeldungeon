package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"
)

//go:embed assets/env/*.png assets/sprites/*.png
var embeddedAssets embed.FS

// Sheet holds a decoded RGBA sprite/tile sheet.
type Sheet struct {
	Img *image.RGBA
	W   int
	H   int
}

// Assets holds all decoded Shattered Pixel Dungeon pixel-art sheets.
type Assets struct {
	Tiles   [5]*Sheet
	Water   [5]*Sheet
	Terrain *Sheet
	Items   *Sheet
	Heroes  [4]*Sheet
	Mobs    map[MobKind]*Sheet
	Shop    *Sheet
	Amulet  *Sheet
}

var (
	assetsOnce sync.Once
	assetsInst *Assets
)

func LoadAssets() *Assets {
	assetsOnce.Do(func() {
		a := &Assets{
			Mobs: make(map[MobKind]*Sheet),
		}
		a.Tiles[RegionSewers] = loadSheet("assets/env/tiles_sewers.png")
		a.Tiles[RegionPrison] = loadSheet("assets/env/tiles_prison.png")
		a.Tiles[RegionCaves] = loadSheet("assets/env/tiles_caves.png")
		a.Tiles[RegionCity] = loadSheet("assets/env/tiles_city.png")
		a.Tiles[RegionHalls] = loadSheet("assets/env/tiles_halls.png")

		a.Water[RegionSewers] = loadSheet("assets/env/water0.png")
		a.Water[RegionPrison] = loadSheet("assets/env/water1.png")
		a.Water[RegionCaves] = loadSheet("assets/env/water2.png")
		a.Water[RegionCity] = loadSheet("assets/env/water3.png")
		a.Water[RegionHalls] = loadSheet("assets/env/water4.png")

		a.Terrain = loadSheet("assets/env/terrain_features.png")
		a.Items = loadSheet("assets/sprites/items.png")

		a.Heroes[ClassWarrior] = loadSheet("assets/sprites/warrior.png")
		a.Heroes[ClassMage] = loadSheet("assets/sprites/mage.png")
		a.Heroes[ClassRogue] = loadSheet("assets/sprites/rogue.png")
		a.Heroes[ClassHuntress] = loadSheet("assets/sprites/huntress.png")

		a.Shop = loadSheet("assets/sprites/shopkeeper.png")
		a.Amulet = loadSheet("assets/sprites/amulet.png")

		mobFiles := map[MobKind]string{
			MobRat:         "rat.png",
			MobAlbinoRat:   "rat.png",
			MobSnake:       "snake.png",
			MobGnoll:       "gnoll.png",
			MobCrab:        "crab.png",
			MobSlime:       "slime.png",
			MobGoo:         "goo.png",
			MobSkeleton:    "skeleton.png",
			MobThief:       "thief.png",
			MobGuard:       "guard.png",
			MobDM100:       "dm100.png",
			MobNecromancer: "necromancer.png",
			MobTengu:       "tengu.png",
			MobBat:         "bat.png",
			MobBrute:       "brute.png",
			MobShaman:      "shaman.png",
			MobSpinner:     "spinner.png",
			MobDM200:       "dm200.png",
			MobDM300:       "dm300.png",
			MobPylon:       "dm200.png",
			MobGhoul:       "ghoul.png",
			MobElemental:   "elemental.png",
			MobWarlock:     "warlock.png",
			MobMonk:        "monk.png",
			MobGolem:       "golem.png",
			MobDwarfKing:   "king.png",
			MobRipper:      "ripper.png",
			MobSuccubus:    "succubus.png",
			MobEvilEye:     "eye.png",
			MobScorpio:     "scorpio.png",
			MobYog:         "yog.png",
			MobBurningFist: "yog_fists.png",
			MobRottingFist: "yog_fists.png",
			MobLarva:       "larva.png",
			MobMimic:       "mimic.png",
		}
		cache := map[string]*Sheet{}
		for k, fn := range mobFiles {
			s, ok := cache[fn]
			if !ok {
				s = loadSheet("assets/sprites/" + fn)
				cache[fn] = s
			}
			a.Mobs[k] = s
		}
		assetsInst = a
	})
	return assetsInst
}

func loadSheet(path string) *Sheet {
	data, err := embeddedAssets.ReadFile(path)
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	return &Sheet{Img: rgba, W: b.Dx(), H: b.Dy()}
}

// BlitSprite copies a sub-rectangle from src onto dst with integer scaling,
// alpha blending, optional horizontal flip, and brightness factor (0..256).
func BlitSprite(dst *image.RGBA, src *Sheet, sx, sy, sw, sh, dx, dy, scale int, flipX bool, bright uint32) {
	if src == nil || src.Img == nil || sw <= 0 || sh <= 0 || scale <= 0 {
		return
	}
	dw := dst.Rect.Dx()
	dh := dst.Rect.Dy()
	spix := src.Img.Pix
	sstride := src.Img.Stride
	dpix := dst.Pix
	dstride := dst.Stride

	for py := 0; py < sh; py++ {
		srcY := sy + py
		if srcY < 0 || srcY >= src.H {
			continue
		}
		for px := 0; px < sw; px++ {
			srcX := sx + px
			if flipX {
				srcX = sx + (sw - 1 - px)
			}
			if srcX < 0 || srcX >= src.W {
				continue
			}
			si := srcY*sstride + srcX*4
			sa := uint32(spix[si+3])
			if sa == 0 {
				continue
			}
			sr := (uint32(spix[si+0]) * bright) >> 8
			sg := (uint32(spix[si+1]) * bright) >> 8
			sb := (uint32(spix[si+2]) * bright) >> 8
			if sr > 255 {
				sr = 255
			}
			if sg > 255 {
				sg = 255
			}
			if sb > 255 {
				sb = 255
			}

			for oy := 0; oy < scale; oy++ {
				ty := dy + py*scale + oy
				if ty < 0 || ty >= dh {
					continue
				}
				rowOff := ty * dstride
				for ox := 0; ox < scale; ox++ {
					tx := dx + px*scale + ox
					if tx < 0 || tx >= dw {
						continue
					}
					di := rowOff + tx*4
					if sa == 255 {
						dpix[di+0] = uint8(sr)
						dpix[di+1] = uint8(sg)
						dpix[di+2] = uint8(sb)
						dpix[di+3] = 255
					} else {
						inv := 255 - sa
						dpix[di+0] = uint8((sr*sa + uint32(dpix[di+0])*inv) / 255)
						dpix[di+1] = uint8((sg*sa + uint32(dpix[di+1])*inv) / 255)
						dpix[di+2] = uint8((sb*sa + uint32(dpix[di+2])*inv) / 255)
						dpix[di+3] = 255
					}
				}
			}
		}
	}
}

// BlitTile draws a 16x16 tile index from a 256x256 tile sheet (16 columns).
func BlitTile(dst *image.RGBA, sheet *Sheet, tileIdx, dx, dy, scale int, bright uint32) {
	if sheet == nil || tileIdx < 0 {
		return
	}
	sx := (tileIdx % 16) * 16
	sy := (tileIdx / 16) * 16
	BlitSprite(dst, sheet, sx, sy, 16, 16, dx, dy, scale, false, bright)
}

// BlitItem draws a 16x16 item sprite index from items.png (16 columns).
func BlitItem(dst *image.RGBA, items *Sheet, itemIdx, dx, dy, scale int, bright uint32) {
	if items == nil || itemIdx < 0 {
		return
	}
	sx := (itemIdx % 16) * 16
	sy := (itemIdx / 16) * 16
	BlitSprite(dst, items, sx, sy, 16, 16, dx, dy, scale, false, bright)
}

// BlitTint draws a sprite tinted toward a highlight color (for status effects/flashes).
func BlitSpriteTint(dst *image.RGBA, src *Sheet, sx, sy, sw, sh, dx, dy, scale int, flipX bool, tint color.RGBA, alpha uint32) {
	if src == nil || src.Img == nil {
		return
	}
	dw := dst.Rect.Dx()
	dh := dst.Rect.Dy()
	spix := src.Img.Pix
	sstride := src.Img.Stride
	dpix := dst.Pix
	dstride := dst.Stride
	tr, tg, tb := uint32(tint.R), uint32(tint.G), uint32(tint.B)
	invA := 255 - alpha

	for py := 0; py < sh; py++ {
		srcY := sy + py
		if srcY < 0 || srcY >= src.H {
			continue
		}
		for px := 0; px < sw; px++ {
			srcX := sx + px
			if flipX {
				srcX = sx + (sw - 1 - px)
			}
			if srcX < 0 || srcX >= src.W {
				continue
			}
			si := srcY*sstride + srcX*4
			sa := uint32(spix[si+3])
			if sa == 0 {
				continue
			}
			sr := (uint32(spix[si+0])*invA + tr*alpha) / 255
			sg := (uint32(spix[si+1])*invA + tg*alpha) / 255
			sb := (uint32(spix[si+2])*invA + tb*alpha) / 255
			for oy := 0; oy < scale; oy++ {
				ty := dy + py*scale + oy
				if ty < 0 || ty >= dh {
					continue
				}
				rowOff := ty * dstride
				for ox := 0; ox < scale; ox++ {
					tx := dx + px*scale + ox
					if tx < 0 || tx >= dw {
						continue
					}
					di := rowOff + tx*4
					inv := 255 - sa
					dpix[di+0] = uint8((sr*sa + uint32(dpix[di+0])*inv) / 255)
					dpix[di+1] = uint8((sg*sa + uint32(dpix[di+1])*inv) / 255)
					dpix[di+2] = uint8((sb*sa + uint32(dpix[di+2])*inv) / 255)
					dpix[di+3] = 255
				}
			}
		}
	}
}

// MobSpriteSpec describes the frame size and idle/alt frame offset in a mob PNG.
type MobSpriteSpec struct {
	W, H   int
	RowY   int // pixel Y offset for variants (e.g. Albino Rat, Rotting Fist)
	Frame0 int
	Frame1 int
}

func MobSpec(k MobKind) MobSpriteSpec {
	switch k {
	case MobRat:
		return MobSpriteSpec{16, 15, 0, 0, 1}
	case MobAlbinoRat:
		return MobSpriteSpec{16, 15, 15, 0, 1}
	case MobSnake:
		return MobSpriteSpec{12, 11, 0, 0, 1}
	case MobGnoll:
		return MobSpriteSpec{12, 15, 0, 0, 1}
	case MobCrab:
		return MobSpriteSpec{16, 16, 0, 0, 1}
	case MobSlime:
		return MobSpriteSpec{14, 12, 0, 0, 1}
	case MobGoo:
		return MobSpriteSpec{20, 14, 0, 0, 1}
	case MobSkeleton:
		return MobSpriteSpec{12, 15, 0, 0, 1}
	case MobThief:
		return MobSpriteSpec{12, 13, 0, 0, 1}
	case MobGuard:
		return MobSpriteSpec{12, 16, 0, 0, 1}
	case MobDM100:
		return MobSpriteSpec{16, 14, 0, 0, 1}
	case MobNecromancer:
		return MobSpriteSpec{16, 16, 0, 0, 1}
	case MobTengu:
		return MobSpriteSpec{14, 16, 0, 0, 1}
	case MobBat:
		return MobSpriteSpec{15, 15, 0, 0, 1}
	case MobBrute:
		return MobSpriteSpec{12, 16, 0, 0, 1}
	case MobShaman:
		return MobSpriteSpec{12, 15, 0, 0, 1}
	case MobSpinner:
		return MobSpriteSpec{16, 16, 0, 0, 1}
	case MobDM200:
		return MobSpriteSpec{21, 18, 0, 0, 1}
	case MobDM300:
		return MobSpriteSpec{25, 22, 0, 0, 1}
	case MobPylon:
		return MobSpriteSpec{21, 18, 18, 0, 1}
	case MobGhoul:
		return MobSpriteSpec{12, 14, 0, 0, 1}
	case MobElemental:
		return MobSpriteSpec{12, 14, 0, 0, 1}
	case MobWarlock:
		return MobSpriteSpec{12, 15, 0, 0, 1}
	case MobMonk:
		return MobSpriteSpec{15, 14, 0, 0, 1}
	case MobGolem:
		return MobSpriteSpec{17, 19, 0, 0, 1}
	case MobDwarfKing:
		return MobSpriteSpec{16, 16, 0, 0, 1}
	case MobRipper:
		return MobSpriteSpec{15, 14, 0, 0, 1}
	case MobSuccubus:
		return MobSpriteSpec{12, 15, 0, 0, 1}
	case MobEvilEye:
		return MobSpriteSpec{16, 18, 0, 0, 1}
	case MobScorpio:
		return MobSpriteSpec{17, 17, 0, 0, 1}
	case MobYog:
		return MobSpriteSpec{20, 19, 0, 0, 1}
	case MobBurningFist:
		return MobSpriteSpec{24, 17, 0, 0, 1}
	case MobRottingFist:
		return MobSpriteSpec{24, 17, 17, 0, 1}
	case MobLarva:
		return MobSpriteSpec{12, 8, 0, 0, 1}
	case MobMimic:
		return MobSpriteSpec{16, 16, 0, 0, 1}
	default:
		return MobSpriteSpec{16, 16, 0, 0, 0}
	}
}

// Tile indices matching Shattered Pixel Dungeon's DungeonTileSheet.java (16x16 grid).
const (
	TSFloor           = 0
	TSFloorDeco       = 1
	TSGrass           = 2
	TSEmbers          = 3
	TSFloorSP         = 4
	TSEntrance        = 16
	TSExit            = 17
	TSWell            = 18
	TSEmptyWell       = 19
	TSPedestal        = 20
	TSChasm           = 24
	TSChasmFloor      = 25
	TSChasmWall       = 27
	TSFlatWall        = 48
	TSFlatWallDeco    = 49
	TSFlatBookshelf   = 50
	TSFlatDoor        = 56
	TSFlatDoorOpen    = 57
	TSFlatDoorLocked  = 58
	TSUnlockedExit    = 60
	TSLockedExit      = 61
	TSFlatAlchemy     = 64
	TSFlatHighGrass   = 66
	TSFlatFurrowed    = 67
	TSFlatStatue      = 72
	TSRaisedWall      = 80
	TSRaisedWallDeco  = 84
	TSRaisedWallDoor  = 88
	TSRaisedBookshelf = 92
	TSRaisedDoor      = 112
	TSRaisedDoorOpen  = 113
	TSRaisedDoorLock  = 114
	TSRaisedAlchemy   = 120
	TSRaisedHighGrass = 122
	TSRaisedFurrowed  = 123
	TSRaisedStatue    = 128
)

// ItemSpriteSheet indices matching SPD's ItemSpriteSheet.java (16 columns).
func itemXY(x, y int) int { return (x - 1) + 16*(y-1) }

var (
	SprGold        = itemXY(3, 2)
	SprDewdrop     = itemXY(6, 2)
	SprChest       = itemXY(5, 3)
	SprLockedChest = itemXY(6, 3)
	SprAnkh        = itemXY(1, 4)
	SprSeal        = itemXY(3, 4)
	SprIronKey     = itemXY(8, 4)
	SprGoldenKey   = itemXY(9, 4)
	SprAmulet      = itemXY(14, 4)

	SprWornShortsword = itemXY(1, 7)
	SprGloves         = itemXY(3, 7)
	SprDagger         = itemXY(5, 7)
	SprMagesStaff     = itemXY(6, 7)
	SprShortsword     = itemXY(9, 7)
	SprHandAxe        = itemXY(10, 7)
	SprSpear          = itemXY(11, 7)
	SprQuarterstaff   = itemXY(12, 7)
	SprDirk           = itemXY(13, 7)
	SprSword          = itemXY(1, 8)
	SprMace           = itemXY(2, 8)
	SprScimitar       = itemXY(3, 8)
	SprRoundShield    = itemXY(4, 8)
	SprLongsword      = itemXY(9, 8)
	SprBattleAxe      = itemXY(10, 8)
	SprFlail          = itemXY(11, 8)
	SprRunicBlade     = itemXY(12, 8)
	SprAssassinsBlade = itemXY(13, 8)
	SprGreatsword     = itemXY(1, 9)
	SprWarHammer      = itemXY(2, 9)
	SprGlaive         = itemXY(3, 9)
	SprGreataxe       = itemXY(4, 9)
	SprGreatshield    = itemXY(5, 9)

	SprSpiritBow     = itemXY(1, 10)
	SprThrowingKnife = itemXY(3, 10)
	SprShuriken      = itemXY(6, 10)
	SprJavelin       = itemXY(11, 10)
	SprTomahawk      = itemXY(12, 10)

	SprArmorCloth   = itemXY(1, 12)
	SprArmorLeather = itemXY(2, 12)
	SprArmorMail    = itemXY(3, 12)
	SprArmorScale   = itemXY(4, 12)
	SprArmorPlate   = itemXY(5, 12)

	SprWandBase   = itemXY(1, 14) // +0..+12
	SprRingBase   = itemXY(1, 15) // +0..+11
	SprCloak      = itemXY(1, 16)
	SprScrollBase = itemXY(1, 20) // +0..+11
	SprPotionBase = itemXY(1, 23) // +0..+11
	SprMeat       = itemXY(1, 28)
	SprSteak      = itemXY(2, 28)
	SprRation     = itemXY(6, 28)
	SprPasty      = itemXY(7, 28)
	SprWaterskin  = itemXY(1, 31)
)
