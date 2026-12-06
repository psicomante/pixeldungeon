package main

import (
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/psicomante/go-miyoolib/ui"
)

func TestAssetsLoad(t *testing.T) {
	a := LoadAssets()
	for r := RegionSewers; r <= RegionHalls; r++ {
		if a.Tiles[r] == nil {
			t.Fatalf("missing tile sheet for region %v", r)
		}
		if a.Water[r] == nil {
			t.Fatalf("missing water sheet for region %v", r)
		}
	}
	if a.Terrain == nil || a.Items == nil || a.Shop == nil || a.Amulet == nil {
		t.Fatal("missing core sprite sheets")
	}
	for c := ClassWarrior; c <= ClassHuntress; c++ {
		if a.Heroes[c] == nil {
			t.Fatalf("missing hero sprite sheet for %s", c.Name())
		}
	}
	for k, sh := range a.Mobs {
		if sh == nil {
			t.Fatalf("nil mob sprite sheet for kind %d", k)
		}
	}
}

func TestGenerateAll26Depths(t *testing.T) {
	rng := rand.New(rand.NewPCG(12345, 67890))
	for depth := 1; depth <= MaxDepth; depth++ {
		lvl := GenerateLevel(depth, rng)
		if !lvl.InBounds(lvl.Entrance.X, lvl.Entrance.Y) {
			t.Fatalf("depth %d: invalid entrance %+v", depth, lvl.Entrance)
		}
		if depth < MaxDepth {
			if !lvl.InBounds(lvl.Exit.X, lvl.Exit.Y) {
				t.Fatalf("depth %d: invalid exit %+v", depth, lvl.Exit)
			}
			// Verify BFS reachability from entrance to exit (allowing doors & locked doors)
			if !isReachable(lvl, lvl.Entrance, lvl.Exit) {
				t.Fatalf("depth %d: exit %+v not reachable from entrance %+v", depth, lvl.Exit, lvl.Entrance)
			}
		} else {
			if lvl.AmuletPos == nil {
				t.Fatal("depth 26: missing AmuletPos")
			}
			if !isReachable(lvl, lvl.Entrance, *lvl.AmuletPos) {
				t.Fatal("depth 26: Amulet not reachable from entrance")
			}
		}
		if IsBossDepth(depth) {
			if lvl.TileAt(lvl.Exit.X, lvl.Exit.Y) != TileLockedExit {
				t.Fatalf("boss depth %d: expected TileLockedExit", depth)
			}
			hasBoss := false
			for _, m := range lvl.Mobs {
				if m.Boss {
					hasBoss = true
				}
			}
			if !hasBoss {
				t.Fatalf("boss depth %d: missing boss mob", depth)
			}
		}
		if IsShopDepth(depth) {
			if lvl.Shopkeeper == nil || len(lvl.ShopStock) == 0 {
				t.Fatalf("shop depth %d: expected shopkeeper with stock", depth)
			}
		}
	}
}

func isReachable(lvl *Level, src, dst Point) bool {
	vis := make([]bool, lvl.Width*lvl.Height)
	q := []Point{src}
	vis[lvl.Idx(src.X, src.Y)] = true
	dirs := [4]Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		if cur == dst {
			return true
		}
		for _, d := range dirs {
			np := Point{cur.X + d.X, cur.Y + d.Y}
			if !lvl.InBounds(np.X, np.Y) {
				continue
			}
			idx := lvl.Idx(np.X, np.Y)
			if vis[idx] {
				continue
			}
			tile := lvl.Tiles[idx]
			if !tile.Passable() && tile != TileLockedDoor {
				continue
			}
			vis[idx] = true
			q = append(q, np)
		}
	}
	return false
}

func TestAllHeroClassesAndCombat(t *testing.T) {
	for _, cls := range []HeroClass{ClassWarrior, ClassMage, ClassRogue, ClassHuntress} {
		g := NewGame(cls, 42)
		if g.Hero.Weapon == nil || g.Hero.Armor == nil {
			t.Fatalf("%s: missing starting equipment", cls.Name())
		}
		// Place a rat adjacent to hero and defeat it
		lvl := g.curLevel()
		target := Point{g.Hero.Pos.X + 1, g.Hero.Pos.Y}
		lvl.SetTile(target.X, target.Y, TileFloor)
		rat := NewMob(MobRat, 1, target)
		lvl.Mobs = []*Mob{rat}

		for i := 0; i < 20 && rat.Alive(); i++ {
			g.MoveOrAct(1, 0)
		}
		if rat.Alive() {
			t.Fatalf("%s: failed to kill adjacent rat in 20 turns", cls.Name())
		}
		if g.Kills != 1 {
			t.Fatalf("%s: expected 1 kill, got %d", cls.Name(), g.Kills)
		}
	}
}

func TestUpgradeIdentifyAndPotions(t *testing.T) {
	g := NewGame(ClassMage, 99)
	startSTR := g.Hero.STR
	g.drinkPotion(PotionStrength)
	if g.Hero.STR != startSTR+1 {
		t.Fatalf("expected STR %d, got %d", startSTR+1, g.Hero.STR)
	}
	if !g.Ident.PotionKnown[PotionStrength] {
		t.Fatal("Potion of Strength should be identified after drinking")
	}

	// Mage starts with Scroll of Upgrade at bag index 1
	scrollIdx := -1
	for i, it := range g.Hero.Bag {
		if it.Cat == CatScroll && it.Scroll == ScrollUpgrade {
			scrollIdx = i
			break
		}
	}
	if scrollIdx < 0 {
		t.Fatal("Mage should start with Scroll of Upgrade")
	}
	if !g.ApplyUpgradeScroll(scrollIdx, -1) {
		t.Fatal("failed to apply Scroll of Upgrade to Mage's Staff")
	}
	if g.Hero.Weapon.Level != 1 || g.Hero.Weapon.MaxCharges != 5 {
		t.Fatalf("unexpected upgraded staff state: %+v", g.Hero.Weapon)
	}
}

func TestBossUnlockAndAmuletVictory(t *testing.T) {
	g := NewGame(ClassWarrior, 777)
	g.changeDepth(5)
	lvl := g.curLevel()
	if lvl.TileAt(lvl.Exit.X, lvl.Exit.Y) != TileLockedExit {
		t.Fatal("depth 5 exit should be locked before Goo is defeated")
	}
	for _, m := range lvl.Mobs {
		if m.Boss {
			g.onMobKilled(m)
		}
	}
	if lvl.TileAt(lvl.Exit.X, lvl.Exit.Y) != TileExit {
		t.Fatal("depth 5 exit should unlock after Goo is defeated")
	}

	// Jump to Depth 26 and claim the Amulet of Yendor
	g.changeDepth(26)
	lvl26 := g.curLevel()
	g.Hero.Pos = *lvl26.AmuletPos
	g.Interact()
	if !g.Victory || !g.Over {
		t.Fatal("picking up the Amulet of Yendor should trigger Victory")
	}
}

func TestSaveLoadAndRankings(t *testing.T) {
	dir := t.TempDir()
	g := NewGame(ClassRogue, 31415)
	g.Hero.Gold = 250
	g.changeDepth(3)

	if err := SaveGame(dir, g); err != nil {
		t.Fatalf("SaveGame failed: %v", err)
	}
	if !HasSave(dir) {
		t.Fatal("HasSave returned false after SaveGame")
	}
	loaded, err := LoadGame(dir)
	if err != nil {
		t.Fatalf("LoadGame failed: %v", err)
	}
	if loaded.Depth != 3 || loaded.Hero.Gold != 250 || loaded.Hero.Class != ClassRogue {
		t.Fatalf("loaded game mismatch: depth=%d gold=%d class=%v", loaded.Depth, loaded.Hero.Gold, loaded.Hero.Class)
	}

	loaded.Over = true
	loaded.Victory = true
	SaveRanking(dir, loaded)
	recs := LoadRankings(dir)
	if len(recs) != 1 || !recs[0].Victory || recs[0].Score <= 5000 {
		t.Fatalf("unexpected rankings: %+v", recs)
	}
}

func TestRenderAllScreens(t *testing.T) {
	t.Setenv("MINIDECK_UI_NULL", "1")
	scr, err := ui.Open()
	if err != nil {
		t.Fatalf("ui.Open failed: %v", err)
	}
	defer scr.Close()

	a := newApp(scr, make(chan ui.Event), t.TempDir(), 42)
	a.game = NewGame(ClassHuntress, 42)

	states := []screenState{sTitle, sClassSelect, sPlay, sAim, sBag, sMinimap, sPause, sControls, sRankings, sOver}
	a.beginAim(a.game.Hero.Bow, -1, "Spirit Bow")
	for _, st := range states {
		a.st = st
		a.draw()
	}

	// Optional screenshot dump when PD_DUMP_SCREENS is set
	if outDir := os.Getenv("PD_DUMP_SCREENS"); outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
		savePNG := func(name string) {
			f, err := os.Create(filepath.Join(outDir, name))
			if err != nil {
				t.Fatalf("create %s: %v", name, err)
			}
			defer f.Close()
			if err := png.Encode(f, scr.RGBA); err != nil {
				t.Fatalf("encode %s: %v", name, err)
			}
		}
		a.st = sTitle
		a.draw()
		savePNG("pd-1-title.png")

		a.st = sClassSelect
		a.classIdx = 1
		a.draw()
		savePNG("pd-2-classes.png")

		a.game = NewGame(ClassWarrior, 42)
		a.st = sPlay
		a.draw()
		savePNG("pd-3-sewers.png")

		a.st = sBag
		a.draw()
		savePNG("pd-4-bag.png")

		a.st = sMinimap
		a.draw()
		savePNG("pd-5-minimap.png")

		a.game.changeDepth(5)
		a.game.Hero.Pos = Point{17, 16}
		a.game.recomputeFOV()
		a.st = sPlay
		a.draw()
		savePNG("pd-6-goo-boss.png")
	}
}
