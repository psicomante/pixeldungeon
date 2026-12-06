// Shattered Pixel Dungeon port for Miyoo Mini / Mini Plus (go-miyoolib).
//
// Based on Shattered Pixel Dungeon by Evan Debenham
// (https://github.com/00-Evan/shattered-pixel-dungeon) and the original
// Pixel Dungeon by Oleg Dolya / Watabou
// (https://github.com/watabou/pixel-dungeon), licensed under GNU GPLv3.
//
//	pixeldungeon            launch the game on the Miyoo framebuffer
//	pixeldungeon -seed 42   deterministic dungeon seed
//	pixeldungeon -version   print the version
package main

import (
	"flag"
	"log"
	"math"
	"time"

	"github.com/psicomante/go-miyoolib/appdir"
	"github.com/psicomante/go-miyoolib/ui"
	"github.com/psicomante/go-miyoolib/version"
)

const fps = 25

type screenState int

const (
	sTitle screenState = iota
	sClassSelect
	sPlay
	sAim
	sBag
	sPickItem
	sShop
	sMinimap
	sPause
	sControls
	sRankings
	sOver
)

type app struct {
	scr    *ui.Screen
	input  <-chan ui.Event
	dir    string
	assets *Assets
	seed   uint64

	st       screenState
	prevSt   screenState
	game     *Game
	t        float64
	menuIdx  int
	classIdx int
	bagIdx   int
	shopIdx  int
	pauseIdx int

	// Aiming state
	aimPos    Point
	aimItem   *Item
	aimBagIdx int
	aimLabel  string

	// Scroll target picker state
	pickMode      string // "upgrade" or "identify"
	pickScrollIdx int

	recordedEnd bool
}

func main() {
	seedFlag := flag.Uint64("seed", 0, "deterministic RNG seed (0 = random)")
	version.Flag("pixeldungeon")
	flag.Parse()
	version.Note("pixeldungeon")

	scr, err := ui.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer scr.Close()

	a := newApp(scr, ui.Input(), appdir.Dir(), *seedFlag)
	a.run()
}

func newApp(scr *ui.Screen, input <-chan ui.Event, dir string, seed uint64) *app {
	return &app{
		scr:    scr,
		input:  input,
		dir:    dir,
		assets: LoadAssets(),
		seed:   seed,
		st:     sTitle,
	}
}

func (a *app) titleOptions() []string {
	var opts []string
	if HasSave(a.dir) {
		opts = append(opts, "Continue Run")
	}
	opts = append(opts, "New Adventure", "Hall of Fame", "Controls Guide")
	return opts
}

func (a *app) run() {
	tick := time.NewTicker(time.Second / fps)
	defer tick.Stop()
	last := time.Now()
	a.draw()
	for {
		select {
		case ev, ok := <-a.input:
			if !ok {
				a.autoSave()
				return
			}
			if !ev.Pressed {
				continue
			}
			// Allow key repeat only for D-pad navigation; ignore repeat on face buttons
			if ev.Repeat && ev.Button != ui.Up && ev.Button != ui.Down && ev.Button != ui.Left && ev.Button != ui.Right {
				continue
			}
			if !a.handleButton(ev.Button) {
				a.autoSave()
				return
			}
			a.draw()
		case now := <-tick.C:
			dt := math.Min(now.Sub(last).Seconds(), 0.08)
			last = now
			a.t += dt
			if a.game != nil {
				a.game.UpdateVisuals(dt)
				if a.game.dirty {
					a.game.dirty = false
					a.autoSave()
				}
			}
			a.draw()
		}
	}
}

func (a *app) autoSave() {
	if a.game != nil && !a.game.Over {
		if err := SaveGame(a.dir, a.game); err != nil {
			log.Printf("saving run: %v", err)
		}
	}
}

func (a *app) checkEndState() {
	if a.game != nil && a.game.Over && a.st != sOver {
		a.st = sOver
		if !a.recordedEnd {
			a.recordedEnd = true
			SaveRanking(a.dir, a.game)
			DeleteSave(a.dir)
		}
	}
}

func (a *app) handleButton(btn ui.Button) bool {
	switch a.st {
	case sTitle:
		opts := a.titleOptions()
		switch btn {
		case ui.Up:
			a.menuIdx = (a.menuIdx + len(opts) - 1) % len(opts)
		case ui.Down:
			a.menuIdx = (a.menuIdx + 1) % len(opts)
		case ui.A, ui.Start:
			choice := opts[a.menuIdx]
			switch choice {
			case "Continue Run":
				if g, err := LoadGame(a.dir); err == nil {
					a.game = g
					a.recordedEnd = false
					a.st = sPlay
				} else {
					a.st = sClassSelect
				}
			case "New Adventure":
				a.st = sClassSelect
			case "Hall of Fame":
				a.prevSt = sTitle
				a.st = sRankings
			case "Controls Guide":
				a.prevSt = sTitle
				a.st = sControls
			}
		case ui.B, ui.Menu:
			return false
		}

	case sClassSelect:
		switch btn {
		case ui.Left:
			a.classIdx = (a.classIdx + 3) % 4
		case ui.Right:
			a.classIdx = (a.classIdx + 1) % 4
		case ui.A, ui.Start:
			a.game = NewGame(HeroClass(a.classIdx), a.seed)
			a.recordedEnd = false
			a.st = sPlay
			a.autoSave()
		case ui.B, ui.Menu:
			a.st = sTitle
		}

	case sPlay:
		switch btn {
		case ui.Up:
			if a.game.MoveOrAct(0, -1) {
				a.shopIdx = 0
				a.st = sShop
			}
		case ui.Down:
			if a.game.MoveOrAct(0, 1) {
				a.shopIdx = 0
				a.st = sShop
			}
		case ui.Left:
			if a.game.MoveOrAct(-1, 0) {
				a.shopIdx = 0
				a.st = sShop
			}
		case ui.Right:
			if a.game.MoveOrAct(1, 0) {
				a.shopIdx = 0
				a.st = sShop
			}
		case ui.A:
			if a.game.Interact() {
				a.shopIdx = 0
				a.st = sShop
			}
		case ui.B:
			a.bagIdx = 0
			a.st = sBag
		case ui.X:
			a.triggerQuickAction()
		case ui.Y:
			a.game.Search()
		case ui.L1, ui.L2:
			a.game.UseWaterskin()
		case ui.R1, ui.R2:
			a.startDefaultAim()
		case ui.Select:
			a.st = sMinimap
		case ui.Start:
			a.pauseIdx = 0
			a.st = sPause
		case ui.Menu:
			a.autoSave()
			a.st = sTitle
			a.menuIdx = 0
		}
		a.checkEndState()

	case sAim:
		lvl := a.game.curLevel()
		switch btn {
		case ui.Up:
			a.aimPos.Y = max(0, a.aimPos.Y-1)
		case ui.Down:
			a.aimPos.Y = min(lvl.Height-1, a.aimPos.Y+1)
		case ui.Left:
			a.aimPos.X = max(0, a.aimPos.X-1)
		case ui.Right:
			a.aimPos.X = min(lvl.Width-1, a.aimPos.X+1)
		case ui.L1, ui.R1:
			a.cycleAimEnemy()
		case ui.A, ui.X:
			if a.aimItem != nil {
				a.game.FireRanged(a.aimItem, a.aimBagIdx, a.aimPos)
			}
			a.st = sPlay
			a.checkEndState()
		case ui.B, ui.Menu:
			a.st = sPlay
		}

	case sBag:
		rows := a.buildBagRows()
		switch btn {
		case ui.Up:
			if len(rows) > 0 {
				a.bagIdx = (a.bagIdx + len(rows) - 1) % len(rows)
			}
		case ui.Down:
			if len(rows) > 0 {
				a.bagIdx = (a.bagIdx + 1) % len(rows)
			}
		case ui.A:
			if len(rows) > 0 && a.bagIdx < len(rows) {
				r := rows[a.bagIdx]
				switch r.Slot {
				case -1: // Equipped Weapon (Mage's Staff zaps!)
					if a.game.Hero.Weapon != nil && a.game.Hero.Weapon.Weapon == WepMagesStaff {
						a.beginAim(a.game.Hero.Weapon, -1, a.game.Hero.Weapon.Name(&a.game.Ident))
					}
				case -4: // Cloak of Shadows
					a.game.UseCloak()
					a.st = sPlay
				case -5: // Spirit Bow
					if a.game.Hero.Bow != nil {
						a.beginAim(a.game.Hero.Bow, -1, a.game.Hero.Bow.Name(&a.game.Ident))
					}
				case -6: // Waterskin
					a.game.UseWaterskin()
					a.st = sPlay
				default:
					if r.Slot >= 0 {
						it := &a.game.Hero.Bag[r.Slot]
						if it.NeedsTarget() {
							a.beginAim(it, r.Slot, it.Name(&a.game.Ident))
						} else {
							pick := a.game.EquipOrUseBagItem(r.Slot)
							if pick != "" {
								a.pickMode = pick
								a.pickScrollIdx = r.Slot
								a.bagIdx = 0
								a.st = sPickItem
							} else {
								a.st = sPlay
							}
						}
					}
				}
				a.checkEndState()
			}
		case ui.X:
			// Assign selected bag item to X quickslot
			if len(rows) > 0 && a.bagIdx < len(rows) {
				r := rows[a.bagIdx]
				if r.Slot >= 0 {
					if a.game.QuickIdx == r.Slot {
						a.game.QuickIdx = -1
						a.game.log("Quickslot reset to class default.", ToneNormal)
					} else {
						a.game.QuickIdx = r.Slot
						a.game.log("Assigned to X quickslot.", ToneGood)
					}
				}
			}
		case ui.Y:
			if len(rows) > 0 && a.bagIdx < len(rows) && rows[a.bagIdx].Slot >= 0 {
				a.game.DropBagItem(rows[a.bagIdx].Slot)
				a.st = sPlay
				a.checkEndState()
			}
		case ui.B, ui.Menu:
			a.st = sPlay
		}

	case sPickItem:
		rows := a.buildBagRows()
		switch btn {
		case ui.Up:
			if len(rows) > 0 {
				a.bagIdx = (a.bagIdx + len(rows) - 1) % len(rows)
			}
		case ui.Down:
			if len(rows) > 0 {
				a.bagIdx = (a.bagIdx + 1) % len(rows)
			}
		case ui.A:
			if len(rows) > 0 && a.bagIdx < len(rows) {
				slot := rows[a.bagIdx].Slot
				// Map bagRow slot to Game.itemPtrForSlot
				targetSlot := slot
				if slot == -5 {
					targetSlot = -4 // Bow
				}
				ok := false
				if a.pickMode == "upgrade" {
					ok = a.game.ApplyUpgradeScroll(a.pickScrollIdx, targetSlot)
				} else if a.pickMode == "identify" {
					ok = a.game.ApplyIdentifyScroll(a.pickScrollIdx, targetSlot)
				}
				if ok {
					a.st = sPlay
					a.checkEndState()
				}
			}
		case ui.B, ui.Menu:
			a.st = sBag
		}

	case sShop:
		lvl := a.game.curLevel()
		switch btn {
		case ui.Up:
			if len(lvl.ShopStock) > 0 {
				a.shopIdx = (a.shopIdx + len(lvl.ShopStock) - 1) % len(lvl.ShopStock)
			}
		case ui.Down:
			if len(lvl.ShopStock) > 0 {
				a.shopIdx = (a.shopIdx + 1) % len(lvl.ShopStock)
			}
		case ui.A:
			a.game.BuyShopItem(a.shopIdx)
		case ui.B, ui.Menu:
			a.st = sPlay
		}

	case sMinimap:
		if btn == ui.B || btn == ui.Select || btn == ui.A || btn == ui.Menu {
			a.st = sPlay
		}

	case sPause:
		switch btn {
		case ui.Up:
			a.pauseIdx = (a.pauseIdx + 3) % 4
		case ui.Down:
			a.pauseIdx = (a.pauseIdx + 1) % 4
		case ui.A:
			switch a.pauseIdx {
			case 0: // Resume
				a.st = sPlay
			case 1: // Controls
				a.prevSt = sPause
				a.st = sControls
			case 2: // Save & Title
				a.autoSave()
				a.st = sTitle
				a.menuIdx = 0
			case 3: // Abandon Run
				DeleteSave(a.dir)
				a.game = nil
				a.st = sTitle
				a.menuIdx = 0
			}
		case ui.B, ui.Start, ui.Menu:
			a.st = sPlay
		}

	case sControls, sRankings:
		if btn == ui.A || btn == ui.B || btn == ui.Menu {
			a.st = a.prevSt
		}

	case sOver:
		switch btn {
		case ui.A, ui.Start:
			a.st = sClassSelect
		case ui.B, ui.Menu:
			a.st = sTitle
			a.menuIdx = 0
		}
	}
	return true
}

func (a *app) triggerQuickAction() {
	g := a.game
	// Use user-assigned quickslot if valid
	if g.QuickIdx >= 0 && g.QuickIdx < len(g.Hero.Bag) {
		it := &g.Hero.Bag[g.QuickIdx]
		if it.NeedsTarget() {
			a.beginAim(it, g.QuickIdx, it.Name(&g.Ident))
			return
		}
		pick := g.EquipOrUseBagItem(g.QuickIdx)
		if pick != "" {
			a.pickMode = pick
			a.pickScrollIdx = g.QuickIdx
			a.bagIdx = 0
			a.st = sPickItem
		}
		return
	}
	// Class signature default
	switch g.Hero.Class {
	case ClassMage:
		if g.Hero.Weapon != nil && g.Hero.Weapon.Weapon == WepMagesStaff {
			a.beginAim(g.Hero.Weapon, -1, g.Hero.Weapon.Name(&g.Ident))
			return
		}
	case ClassRogue:
		if g.Hero.Artifact != nil {
			g.UseCloak()
			return
		}
	case ClassHuntress:
		if g.Hero.Bow != nil {
			a.beginAim(g.Hero.Bow, -1, g.Hero.Bow.Name(&g.Ident))
			return
		}
	}
	// Fallback: Waterskin heal
	g.UseWaterskin()
}

func (a *app) startDefaultAim() {
	g := a.game
	// Prefer Spirit Bow -> Mage's Staff -> first Wand/Missile in bag -> pure Inspect
	if g.Hero.Bow != nil {
		a.beginAim(g.Hero.Bow, -1, g.Hero.Bow.Name(&g.Ident))
		return
	}
	if g.Hero.Weapon != nil && g.Hero.Weapon.Weapon == WepMagesStaff {
		a.beginAim(g.Hero.Weapon, -1, g.Hero.Weapon.Name(&g.Ident))
		return
	}
	for i := range g.Hero.Bag {
		if g.Hero.Bag[i].NeedsTarget() {
			a.beginAim(&g.Hero.Bag[i], i, g.Hero.Bag[i].Name(&g.Ident))
			return
		}
	}
	a.beginAim(nil, -1, "INSPECT")
}

func (a *app) beginAim(it *Item, bagIdx int, label string) {
	a.aimItem = it
	a.aimBagIdx = bagIdx
	a.aimLabel = label
	a.aimPos = a.nearestVisibleEnemyPos()
	a.st = sAim
}

func (a *app) nearestVisibleEnemyPos() Point {
	g := a.game
	lvl := g.curLevel()
	best := g.Hero.Pos
	bestD := 9999
	for _, m := range lvl.Mobs {
		if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
			d := m.Pos.DistCheb(g.Hero.Pos)
			if d < bestD {
				bestD = d
				best = m.Pos
			}
		}
	}
	if best == g.Hero.Pos {
		// Default 1 tile ahead in facing direction
		nx := clampInt(g.Hero.Pos.X+g.Hero.LastDir.X, 0, lvl.Width-1)
		ny := clampInt(g.Hero.Pos.Y+g.Hero.LastDir.Y, 0, lvl.Height-1)
		return Point{nx, ny}
	}
	return best
}

func (a *app) cycleAimEnemy() {
	g := a.game
	lvl := g.curLevel()
	var vis []Point
	for _, m := range lvl.Mobs {
		if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
			vis = append(vis, m.Pos)
		}
	}
	if len(vis) == 0 {
		return
	}
	for i, p := range vis {
		if p == a.aimPos {
			a.aimPos = vis[(i+1)%len(vis)]
			return
		}
	}
	a.aimPos = vis[0]
}

func (a *app) draw() {
	switch a.st {
	case sTitle:
		a.drawTitle()
	case sClassSelect:
		a.drawClassSelect()
	case sPlay, sAim:
		a.drawDungeonView()
	case sBag:
		a.drawBagOverlay("BACKPACK & EQUIPMENT", "A:Use   X:Quick   Y:Drop   B:Close")
	case sPickItem:
		title := "CHOOSE ITEM TO IDENTIFY"
		if a.pickMode == "upgrade" {
			title = "CHOOSE ITEM TO UPGRADE (+1)"
		}
		a.drawBagOverlay(title, "D-Pad:Choose   A:Confirm   B:Cancel")
	case sShop:
		a.drawShopOverlay()
	case sMinimap:
		a.drawMinimapOverlay()
	case sPause:
		a.drawPauseOverlay()
	case sControls:
		a.drawControlsScreen()
	case sRankings:
		a.drawRankingsScreen()
	case sOver:
		a.drawEndScreen()
	}
	a.scr.Present()
}
