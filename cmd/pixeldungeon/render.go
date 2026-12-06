package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"golang.org/x/image/font"

	"github.com/psicomante/go-miyoolib/ui"
)

const (
	hudTopH   = 42
	hudBotH   = 66
	viewTop   = hudTopH
	viewH     = ui.H - hudTopH - hudBotH // 372 px
	tileScale = 2
	tileSize  = 16 * tileScale // 32 px
)

var (
	colBgDark   = color.RGBA{12, 11, 18, 255}
	colHudBg    = color.RGBA{20, 18, 28, 255}
	colHudLine  = color.RGBA{72, 62, 88, 255}
	colPanelBg  = color.RGBA{24, 22, 34, 255}
	colPanelSel = color.RGBA{54, 46, 78, 255}
	colGold     = color.RGBA{252, 212, 92, 255}
	colHPFill   = color.RGBA{214, 62, 68, 255}
	colHPBack   = color.RGBA{64, 24, 30, 255}
	colShield   = color.RGBA{104, 198, 255, 255}
	colXPFill   = color.RGBA{234, 196, 78, 255}
	colWhite    = color.RGBA{242, 242, 248, 255}
	colMuted    = color.RGBA{168, 166, 186, 255}
	colDimText  = color.RGBA{120, 118, 138, 255}
	colGreen    = color.RGBA{112, 228, 128, 255}
	colWarn     = color.RGBA{248, 198, 86, 255}
	colRed      = color.RGBA{242, 96, 96, 255}
	colCyan     = color.RGBA{126, 218, 255, 255}
)

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	x0 = max(0, x0)
	y0 = max(0, y0)
	x1 = min(img.Rect.Dx(), x1)
	y1 = min(img.Rect.Dy(), y1)
	for y := y0; y < y1; y++ {
		off := y * img.Stride
		for x := x0; x < x1; x++ {
			i := off + x*4
			img.Pix[i+0] = c.R
			img.Pix[i+1] = c.G
			img.Pix[i+2] = c.B
			img.Pix[i+3] = 255
		}
	}
}

func blendRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA, a uint32) {
	x0 = max(0, x0)
	y0 = max(0, y0)
	x1 = min(img.Rect.Dx(), x1)
	y1 = min(img.Rect.Dy(), y1)
	inv := 255 - a
	for y := y0; y < y1; y++ {
		off := y * img.Stride
		for x := x0; x < x1; x++ {
			i := off + x*4
			img.Pix[i+0] = uint8((uint32(c.R)*a + uint32(img.Pix[i+0])*inv) / 255)
			img.Pix[i+1] = uint8((uint32(c.G)*a + uint32(img.Pix[i+1])*inv) / 255)
			img.Pix[i+2] = uint8((uint32(c.B)*a + uint32(img.Pix[i+2])*inv) / 255)
			img.Pix[i+3] = 255
		}
	}
}

func strokeRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	fillRect(img, x0, y0, x1, y0+1, c)
	fillRect(img, x0, y1-1, x1, y1, c)
	fillRect(img, x0, y0, x0+1, y1, c)
	fillRect(img, x1-1, y0, x1, y1, c)
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	dx := absInt(x1 - x0)
	dy := absInt(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	for {
		fillRect(img, x0-1, y0-1, x0+2, y0+2, c)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func shadowTextCenter(s *ui.Screen, cx, y int, str string, f font.Face, c color.Color) {
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {1, 1}} {
		s.TextCenter(cx+d[0], y+d[1], str, f, color.RGBA{8, 8, 14, 255})
	}
	s.TextCenter(cx, y, str, f, c)
}

func shadowText(s *ui.Screen, x, y int, str string, f font.Face, c color.Color) {
	s.Text(x+1, y+1, str, f, color.RGBA{8, 8, 14, 255})
	s.Text(x, y, str, f, c)
}

// ---- Dungeon Viewport Renderer ----

func (a *app) drawDungeonView() {
	s := a.scr
	img := s.RGBA
	g := a.game
	lvl := g.curLevel()
	as := a.assets

	fillRect(img, 0, viewTop, ui.W, viewTop+viewH, colBgDark)

	// Center camera on hero (or aim target when aiming)
	focus := g.Hero.Pos
	if a.st == sAim {
		focus = a.aimPos
	}
	camX := focus.X*tileSize + tileSize/2 - ui.W/2
	camY := focus.Y*tileSize + tileSize/2 - viewH/2
	maxCamX := max(0, lvl.Width*tileSize-ui.W)
	maxCamY := max(0, lvl.Height*tileSize-viewH)
	camX = clampInt(camX, 0, maxCamX)
	camY = clampInt(camY, 0, maxCamY)

	tilesSheet := as.Tiles[lvl.Region]
	waterSheet := as.Water[lvl.Region]
	waterShift := int(a.t*8) % 16

	startTX := max(0, camX/tileSize)
	endTX := min(lvl.Width-1, (camX+ui.W)/tileSize+1)
	startTY := max(0, camY/tileSize)
	endTY := min(lvl.Height-1, (camY+viewH)/tileSize+1)

	// 1. Tiles, Traps, Chests, Ground Items
	for ty := startTY; ty <= endTY; ty++ {
		sy := viewTop + ty*tileSize - camY
		if sy+tileSize <= viewTop || sy >= viewTop+viewH {
			continue
		}
		for tx := startTX; tx <= endTX; tx++ {
			sx := tx*tileSize - camX
			if sx+tileSize <= 0 || sx >= ui.W {
				continue
			}
			idx := lvl.Idx(tx, ty)
			if !lvl.Visited[idx] {
				continue
			}
			vis := lvl.Visible[idx]
			bright := uint32(256)
			if !vis {
				bright = 104 // fog of war dimming for explored tiles
			}

			t := lvl.Tiles[idx]
			if t == TileWater && waterSheet != nil {
				BlitSprite(img, waterSheet, waterShift, waterShift, 16, 16, sx, sy, tileScale, false, bright)
			} else {
				tsIdx := tileSheetIndex(lvl, tx, ty, t)
				BlitTile(img, tilesSheet, tsIdx, sx, sy, tileScale, bright)
			}

			// Draw high grass / furrowed grass overlay from terrain_features.png
			if (t == TileHighGrass || t == TileFurrowedGrass) && as.Terrain != nil {
				stage := int(lvl.Region)
				tfIdx := 128 + stage*16
				if t == TileFurrowedGrass {
					tfIdx += 2
				}
				BlitTile(img, as.Terrain, tfIdx, sx, sy, tileScale, bright)
			}

			// Draw visible traps
			if tr, ok := lvl.Traps[idx]; ok && tr.Visible && as.Terrain != nil {
				trapIdx := trapSpriteIndex(tr)
				BlitTile(img, as.Terrain, trapIdx, sx, sy, tileScale, bright)
			}

			// Draw chests
			if _, ok := lvl.Chests[idx]; ok {
				BlitItem(img, as.Items, SprChest, sx, sy, tileScale, bright)
			}

			// Draw top ground item
			if items := lvl.Items[idx]; len(items) > 0 {
				it := items[0]
				if it.Cat == CatAmulet && as.Amulet != nil {
					BlitSprite(img, as.Amulet, 0, 0, 32, 32, sx, sy, 1, false, bright)
				} else {
					BlitItem(img, as.Items, it.Sprite(&g.Ident), sx, sy, tileScale, bright)
				}
			}
		}
	}

	// 2. Shopkeeper NPC
	if lvl.Shopkeeper != nil {
		sp := *lvl.Shopkeeper
		idx := lvl.Idx(sp.X, sp.Y)
		if lvl.Visible[idx] && as.Shop != nil {
			sx := sp.X*tileSize - camX + 2
			sy := viewTop + sp.Y*tileSize - camY + 2
			frame := int(a.t*2) % 2
			BlitSprite(img, as.Shop, frame*14, 0, 14, 14, sx, sy, tileScale, false, 256)
		}
	}

	// 3. Mobs & Bosses
	animFrame := int(a.t*2.5) % 2
	for _, m := range lvl.Mobs {
		if !m.Alive() {
			continue
		}
		idx := lvl.Idx(m.Pos.X, m.Pos.Y)
		if !lvl.Visible[idx] {
			continue
		}
		sx := m.Pos.X*tileSize - camX
		sy := viewTop + m.Pos.Y*tileSize - camY
		if sx+tileSize <= 0 || sx >= ui.W || sy+tileSize <= viewTop || sy >= viewTop+viewH {
			continue
		}
		sheet := as.Mobs[m.Kind]
		spec := MobSpec(m.Kind)
		frame := spec.Frame0
		if animFrame == 1 {
			frame = spec.Frame1
		}
		// Center sprite within the 32x32 tile
		drawX := sx + (tileSize-spec.W*tileScale)/2
		drawY := sy + tileSize - spec.H*tileScale
		if m.Invuln {
			BlitSpriteTint(img, sheet, frame*spec.W, spec.RowY, spec.W, spec.H, drawX, drawY, tileScale, m.FacingLeft, colCyan, 110)
		} else if m.Charge > 0 {
			BlitSpriteTint(img, sheet, frame*spec.W, spec.RowY, spec.W, spec.H, drawX, drawY, tileScale, m.FacingLeft, colRed, 110)
		} else {
			BlitSprite(img, sheet, frame*spec.W, spec.RowY, spec.W, spec.H, drawX, drawY, tileScale, m.FacingLeft, 256)
		}

		// Health bar if damaged or boss
		if m.HP < m.MaxHP || m.Boss {
			bw := tileSize - 4
			fill := max(1, bw*m.HP/max(1, m.MaxHP))
			barCol := colHPFill
			if m.Boss {
				barCol = color.RGBA{238, 122, 64, 255}
			}
			fillRect(img, sx+2, sy-3, sx+2+bw, sy+1, color.RGBA{20, 12, 16, 255})
			fillRect(img, sx+2, sy-2, sx+2+fill, sy, barCol)
		}
		// Sleep indicator
		if m.State == AIStateSleep {
			s.Text(sx+tileSize-10, sy-6, "z", ui.Small, colCyan)
		}
	}

	// 4. Hero Sprite (with live armor tier row!)
	heroSheet := as.Heroes[g.Hero.Class]
	if heroSheet != nil {
		hx := g.Hero.Pos.X*tileSize - camX + (tileSize-12*tileScale)/2
		hy := viewTop + g.Hero.Pos.Y*tileSize - camY + tileSize - 15*tileScale
		tierRow := clampInt(g.Hero.ArmorTier(), 0, 5)
		frame := 0
		if int(a.t*2)%3 == 0 {
			frame = 1
		}
		if g.Hero.HasBuff(BuffInvisible) {
			BlitSpriteTint(img, heroSheet, frame*12, tierRow*15, 12, 15, hx, hy, tileScale, g.Hero.FacingLeft, color.RGBA{120, 140, 220, 255}, 145)
		} else {
			BlitSprite(img, heroSheet, frame*12, tierRow*15, 12, 15, hx, hy, tileScale, g.Hero.FacingLeft, 256)
		}
	}

	// 5. Aiming Reticle & Trajectory Preview
	if a.st == sAim {
		pts := lvl.TraceLine(g.Hero.Pos, a.aimPos, true)
		for _, p := range pts {
			px := p.X*tileSize - camX + tileSize/2
			py := viewTop + p.Y*tileSize - camY + tileSize/2
			fillRect(img, px-3, py-3, px+3, py+3, color.RGBA{255, 220, 90, 255})
		}
		ax := a.aimPos.X*tileSize - camX
		ay := viewTop + a.aimPos.Y*tileSize - camY
		strokeRect(img, ax, ay, ax+tileSize, ay+tileSize, colGold)
		strokeRect(img, ax+1, ay+1, ax+tileSize-1, ay+tileSize-1, colGold)
	}

	// 6. Projectiles
	for _, p := range g.projs {
		t := 1.0 - p.Timer/p.MaxT
		x0 := int(p.FromX*tileSize) + tileSize/2 - camX
		y0 := viewTop + int(p.FromY*tileSize) + tileSize/2 - camY
		x1 := int((p.FromX+(p.ToX-p.FromX)*t)*tileSize) + tileSize/2 - camX
		y1 := viewTop + int((p.FromY+(p.ToY-p.FromY)*t)*tileSize) + tileSize/2 - camY
		drawLine(img, x0, y0, x1, y1, p.Col)
	}

	// 7. Floating Combat Numbers
	for _, f := range g.floats {
		progress := 1.0 - f.Timer/f.MaxT
		fx := int(f.X*tileSize) + tileSize/2 - camX
		fy := viewTop + int(f.Y*tileSize) - camY - int(progress*18)
		if fy > viewTop && fy < viewTop+viewH-12 {
			shadowTextCenter(s, fx, fy, f.Text, ui.Small, f.Col)
		}
	}

	// 8. Damage screen edge vignette
	if g.hurtT > 0 {
		alpha := uint32(math.Min(140, g.hurtT/0.28*140))
		blendRect(img, 0, viewTop, ui.W, viewTop+5, g.flashCol, alpha)
		blendRect(img, 0, viewTop+viewH-5, ui.W, viewTop+viewH, g.flashCol, alpha)
		blendRect(img, 0, viewTop, 5, viewTop+viewH, g.flashCol, alpha)
		blendRect(img, ui.W-5, viewTop, ui.W, viewTop+viewH, g.flashCol, alpha)
	}

	// 9. Active Boss Health Banner
	for _, m := range lvl.Mobs {
		if m.Boss && m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
			bx, by, bw, bh := 170, viewTop+6, 300, 22
			blendRect(img, bx, by, bx+bw, by+bh, color.RGBA{18, 12, 22, 255}, 215)
			strokeRect(img, bx, by, bx+bw, by+bh, colRed)
			fill := max(0, (bw-4)*m.HP/max(1, m.MaxHP))
			fillRect(img, bx+2, by+bh-6, bx+2+fill, by+bh-2, colHPFill)
			label := fmt.Sprintf("%s  %d/%d", m.Name, m.HP, m.MaxHP)
			if m.Invuln {
				label += " [SHIELDED]"
			}
			s.TextCenter(bx+bw/2, by+2, label, ui.Small, colWhite)
			break
		}
	}

	// 10. Top & Bottom HUD
	a.drawTopHUD()
	a.drawBottomHUD()
}

func tileSheetIndex(lvl *Level, x, y int, t Tile) int {
	switch t {
	case TileWall, TileSecretDoor:
		if y+1 < lvl.Height && !lvl.TileAt(x, y+1).IsWallLike() {
			return TSRaisedWall
		}
		return TSFlatWall
	case TileWallDeco:
		if y+1 < lvl.Height && !lvl.TileAt(x, y+1).IsWallLike() {
			return TSRaisedWallDeco
		}
		return TSFlatWallDeco
	case TileBookshelf:
		return TSRaisedBookshelf
	case TileFloor:
		if (x*7+y*13)%11 == 0 {
			return TSFloorDeco
		}
		return TSFloor
	case TileFloorSP:
		return TSFloorSP
	case TileGrass, TileHighGrass, TileFurrowedGrass:
		return TSGrass
	case TileEmbers:
		return TSEmbers
	case TileDoor:
		return TSFlatDoor
	case TileOpenDoor:
		return TSFlatDoorOpen
	case TileLockedDoor:
		return TSFlatDoorLocked
	case TileEntrance:
		return TSEntrance
	case TileExit:
		return TSExit
	case TileLockedExit:
		return TSLockedExit
	case TilePedestal:
		return TSPedestal
	case TileWell:
		return TSWell
	case TileEmptyWell:
		return TSEmptyWell
	case TileAlchemy:
		return TSFlatAlchemy
	case TileStatue:
		return TSFlatStatue
	case TileChasm:
		return TSChasm
	default:
		return TSFloor
	}
}

func trapSpriteIndex(tr *Trap) int {
	// terrain_features.png: row = shape (0..4), col = color (0..7; 8=inactive grey)
	if !tr.Active {
		return 8
	}
	switch tr.Kind {
	case TrapDart:
		return 0 + 16*0
	case TrapFire:
		return 1 + 16*1
	case TrapFrost:
		return 4 + 16*1
	case TrapToxic:
		return 3 + 16*2
	case TrapParalytic:
		return 2 + 16*2
	case TrapAlarm:
		return 0 + 16*3
	case TrapTeleport:
		return 5 + 16*0
	case TrapGripping:
		return 7 + 16*0
	case TrapLightning:
		return 4 + 16*3
	case TrapDisintegration:
		return 5 + 16*3
	default:
		return 0
	}
}

func (a *app) drawTopHUD() {
	s := a.scr
	img := s.RGBA
	g := a.game
	h := &g.Hero
	lvl := g.curLevel()

	fillRect(img, 0, 0, ui.W, hudTopH, colHudBg)
	fillRect(img, 0, hudTopH-1, ui.W, hudTopH, colHudLine)

	// Mini hero icon
	if hs := a.assets.Heroes[h.Class]; hs != nil {
		BlitSprite(img, hs, 0, clampInt(h.ArmorTier(), 0, 5)*15, 12, 15, 8, 5, 2, false, 256)
	}

	// HP bar + Shield overlay
	maxHP := h.EffectiveMaxHP()
	bx, by, bw, bh := 38, 6, 148, 17
	fillRect(img, bx, by, bx+bw, by+bh, colHPBack)
	hpW := clampInt(bw*h.HP/max(1, maxHP), 0, bw)
	fillRect(img, bx, by, bx+hpW, by+bh, colHPFill)
	if h.Shield > 0 {
		shW := clampInt(bw*h.Shield/max(1, maxHP), 2, bw)
		fillRect(img, bx, by+bh-3, bx+shW, by+bh, colShield)
	}
	strokeRect(img, bx, by, bx+bw, by+bh, colHudLine)
	hpTxt := fmt.Sprintf("HP %d/%d", h.HP, maxHP)
	if h.Shield > 0 {
		hpTxt = fmt.Sprintf("%d+%d/%d", h.HP, h.Shield, maxHP)
	}
	s.Text(bx+6, by, hpTxt, ui.Small, colWhite)

	// XP thin bar underneath HP
	xpW := clampInt(bw*h.XP/max(1, h.XPToNext()), 0, bw)
	fillRect(img, bx, by+bh+4, bx+bw, by+bh+8, color.RGBA{38, 34, 48, 255})
	fillRect(img, bx, by+bh+4, bx+xpW, by+bh+8, colXPFill)

	// Core hero stats (generous horizontal spacing for pixel font)
	s.Text(196, 3, fmt.Sprintf("LV %d", h.Level), ui.Small, colWhite)
	s.Text(196, 21, fmt.Sprintf("STR %d", h.EffectiveSTR()), ui.Small, colMuted)

	s.Text(286, 3, fmt.Sprintf("G %d", h.Gold), ui.Small, colGold)
	s.Text(286, 21, fmt.Sprintf("DEW %d", h.Waterskin.Charges), ui.Small, colCyan)

	// Hunger & active buff badges
	pillX := 384
	if h.Hunger >= HungerStarving {
		drawPill(s, pillX, 11, "STARVE", colRed)
		pillX += 84
	} else if h.Hunger >= HungerHungry {
		drawPill(s, pillX, 11, "HUNGRY", colWarn)
		pillX += 84
	}
	for b, turns := range h.Buffs {
		if turns > 0 && pillX < 448 {
			drawPill(s, pillX, 11, fmt.Sprintf("%s:%d", b.ShortLabel(), turns), b.Color())
			pillX += 88
			break
		}
	}

	// Depth & Region on top right
	s.TextRight(ui.W-8, 3, fmt.Sprintf("DEPTH %d", g.Depth), ui.Small, lvl.Region.Accent())
	s.TextRight(ui.W-8, 21, lvl.Region.Name(), ui.Small, colMuted)
}

func drawPill(s *ui.Screen, x, y int, label string, c color.RGBA) {
	w := len(label)*11 + 10
	fillRect(s.RGBA, x, y, x+w, y+20, color.RGBA{32, 28, 44, 255})
	strokeRect(s.RGBA, x, y, x+w, y+20, c)
	s.Text(x+5, y+1, label, ui.Small, c)
}

func (a *app) drawBottomHUD() {
	s := a.scr
	img := s.RGBA
	g := a.game
	top := ui.H - hudBotH

	fillRect(img, 0, top, ui.W, ui.H, colHudBg)
	fillRect(img, 0, top, ui.W, top+1, colHudLine)

	if a.st == sAim {
		lvl := g.curLevel()
		info := fmt.Sprintf("AIM %s (%d,%d)", a.aimLabel, a.aimPos.X, a.aimPos.Y)
		if m := lvl.MobAt(a.aimPos.X, a.aimPos.Y); m != nil && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
			info = fmt.Sprintf("TARGET: %s  HP %d/%d", m.Name, m.HP, m.MaxHP)
		}
		s.Text(10, top+6, ui.Fit(ui.Small, info, ui.W-20), ui.Small, colGold)
		s.Text(10, top+38, "D-Pad:Aim  L/R:Next  A/X:Fire  B:Cancel", ui.Small, colMuted)
		return
	}

	// Two-line combat log
	n := len(g.Log)
	if n >= 2 {
		l1 := g.Log[n-2]
		s.Text(10, top+4, ui.Fit(ui.Small, l1.Text, ui.W-20), ui.Small, softColor(ToneColor(l1.Tone)))
	}
	if n >= 1 {
		l2 := g.Log[n-1]
		s.Text(10, top+23, ui.Fit(ui.Small, l2.Text, ui.W-20), ui.Small, ToneColor(l2.Tone))
	}

	// Contextual bottom button hint bar
	fillRect(img, 0, ui.H-22, ui.W, ui.H, color.RGBA{14, 12, 20, 255})
	actLabel := a.contextActionLabel()
	xLabel := a.quickActionLabel()
	hints := fmt.Sprintf("A:%s B:Bag X:%s Y:Find L:Dew R:Aim SEL:Map", actLabel, xLabel)
	s.Text(8, ui.H-20, ui.Fit(ui.Small, hints, ui.W-16), ui.Small, colMuted)
}

func softColor(c color.RGBA) color.RGBA {
	return color.RGBA{
		R: uint8(int(c.R)*7/10 + 38),
		G: uint8(int(c.G)*7/10 + 38),
		B: uint8(int(c.B)*7/10 + 44),
		A: 255,
	}
}

func dimColor(c color.RGBA) color.RGBA {
	return color.RGBA{c.R * 3 / 4, c.G * 3 / 4, c.B * 3 / 4, 255}
}

func (a *app) contextActionLabel() string {
	g := a.game
	lvl := g.curLevel()
	idx := lvl.Idx(g.Hero.Pos.X, g.Hero.Pos.Y)
	if _, ok := lvl.Chests[idx]; ok {
		return "Chest"
	}
	if len(lvl.Items[idx]) > 0 {
		return "Pick"
	}
	if lvl.Shopkeeper != nil && g.Hero.Pos.DistCheb(*lvl.Shopkeeper) <= 1 {
		return "Shop"
	}
	switch lvl.TileAt(g.Hero.Pos.X, g.Hero.Pos.Y) {
	case TileExit:
		return "Descend"
	case TileEntrance:
		return "Ascend"
	case TileWell:
		return "Drink"
	case TileAlchemy:
		return "Brew"
	default:
		return "Wait"
	}
}

func (a *app) quickActionLabel() string {
	g := a.game
	if g.QuickIdx >= 0 && g.QuickIdx < len(g.Hero.Bag) {
		it := g.Hero.Bag[g.QuickIdx]
		switch it.Cat {
		case CatWand:
			return fmt.Sprintf("Wand[%d]", it.Charges)
		case CatMissile:
			return fmt.Sprintf("Throw(%d)", it.Qty)
		default:
			return "Quick"
		}
	}
	switch g.Hero.Class {
	case ClassMage:
		if g.Hero.Weapon != nil && g.Hero.Weapon.Weapon == WepMagesStaff {
			return fmt.Sprintf("Staff[%d]", g.Hero.Weapon.Charges)
		}
	case ClassRogue:
		if g.Hero.Artifact != nil {
			return fmt.Sprintf("Cloak[%d]", g.Hero.Artifact.Charges)
		}
	case ClassHuntress:
		return "Bow"
	case ClassWarrior:
		return "Dew"
	}
	return "Dew"
}

// ---- Title Screen ----

func (a *app) drawTitle() {
	s := a.scr
	img := s.RGBA

	// Dark dungeon tiled backdrop
	tiles := a.assets.Tiles[RegionSewers]
	for y := 0; y < ui.H; y += tileSize {
		for x := 0; x < ui.W; x += tileSize {
			ti := TSFlatWall
			if y > 90 && y < 390 && x > 40 && x < ui.W-40 {
				ti = TSFloor
			}
			BlitTile(img, tiles, ti, x, y, tileScale, 72)
		}
	}
	blendRect(img, 0, 0, ui.W, ui.H, color.RGBA{10, 8, 18, 255}, 150)

	// Center Amulet + Title
	if a.assets.Amulet != nil {
		bob := int(math.Sin(a.t*3) * 4)
		BlitSprite(img, a.assets.Amulet, 0, 0, 32, 32, ui.W/2-32, 34+bob, 2, false, 256)
	}
	shadowTextCenter(s, ui.W/2, 108, "SHATTERED PIXEL DUNGEON", ui.Title, colGold)
	shadowTextCenter(s, ui.W/2, 148, "Miyoo Mini  •  26 Floors  •  5 Regions", ui.Small, colMuted)

	// Menu buttons
	opts := a.titleOptions()
	startY := 196
	for i, opt := range opts {
		ry := startY + i*48
		r0, r1 := 180, ui.W-180
		bg := colPanelBg
		border := colHudLine
		txtCol := colWhite
		if i == a.menuIdx {
			bg = colPanelSel
			border = colGold
			txtCol = colGold
		}
		fillRect(img, r0, ry, r1, ry+38, bg)
		strokeRect(img, r0, ry, r1, ry+38, border)
		s.TextCenter(ui.W/2, ry+9, opt, ui.Body, txtCol)
	}

	// Decorative hero quartet along the bottom
	for c := 0; c < 4; c++ {
		if hs := a.assets.Heroes[c]; hs != nil {
			BlitSprite(img, hs, (int(a.t*2+float64(c))%2)*12, c*15, 12, 15, 175+c*90, 404, 2, false, 220)
		}
	}

	s.TextCenter(ui.W/2, ui.H-24, "D-Pad: Choose   A: Select   B: Quit", ui.Small, colDimText)
}

// ---- Hero Class Selection Screen ----

func (a *app) drawClassSelect() {
	s := a.scr
	img := s.RGBA
	fillRect(img, 0, 0, ui.W, ui.H, colBgDark)

	shadowTextCenter(s, ui.W/2, 20, "CHOOSE YOUR HERO", ui.Title, colGold)

	classes := []HeroClass{ClassWarrior, ClassMage, ClassRogue, ClassHuntress}
	cardW := 142
	gap := 10
	startX := (ui.W - (4*cardW + 3*gap)) / 2
	for i, cls := range classes {
		x0 := startX + i*(cardW+gap)
		y0 := 74
		y1 := 248
		bg := colPanelBg
		border := colHudLine
		if i == a.classIdx {
			bg = colPanelSel
			border = colGold
		}
		fillRect(img, x0, y0, x0+cardW, y1, bg)
		strokeRect(img, x0, y0, x0+cardW, y1, border)
		if i == a.classIdx {
			strokeRect(img, x0+1, y0+1, x0+cardW-1, y1-1, border)
		}

		// Hero sprite in Cloth Armor (row 1) at 4x scale (48x60)
		if hs := a.assets.Heroes[cls]; hs != nil {
			frame := 0
			if i == a.classIdx {
				frame = int(a.t*4) % 2
			}
			BlitSprite(img, hs, frame*12, 15, 12, 15, x0+(cardW-48)/2, y0+24, 4, false, 256)
		}
		s.TextCenter(x0+cardW/2, y0+102, cls.Name(), ui.Body, colWhite)
		perk := []string{"Seal", "Staff", "Cloak", "Bow"}[i]
		s.TextCenter(x0+cardW/2, y0+134, perk, ui.Small, colCyan)
	}

	// Selected class detail panel
	sel := classes[a.classIdx]
	fillRect(img, 24, 268, ui.W-24, 418, colPanelBg)
	strokeRect(img, 24, 268, ui.W-24, 418, colHudLine)
	s.Text(40, 282, sel.Name(), ui.Body, colGold)
	s.Text(40, 316, ui.Fit(ui.Small, sel.Tagline(), ui.W-80), ui.Small, colWhite)
	s.Text(40, 348, "Starting Gear:", ui.Small, colMuted)
	s.Text(40, 372, ui.Fit(ui.Small, sel.StartingGearDesc(), ui.W-80), ui.Small, colGreen)

	s.TextCenter(ui.W/2, ui.H-30, "Left/Right: Class   A: Start   B: Back", ui.Small, colMuted)
}

// ---- Inventory / Backpack Overlay ----

type bagRow struct {
	Label string
	Slot  int // -1=Weapon, -2=Armor, -3=Ring, -4=Artifact, -5=Bow, -6=Waterskin, >=0=Bag index
	Item  Item
	Eq    bool
}

func (a *app) buildBagRows() []bagRow {
	g := a.game
	h := &g.Hero
	var rows []bagRow
	if h.Weapon != nil {
		rows = append(rows, bagRow{Label: "[W] " + h.Weapon.Name(&g.Ident), Slot: -1, Item: *h.Weapon, Eq: true})
	}
	if h.Armor != nil {
		rows = append(rows, bagRow{Label: "[A] " + h.Armor.Name(&g.Ident), Slot: -2, Item: *h.Armor, Eq: true})
	}
	if h.Ring != nil {
		rows = append(rows, bagRow{Label: "[R] " + h.Ring.Name(&g.Ident), Slot: -3, Item: *h.Ring, Eq: true})
	}
	if h.Artifact != nil {
		rows = append(rows, bagRow{Label: "[C] " + h.Artifact.Name(&g.Ident), Slot: -4, Item: *h.Artifact, Eq: true})
	}
	if h.Bow != nil {
		rows = append(rows, bagRow{Label: "[B] " + h.Bow.Name(&g.Ident), Slot: -5, Item: *h.Bow, Eq: true})
	}
	rows = append(rows, bagRow{Label: "[D] " + h.Waterskin.Name(&g.Ident), Slot: -6, Item: h.Waterskin, Eq: true})
	for i, it := range h.Bag {
		prefix := "    "
		if i == g.QuickIdx {
			prefix = "[X] "
		}
		rows = append(rows, bagRow{Label: prefix + it.Name(&g.Ident), Slot: i, Item: it})
	}
	return rows
}

func (a *app) drawBagOverlay(title string, hint string) {
	s := a.scr
	img := s.RGBA
	g := a.game

	a.drawDungeonView()
	blendRect(img, 0, 0, ui.W, ui.H, color.RGBA{6, 5, 12, 255}, 190)

	x0, y0, x1, y1 := 40, 26, ui.W-40, ui.H-26
	fillRect(img, x0, y0, x1, y1, colPanelBg)
	strokeRect(img, x0, y0, x1, y1, colGold)

	s.Text(x0+16, y0+10, title, ui.Body, colGold)
	s.TextRight(x1-16, y0+14, fmt.Sprintf("Bag %d/%d   Gold %d", len(g.Hero.Bag), MaxBagSize, g.Hero.Gold), ui.Small, colMuted)
	fillRect(img, x0+10, y0+40, x1-10, y0+41, colHudLine)

	rows := a.buildBagRows()
	if a.bagIdx >= len(rows) {
		a.bagIdx = max(0, len(rows)-1)
	}

	maxVis := 9
	scroll := 0
	if a.bagIdx >= maxVis {
		scroll = a.bagIdx - maxVis + 1
	}

	rowY := y0 + 48
	rowH := 32
	for i := scroll; i < min(len(rows), scroll+maxVis); i++ {
		r := rows[i]
		ry := rowY + (i-scroll)*rowH
		if i == a.bagIdx {
			fillRect(img, x0+12, ry, x1-12, ry+rowH-2, colPanelSel)
			strokeRect(img, x0+12, ry, x1-12, ry+rowH-2, colGold)
		}
		BlitItem(img, a.assets.Items, r.Item.Sprite(&g.Ident), x0+18, ry+2, 2, 256)
		tc := colWhite
		if r.Eq {
			tc = colCyan
		}
		if r.Item.Identified && r.Item.Cursed {
			tc = colRed
		}
		s.Text(x0+56, ry+7, ui.Fit(ui.Small, r.Label, x1-x0-74), ui.Small, tc)
	}

	// Selected item description footer
	footY := y1 - 74
	fillRect(img, x0+10, footY, x1-10, footY+1, colHudLine)
	if len(rows) > 0 {
		sel := rows[a.bagIdx]
		s.Text(x0+16, footY+8, ui.Fit(ui.Small, sel.Item.Detail(&g.Ident), x1-x0-32), ui.Small, colWhite)
	}
	s.Text(x0+16, y1-26, ui.Fit(ui.Small, hint, x1-x0-32), ui.Small, colMuted)
}

// ---- Shop Overlay ----

func (a *app) drawShopOverlay() {
	s := a.scr
	img := s.RGBA
	g := a.game
	lvl := g.curLevel()

	a.drawDungeonView()
	blendRect(img, 0, 0, ui.W, ui.H, color.RGBA{6, 5, 12, 255}, 190)

	x0, y0, x1, y1 := 56, 36, ui.W-56, ui.H-36
	fillRect(img, x0, y0, x1, y1, colPanelBg)
	strokeRect(img, x0, y0, x1, y1, colGold)

	s.Text(x0+16, y0+12, "DUNGEON SHOPKEEPER", ui.Body, colGold)
	s.TextRight(x1-16, y0+16, fmt.Sprintf("Your Gold: %d", g.Hero.Gold), ui.Small, colGold)
	fillRect(img, x0+10, y0+42, x1-10, y0+43, colHudLine)

	if len(lvl.ShopStock) == 0 {
		s.TextCenter(ui.W/2, ui.H/2-12, "Sold out! Safe travels, adventurer.", ui.Body, colMuted)
	} else {
		if a.shopIdx >= len(lvl.ShopStock) {
			a.shopIdx = len(lvl.ShopStock) - 1
		}
		for i, si := range lvl.ShopStock {
			ry := y0 + 50 + i*33
			if i == a.shopIdx {
				fillRect(img, x0+12, ry, x1-12, ry+30, colPanelSel)
				strokeRect(img, x0+12, ry, x1-12, ry+30, colGold)
			}
			BlitItem(img, a.assets.Items, si.Item.Sprite(&g.Ident), x0+18, ry, 2, 256)
			s.Text(x0+56, ry+7, ui.Fit(ui.Small, si.Item.Name(&g.Ident), 320), ui.Small, colWhite)
			pc := colGold
			if g.Hero.Gold < si.Price {
				pc = colRed
			}
			s.TextRight(x1-20, ry+7, fmt.Sprintf("%d g", si.Price), ui.Small, pc)
		}
	}
	s.Text(x0+16, y1-26, "D-Pad: Browse   A: Buy Item   B: Leave Shop", ui.Small, colMuted)
}

// ---- Minimap Overlay ----

func (a *app) drawMinimapOverlay() {
	s := a.scr
	img := s.RGBA
	g := a.game
	lvl := g.curLevel()

	a.drawDungeonView()
	blendRect(img, 0, 0, ui.W, ui.H, color.RGBA{6, 5, 12, 255}, 205)

	cell := 11
	mw := lvl.Width * cell
	mh := lvl.Height * cell
	ox := (ui.W - mw) / 2
	oy := (ui.H-mh)/2 + 8

	fillRect(img, ox-12, oy-36, ox+mw+12, oy+mh+34, colPanelBg)
	strokeRect(img, ox-12, oy-36, ox+mw+12, oy+mh+34, lvl.Region.Accent())
	s.TextCenter(ui.W/2, oy-28, fmt.Sprintf("FLOOR MAP — DEPTH %d (%s)", g.Depth, lvl.Region.Name()), ui.Small, colGold)

	for y := 0; y < lvl.Height; y++ {
		for x := 0; x < lvl.Width; x++ {
			idx := lvl.Idx(x, y)
			if !lvl.Visited[idx] {
				continue
			}
			var c color.RGBA
			t := lvl.Tiles[idx]
			switch {
			case t.IsWallLike():
				c = color.RGBA{74, 70, 86, 255}
			case t == TileWater:
				c = color.RGBA{46, 98, 152, 255}
			case t == TileHighGrass || t == TileGrass:
				c = color.RGBA{56, 126, 68, 255}
			case t == TileDoor || t == TileOpenDoor:
				c = color.RGBA{176, 122, 62, 255}
			case t == TileLockedDoor:
				c = colGold
			case t == TileEntrance:
				c = colCyan
			case t == TileExit || t == TileLockedExit:
				c = colGreen
			case t == TileWell:
				c = color.RGBA{90, 220, 255, 255}
			default:
				c = color.RGBA{118, 114, 128, 255}
			}
			if !lvl.Visible[idx] {
				c = dimColor(c)
			}
			fillRect(img, ox+x*cell, oy+y*cell, ox+(x+1)*cell-1, oy+(y+1)*cell-1, c)
			if len(lvl.Items[idx]) > 0 || len(lvl.Chests[idx]) > 0 {
				fillRect(img, ox+x*cell+3, oy+y*cell+3, ox+x*cell+8, oy+y*cell+8, colGold)
			}
		}
	}
	// Draw visible mobs
	for _, m := range lvl.Mobs {
		if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
			fillRect(img, ox+m.Pos.X*cell+2, oy+m.Pos.Y*cell+2, ox+m.Pos.X*cell+9, oy+m.Pos.Y*cell+9, colRed)
		}
	}
	// Draw hero
	fillRect(img, ox+g.Hero.Pos.X*cell+1, oy+g.Hero.Pos.Y*cell+1, ox+g.Hero.Pos.X*cell+10, oy+g.Hero.Pos.Y*cell+10, colWhite)

	s.TextCenter(ui.W/2, oy+mh+10, "You:Wht  Up:Cyn  Dn:Grn  Foe:Red  B:Close", ui.Small, colMuted)
}

// ---- Pause / Character Menu Overlay ----

func (a *app) drawPauseOverlay() {
	s := a.scr
	img := s.RGBA
	g := a.game
	h := &g.Hero

	a.drawDungeonView()
	blendRect(img, 0, 0, ui.W, ui.H, color.RGBA{6, 5, 12, 255}, 195)

	x0, y0, x1, y1 := 120, 46, ui.W-120, ui.H-46
	fillRect(img, x0, y0, x1, y1, colPanelBg)
	strokeRect(img, x0, y0, x1, y1, colGold)

	s.TextCenter(ui.W/2, y0+14, fmt.Sprintf("%s — Level %d", h.Class.Name(), h.Level), ui.Body, colGold)
	s.TextCenter(ui.W/2, y0+44, fmt.Sprintf("Depth %d (%s)  •  Turns %d  •  Kills %d", g.Depth, g.curLevel().Region.Name(), g.Turns, g.Kills), ui.Small, colMuted)
	s.TextCenter(ui.W/2, y0+66, fmt.Sprintf("HP %d/%d   STR %d   Gold %d   Score %d", h.HP, h.EffectiveMaxHP(), h.EffectiveSTR(), h.Gold, g.Score()), ui.Small, colWhite)

	opts := []string{"Resume Game", "Controls Guide", "Save & Title Screen", "Abandon Run"}
	for i, opt := range opts {
		ry := y0 + 108 + i*48
		bg := color.RGBA{34, 30, 48, 255}
		border := colHudLine
		tc := colWhite
		if i == a.pauseIdx {
			bg = colPanelSel
			border = colGold
			tc = colGold
		}
		fillRect(img, x0+46, ry, x1-46, ry+38, bg)
		strokeRect(img, x0+46, ry, x1-46, ry+38, border)
		s.TextCenter(ui.W/2, ry+9, opt, ui.Body, tc)
	}
	s.TextCenter(ui.W/2, y1-24, "D-Pad: Choose   A: Select   B/START: Resume", ui.Small, colDimText)
}

// ---- Controls Help & Hall of Fame ----

func (a *app) drawControlsScreen() {
	s := a.scr
	img := s.RGBA
	fillRect(img, 0, 0, ui.W, ui.H, colBgDark)
	fillRect(img, 36, 26, ui.W-36, ui.H-26, colPanelBg)
	strokeRect(img, 36, 26, ui.W-36, ui.H-26, colGold)

	s.TextCenter(ui.W/2, 40, "MIYOO CONTROLS GUIDE", ui.Body, colGold)
	lines := [][2]string{
		{"D-Pad", "Move, open doors, melee attack"},
		{"A", "Pick up, stairs, chest, well, wait"},
		{"B", "Backpack & Equipment / Cancel"},
		{"X", "Quick Action (Staff/Cloak/Bow/Slot)"},
		{"Y", "Search for traps & secret doors"},
		{"L1/L2", "Drink from Dew Waterskin"},
		{"R1/R2", "Aim / Inspect (L/R cycles foes)"},
		{"SELECT", "Toggle full-floor Minimap"},
		{"START", "Pause menu & character stats"},
		{"MENU", "Auto-save and return to Title"},
	}
	for i, ln := range lines {
		y := 86 + i*32
		s.Text(54, y, ln[0], ui.Small, colGold)
		s.Text(146, y, ui.Fit(ui.Small, ln[1], ui.W-36-146-12), ui.Small, colWhite)
	}
	s.TextCenter(ui.W/2, ui.H-50, "Press A or B to return", ui.Small, colMuted)
}

func (a *app) drawRankingsScreen() {
	s := a.scr
	img := s.RGBA
	fillRect(img, 0, 0, ui.W, ui.H, colBgDark)
	fillRect(img, 36, 26, ui.W-36, ui.H-26, colPanelBg)
	strokeRect(img, 36, 26, ui.W-36, ui.H-26, colGold)

	s.TextCenter(ui.W/2, 40, "HALL OF FAME", ui.Body, colGold)
	recs := LoadRankings(a.dir)
	if len(recs) == 0 {
		s.TextCenter(ui.W/2, ui.H/2-12, "No completed runs yet. Enter the dungeon!", ui.Body, colMuted)
	} else {
		for i, r := range recs {
			if i >= 8 {
				break
			}
			y := 86 + i*40
			badge := fmt.Sprintf("#%d  %s  LV%d  D%d  Score %d", i+1, r.Class.Name(), r.Level, r.Depth, r.Score)
			tc := colWhite
			if r.Victory {
				tc = colGold
				badge = "* " + badge
			}
			s.Text(58, y, badge, ui.Small, tc)
			s.Text(58, y+16, ui.Fit(ui.Small, r.Cause, ui.W-120), ui.Small, colMuted)
		}
	}
	s.TextCenter(ui.W/2, ui.H-50, "Press A or B to return", ui.Small, colMuted)
}

// ---- Game Over / Victory Screen ----

func (a *app) drawEndScreen() {
	s := a.scr
	img := s.RGBA
	g := a.game

	a.drawDungeonView()
	blendRect(img, 0, 0, ui.W, ui.H, color.RGBA{8, 6, 14, 255}, 210)

	x0, y0, x1, y1 := 96, 68, ui.W-96, ui.H-68
	fillRect(img, x0, y0, x1, y1, colPanelBg)
	border := colRed
	title := "YOU DIED"
	titleCol := colRed
	if g.Victory {
		border = colGold
		title = "VICTORY!"
		titleCol = colGold
	}
	strokeRect(img, x0, y0, x1, y1, border)
	strokeRect(img, x0+1, y0+1, x1-1, y1-1, border)

	if g.Victory && a.assets.Amulet != nil {
		BlitSprite(img, a.assets.Amulet, 0, 0, 32, 32, ui.W/2-32, y0+18, 2, false, 256)
		shadowTextCenter(s, ui.W/2, y0+92, title, ui.Title, titleCol)
		s.TextCenter(ui.W/2, y0+136, "You claimed the Amulet of Yendor!", ui.Body, colWhite)
	} else {
		shadowTextCenter(s, ui.W/2, y0+36, title, ui.Title, titleCol)
		s.TextCenter(ui.W/2, y0+94, ui.Fit(ui.Small, g.DeathCause, x1-x0-32), ui.Small, colWhite)
	}

	s.TextCenter(ui.W/2, y0+176, fmt.Sprintf("%s  •  Hero Level %d  •  Deepest Floor %d", g.Hero.Class.Name(), g.Hero.Level, g.MaxDepth), ui.Small, colCyan)
	s.TextCenter(ui.W/2, y0+202, fmt.Sprintf("Enemies Slain: %d   Gold: %d   Turns: %d", g.Kills, g.Hero.Gold, g.Turns), ui.Small, colMuted)
	shadowTextCenter(s, ui.W/2, y0+236, fmt.Sprintf("FINAL SCORE: %d", g.Score()), ui.Body, colGold)

	s.TextCenter(ui.W/2, y1-36, "A: Play Again     B: Title Screen", ui.Body, colWhite)
}
