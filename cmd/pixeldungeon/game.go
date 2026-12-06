package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/psicomante/go-miyoolib/atomicfile"
)

const (
	HungerHungry   = 300
	HungerStarving = 450
	MaxBagSize     = 22
)

// Hero holds the player's stats, gear, buffs, and inventory.
type Hero struct {
	Class      HeroClass        `json:"class"`
	Pos        Point            `json:"pos"`
	HP         int              `json:"hp"`
	MaxHP      int              `json:"max_hp"`
	Shield     int              `json:"shield"`
	MaxShield  int              `json:"max_shield"`
	Level      int              `json:"level"`
	XP         int              `json:"xp"`
	STR        int              `json:"str"`
	Gold       int              `json:"gold"`
	Hunger     int              `json:"hunger"`
	Weapon     *Item            `json:"weapon,omitempty"`
	Armor      *Item            `json:"armor,omitempty"`
	Ring       *Item            `json:"ring,omitempty"`
	Artifact   *Item            `json:"artifact,omitempty"`
	Bow        *Item            `json:"bow,omitempty"`
	Waterskin  Item             `json:"waterskin"`
	Bag        []Item           `json:"bag"`
	Buffs      map[BuffKind]int `json:"buffs,omitempty"`
	FacingLeft bool             `json:"facing_left"`
	LastDir    Point            `json:"last_dir"`
	RegenAcc   float64          `json:"regen_acc"`
	ShieldAcc  float64          `json:"shield_acc"`
}

func (h *Hero) XPToNext() int {
	return 5 + h.Level*5
}

func (h *Hero) ArmorTier() int {
	if h.Armor == nil {
		return 0
	}
	return armorSpecs[h.Armor.Armor].Tier
}

func (h *Hero) AddBuff(b BuffKind, turns int) {
	if h.Buffs == nil {
		h.Buffs = make(map[BuffKind]int)
	}
	if h.Buffs[b] < turns {
		h.Buffs[b] = turns
	}
}

func (h *Hero) HasBuff(b BuffKind) bool {
	return h.Buffs != nil && h.Buffs[b] > 0
}

func (h *Hero) EffectiveSTR() int {
	s := h.STR
	if h.Ring != nil && h.Ring.Ring == RingMight {
		s += 1 + h.Ring.Level
	}
	return s
}

func (h *Hero) EffectiveMaxHP() int {
	hp := h.MaxHP
	if h.Ring != nil && h.Ring.Ring == RingMight {
		hp += (1 + h.Ring.Level) * 6
	}
	return hp
}

// RunRecord stores a completed or fallen run for the Hall of Fame.
type RunRecord struct {
	Class   HeroClass `json:"class"`
	Depth   int       `json:"depth"`
	Level   int       `json:"level"`
	Score   int       `json:"score"`
	Victory bool      `json:"victory"`
	Cause   string    `json:"cause"`
	Turns   int       `json:"turns"`
	Date    string    `json:"date"`
}

// Game is the entire serializable state of a Shattered Pixel Dungeon run.
type Game struct {
	Seed       uint64         `json:"seed"`
	Turns      int            `json:"turns"`
	Depth      int            `json:"depth"`
	MaxDepth   int            `json:"max_depth"`
	Kills      int            `json:"kills"`
	Hero       Hero           `json:"hero"`
	Ident      IdentState     `json:"ident"`
	Levels     map[int]*Level `json:"levels"`
	Log        []LogEntry     `json:"log"`
	Over       bool           `json:"over"`
	Victory    bool           `json:"victory"`
	DeathCause string         `json:"death_cause"`
	NextID     int            `json:"next_id"`
	QuickIdx   int            `json:"quick_idx"` // -1=auto class tool, >=0 bag index

	// Transient runtime-only fields
	rng      *rand.Rand
	floats   []FloatingText
	projs    []Projectile
	hurtT    float64
	flashCol color.RGBA
	dirty    bool
}

func NewGame(cls HeroClass, seed uint64) *Game {
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))

	g := &Game{
		Seed:     seed,
		Depth:    1,
		MaxDepth: 1,
		Ident:    NewIdentState(rng),
		Levels:   make(map[int]*Level),
		NextID:   1,
		QuickIdx: -1,
		rng:      rng,
	}

	g.Hero = Hero{
		Class:     cls,
		HP:        20,
		MaxHP:     20,
		Level:     1,
		STR:       10,
		Waterskin: NewWaterskin(),
		Buffs:     make(map[BuffKind]int),
		LastDir:   Point{0, 1},
	}

	cloth := NewArmor(ArmorCloth, 0, false)
	cloth.Identified = true
	g.Hero.Armor = &cloth

	switch cls {
	case ClassWarrior:
		w := NewWeapon(WepWornShortsword, 0, false)
		w.Identified = true
		g.Hero.Weapon = &w
		g.Hero.Armor.HasSeal = true
		g.Hero.MaxShield = 5
		g.Hero.Shield = 5
		g.Ident.PotionKnown[PotionHealing] = true
		g.addBagItem(NewFood(FoodRation))
		g.addBagItem(NewPotion(PotionHealing))
	case ClassMage:
		w := NewWeapon(WepMagesStaff, 0, false)
		g.Hero.Weapon = &w
		g.Ident.ScrollKnown[ScrollUpgrade] = true
		g.addBagItem(NewFood(FoodRation))
		g.addBagItem(NewScroll(ScrollUpgrade))
	case ClassRogue:
		w := NewWeapon(WepDagger, 0, false)
		w.Identified = true
		g.Hero.Weapon = &w
		cl := NewCloak()
		g.Hero.Artifact = &cl
		g.Ident.ScrollKnown[ScrollMagicMapping] = true
		g.addBagItem(NewFood(FoodRation))
		g.addBagItem(NewMissile(MissileKnife, 3))
	case ClassHuntress:
		w := NewWeapon(WepGloves, 0, false)
		w.Identified = true
		g.Hero.Weapon = &w
		bow := NewMissile(MissileSpiritBow, 1)
		g.Hero.Bow = &bow
		g.Hero.Waterskin.Charges = 4
		g.Ident.PotionKnown[PotionMindVision] = true
		g.addBagItem(NewFood(FoodRation))
	}

	lvl := GenerateLevel(1, g.rng)
	g.Levels[1] = lvl
	g.Hero.Pos = lvl.Entrance
	g.recomputeFOV()
	g.log(fmt.Sprintf("Welcome, %s! Descend to Depth 26 for the Amulet of Yendor.", cls.Name()), ToneSpecial)
	if lvl.Feeling != "" {
		g.log(lvl.Feeling, ToneNormal)
	}
	return g
}

func (g *Game) initTransient() {
	if g.rng == nil {
		g.rng = rand.New(rand.NewPCG(g.Seed+uint64(g.Turns), g.Seed^0x517cc1b727220a95))
	}
	if g.Hero.Buffs == nil {
		g.Hero.Buffs = make(map[BuffKind]int)
	}
}

func (g *Game) curLevel() *Level {
	return g.Levels[g.Depth]
}

func (g *Game) Score() int {
	s := g.Hero.Gold + g.MaxDepth*150 + g.Hero.Level*100 + g.Kills*25
	if g.Victory {
		s += 5000
	}
	return s
}

func (g *Game) log(msg string, tone int) {
	g.Log = append(g.Log, LogEntry{Text: msg, Tone: tone})
	if len(g.Log) > 40 {
		g.Log = g.Log[len(g.Log)-40:]
	}
}

func (g *Game) addFloat(p Point, text string, col color.RGBA) {
	g.floats = append(g.floats, FloatingText{
		X:     float64(p.X),
		Y:     float64(p.Y),
		Text:  text,
		Col:   col,
		Timer: 0.75,
		MaxT:  0.75,
	})
}

func (g *Game) addProjectile(from, to Point, col color.RGBA) {
	g.projs = append(g.projs, Projectile{
		FromX: float64(from.X),
		FromY: float64(from.Y),
		ToX:   float64(to.X),
		ToY:   float64(to.Y),
		Col:   col,
		Timer: 0.22,
		MaxT:  0.22,
	})
}

func (g *Game) UpdateVisuals(dt float64) {
	if g.hurtT > 0 {
		g.hurtT = max(0, g.hurtT-dt)
	}
	keptF := g.floats[:0]
	for _, f := range g.floats {
		f.Timer -= dt
		if f.Timer > 0 {
			keptF = append(keptF, f)
		}
	}
	g.floats = keptF

	keptP := g.projs[:0]
	for _, p := range g.projs {
		p.Timer -= dt
		if p.Timer > 0 {
			keptP = append(keptP, p)
		}
	}
	g.projs = keptP
}

func (g *Game) sightRadius() int {
	if g.Hero.HasBuff(BuffBlinded) {
		return 1
	}
	if g.Depth >= 21 {
		return 6
	}
	return 8
}

func (g *Game) recomputeFOV() {
	lvl := g.curLevel()
	if lvl == nil {
		return
	}
	lvl.ComputeFOV(g.Hero.Pos, g.sightRadius(), g.Hero.HasBuff(BuffMindVision))
}

func (g *Game) addBagItem(it Item) bool {
	if it.Cat == CatGold {
		g.Hero.Gold += it.Qty
		return true
	}
	if it.Cat == CatDew {
		if g.Hero.Waterskin.Charges < g.Hero.Waterskin.MaxCharges {
			g.Hero.Waterskin.Charges++
			g.log("Collected a dewdrop into your Waterskin.", ToneGood)
		} else if g.Hero.HP < g.Hero.EffectiveMaxHP() {
			g.healHero(max(2, g.Hero.EffectiveMaxHP()/10))
			g.log("The dewdrop refreshes you!", ToneGood)
		}
		return true
	}
	if it.Cat == CatAmulet {
		g.Victory = true
		g.Over = true
		g.log("You claimed the Amulet of Yendor! Victory is yours!", ToneSpecial)
		return true
	}
	if it.Stackable() {
		for i := range g.Hero.Bag {
			if g.Hero.Bag[i].CanStackWith(it) {
				g.Hero.Bag[i].Qty += it.Qty
				return true
			}
		}
	}
	if len(g.Hero.Bag) >= MaxBagSize {
		g.log("Your backpack is full!", ToneWarn)
		return false
	}
	if it.ID == 0 {
		it.ID = g.NextID
		g.NextID++
	}
	g.Hero.Bag = append(g.Hero.Bag, it)
	return true
}

// ---- Hero Combat Stats ----

func (g *Game) heroAccuracy() int {
	acc := 10 + g.Hero.Level
	if g.Hero.Weapon != nil {
		sp := weaponSpecs[g.Hero.Weapon.Weapon]
		acc = int(float64(acc) * sp.BonusAcc)
		deficit := g.Hero.Weapon.StrReq() - g.Hero.EffectiveSTR()
		if deficit > 0 {
			acc = max(3, acc-deficit*3)
		}
	}
	if g.Hero.Ring != nil && g.Hero.Ring.Ring == RingAccuracy {
		acc += 3 + g.Hero.Ring.Level*2
	}
	if g.Hero.HasBuff(BuffBlessed) {
		acc += 5
	}
	return acc
}

func (g *Game) heroEvasion() int {
	eva := 5 + g.Hero.Level
	if g.Hero.Armor != nil {
		deficit := g.Hero.Armor.StrReq() - g.Hero.EffectiveSTR()
		if deficit > 0 {
			eva = max(1, eva-deficit*3)
		}
	}
	if g.Hero.Ring != nil && g.Hero.Ring.Ring == RingEvasion {
		eva += 3 + g.Hero.Ring.Level*2
	}
	if g.Hero.HasBuff(BuffBlessed) {
		eva += 4
	}
	return eva
}

func (g *Game) heroAttackRoll(surprise bool) int {
	mn, mx := 1, 5
	excessSTR := 0
	if g.Hero.Weapon != nil {
		mn, mx = g.Hero.Weapon.DamageRange()
		excessSTR = max(0, g.Hero.EffectiveSTR()-g.Hero.Weapon.StrReq())
	}
	if g.Hero.HasBuff(BuffDegraded) {
		mx = max(mn, mx*3/4)
	}
	dmg := mn + g.rng.IntN(max(1, mx-mn+1)) + g.rng.IntN(excessSTR+1)
	if g.Hero.Class == ClassWarrior {
		dmg = dmg + max(1, dmg/10)
	}
	if surprise && g.Hero.Weapon != nil && weaponSpecs[g.Hero.Weapon.Weapon].SurpriseBns {
		// Daggers/Dirks/Assassin's Blade deal boosted damage on surprise attacks!
		bonus := (mx - mn) / 2
		dmg = max(dmg, mn+bonus+g.rng.IntN(max(1, mx-mn-bonus+1)))
	}
	if g.Hero.Ring != nil && g.Hero.Ring.Ring == RingFuror {
		dmg += 1 + g.Hero.Ring.Level
	}
	return max(1, dmg)
}

func (g *Game) heroArmorBlock() int {
	block := 0
	if g.Hero.Armor != nil {
		mn, mx := g.Hero.Armor.DefenseRange()
		block += mn + g.rng.IntN(max(1, mx-mn+1))
	}
	if g.Hero.Weapon != nil {
		sp := weaponSpecs[g.Hero.Weapon.Weapon]
		if sp.BonusDef > 0 {
			block += g.rng.IntN(sp.BonusDef + g.Hero.Weapon.Level + 1)
		}
	}
	if g.Hero.HasBuff(BuffBarkskin) {
		block += 2 + g.Hero.Level/2
	}
	if g.Hero.Ring != nil && g.Hero.Ring.Ring == RingTenacity {
		block += 1 + g.Hero.Ring.Level
	}
	return block
}

func (g *Game) healHero(amount int) {
	mx := g.Hero.EffectiveMaxHP()
	before := g.Hero.HP
	g.Hero.HP = min(mx, g.Hero.HP+amount)
	if gained := g.Hero.HP - before; gained > 0 {
		g.addFloat(g.Hero.Pos, fmt.Sprintf("+%d", gained), color.RGBA{110, 240, 128, 255})
	}
}

func (g *Game) damageHero(raw int, cause string, magic bool) int {
	dmg := raw
	if !magic {
		dmg = max(0, raw-g.heroArmorBlock())
	}
	if dmg == 0 {
		g.addFloat(g.Hero.Pos, "BLOCK", color.RGBA{170, 200, 235, 255})
		return 0
	}
	// Shield absorbs damage first (Warrior Broken Seal)
	if g.Hero.Shield > 0 {
		abs := min(g.Hero.Shield, dmg)
		g.Hero.Shield -= abs
		dmg -= abs
	}
	if dmg > 0 {
		g.Hero.HP -= dmg
		g.hurtT = 0.28
		g.flashCol = color.RGBA{220, 48, 48, 255}
		g.addFloat(g.Hero.Pos, fmt.Sprintf("-%d", dmg), color.RGBA{255, 92, 92, 255})
		g.log(fmt.Sprintf("%s hits you for %d dmg.", cause, dmg), ToneBad)
	} else {
		g.addFloat(g.Hero.Pos, "SHIELD", color.RGBA{120, 210, 255, 255})
	}
	if g.Hero.HP <= 0 {
		// Check for Ankh in bag!
		for i, it := range g.Hero.Bag {
			if it.Cat == CatAnkh {
				g.Hero.Bag = append(g.Hero.Bag[:i], g.Hero.Bag[i+1:]...)
				g.Hero.HP = g.Hero.EffectiveMaxHP() * 3 / 4
				g.Hero.Buffs = make(map[BuffKind]int)
				g.Hero.AddBuff(BuffBlessed, 8)
				g.log("Your Ankh shatters in a blinding flash, saving your life!", ToneSpecial)
				g.addFloat(g.Hero.Pos, "REVIVED!", color.RGBA{255, 238, 120, 255})
				return dmg
			}
		}
		g.Hero.HP = 0
		g.Over = true
		g.DeathCause = fmt.Sprintf("Slain by %s on Depth %d", cause, g.Depth)
		g.log(g.DeathCause+".", ToneBad)
	}
	return dmg
}

func (g *Game) gainXP(amount int) {
	if amount <= 0 {
		return
	}
	g.Hero.XP += amount
	for g.Hero.XP >= g.Hero.XPToNext() {
		g.Hero.XP -= g.Hero.XPToNext()
		g.Hero.Level++
		g.Hero.MaxHP += 5
		g.Hero.HP = min(g.Hero.EffectiveMaxHP(), g.Hero.HP+5)
		if g.Hero.Class == ClassWarrior {
			g.Hero.MaxShield = 4 + g.Hero.Level
		}
		if g.Hero.Bow != nil {
			g.Hero.Bow.Level = g.Hero.Level / 5
		}
		g.log(fmt.Sprintf("Level Up! Welcome to Level %d!", g.Hero.Level), ToneSpecial)
		g.addFloat(g.Hero.Pos, "LVL UP!", color.RGBA{255, 232, 102, 255})
	}
}

// ---- Actions & Movement ----

// MoveOrAct moves the hero by (dx, dy) or attacks/interacts with whatever is there.
// Returns true if the shop overlay should open.
func (g *Game) MoveOrAct(dx, dy int) (openShop bool) {
	if g.Over {
		return false
	}
	lvl := g.curLevel()
	g.Hero.LastDir = Point{dx, dy}
	if dx < 0 {
		g.Hero.FacingLeft = true
	} else if dx > 0 {
		g.Hero.FacingLeft = false
	}

	if g.Hero.HasBuff(BuffParalyzed) {
		g.log("You are paralyzed and cannot move!", ToneWarn)
		g.endHeroTurn()
		return false
	}

	nx, ny := g.Hero.Pos.X+dx, g.Hero.Pos.Y+dy
	if !lvl.InBounds(nx, ny) {
		return false
	}

	// Interact with Shopkeeper
	if lvl.IsShopkeeperAt(nx, ny) {
		return true
	}

	// Attack adjacent enemy
	if m := lvl.MobAt(nx, ny); m != nil {
		if g.Hero.HasBuff(BuffCharmed) {
			g.log("You are charmed and cannot strike!", ToneWarn)
			g.endHeroTurn()
			return false
		}
		g.heroMeleeAttack(m)
		g.endHeroTurn()
		return false
	}

	// Reach-2 weapons (Spear, Glaive) can poke an enemy 2 tiles away if tile 1 is open!
	if g.Hero.Weapon != nil && weaponSpecs[g.Hero.Weapon.Weapon].Reach >= 2 && lvl.TileAt(nx, ny).Passable() {
		rx, ry := nx+dx, ny+dy
		if m := lvl.MobAt(rx, ry); m != nil {
			g.heroMeleeAttack(m)
			g.endHeroTurn()
			return false
		}
	}

	// Handle locked doors
	t := lvl.TileAt(nx, ny)
	if t == TileLockedDoor {
		if g.consumeIronKey() {
			lvl.SetTile(nx, ny, TileOpenDoor)
			g.log("You unlock the door with an Iron Key.", ToneGood)
			g.recomputeFOV()
			g.endHeroTurn()
		} else {
			g.log("This door is locked. Find an Iron Key on this floor.", ToneWarn)
		}
		return false
	}

	// Handle unpassable tiles
	canFly := g.Hero.HasBuff(BuffLevitation)
	if !t.Passable() && !(canFly && t == TileChasm) {
		return false
	}

	// Open closed door on entry
	if t == TileDoor {
		lvl.SetTile(nx, ny, TileOpenDoor)
	}

	g.Hero.Pos = Point{nx, ny}

	// High grass trample -> furrowed grass + chance of dewdrop/potion seed bonus
	if t == TileHighGrass {
		lvl.SetTile(nx, ny, TileFurrowedGrass)
		if g.rng.IntN(100) < 30 {
			lvl.DropItem(g.Hero.Pos, NewDewdrop())
		}
		if g.Hero.Class == ClassHuntress && g.rng.IntN(100) < 25 {
			g.Hero.AddBuff(BuffBarkskin, 5)
		}
	}

	// Water washes away burning and caustic ooze
	if t == TileWater {
		if g.Hero.HasBuff(BuffBurning) {
			delete(g.Hero.Buffs, BuffBurning)
			g.log("The water extinguishes the flames!", ToneGood)
		}
		if g.Hero.HasBuff(BuffOoze) {
			delete(g.Hero.Buffs, BuffOoze)
			g.log("You wash off the caustic ooze.", ToneGood)
		}
	}

	// Auto-pickup Gold and Dewdrops immediately; announce other items/chests
	idx := lvl.Idx(nx, ny)
	if items := lvl.Items[idx]; len(items) > 0 {
		rem := items[:0]
		for _, it := range items {
			if it.Cat == CatGold || it.Cat == CatDew || it.Cat == CatAmulet {
				g.addBagItem(it)
			} else {
				rem = append(rem, it)
			}
		}
		if len(rem) == 0 {
			delete(lvl.Items, idx)
		} else {
			lvl.Items[idx] = rem
			g.log(fmt.Sprintf("You see %s here. Press A to pick up.", rem[0].Name(&g.Ident)), ToneNormal)
		}
	}
	if _, ok := lvl.Chests[idx]; ok {
		g.log("A treasure chest sits here. Press A to open.", ToneSpecial)
	}

	// Step on floor trap (unless levitating)
	if tr, ok := lvl.Traps[idx]; ok && tr.Active && !canFly {
		g.triggerTrap(tr, g.Hero.Pos)
	}

	// Recompute FOV and finish turn
	g.recomputeFOV()
	g.endHeroTurn()
	return false
}

func (g *Game) consumeIronKey() bool {
	for i, it := range g.Hero.Bag {
		if it.Cat == CatKey && !it.GoldenKey {
			if g.Hero.Bag[i].Qty > 1 {
				g.Hero.Bag[i].Qty--
			} else {
				g.Hero.Bag = append(g.Hero.Bag[:i], g.Hero.Bag[i+1:]...)
			}
			return true
		}
	}
	return false
}

func (g *Game) heroMeleeAttack(m *Mob) {
	lvl := g.curLevel()
	// Surprise attack if mob was sleeping, hero was invisible, or hero just stepped through a doorway
	surprise := m.State == AIStateSleep || g.Hero.HasBuff(BuffInvisible) || lvl.TileAt(g.Hero.Pos.X, g.Hero.Pos.Y) == TileOpenDoor
	if g.Hero.HasBuff(BuffInvisible) {
		delete(g.Hero.Buffs, BuffInvisible)
	}
	m.State = AIStateHunt
	m.Target = g.Hero.Pos

	if m.Invuln {
		g.log(fmt.Sprintf("%s is shielded and takes no damage!", m.Name), ToneWarn)
		g.addFloat(m.Pos, "IMMUNE", color.RGBA{130, 210, 255, 255})
		return
	}

	if !surprise {
		hitRoll := g.rng.IntN(max(1, g.heroAccuracy()))
		evaRoll := g.rng.IntN(max(1, m.Eva))
		if hitRoll < evaRoll {
			g.addFloat(m.Pos, "MISS", color.RGBA{200, 200, 210, 255})
			g.log(fmt.Sprintf("You miss %s.", m.Name), ToneNormal)
			return
		}
	}

	raw := g.heroAttackRoll(surprise)
	dr := 0
	if m.DR > 0 {
		dr = g.rng.IntN(m.DR + 1)
	}
	dmg := max(1, raw-dr)
	m.HP -= dmg
	if surprise {
		g.addFloat(m.Pos, fmt.Sprintf("!%d!", dmg), color.RGBA{255, 232, 92, 255})
		g.log(fmt.Sprintf("Surprise hit on %s for %d dmg!", m.Name, dmg), ToneGood)
	} else {
		g.addFloat(m.Pos, fmt.Sprintf("%d", dmg), color.RGBA{255, 255, 255, 255})
		g.log(fmt.Sprintf("You strike %s for %d dmg.", m.Name, dmg), ToneNormal)
	}
	if m.HP <= 0 {
		g.onMobKilled(m)
	}
}

func (g *Game) onMobKilled(m *Mob) {
	lvl := g.curLevel()
	m.HP = 0
	g.Kills++
	g.log(fmt.Sprintf("Defeated %s!", m.Name), ToneGood)
	if g.Hero.Level <= m.MaxLvl {
		g.gainXP(m.EXP)
	}

	// Return stolen item from Crazy Thief
	if m.StolenItem != nil {
		lvl.DropItem(m.Pos, *m.StolenItem)
		m.StolenItem = nil
	}

	// Skeleton bone explosion!
	if m.Kind == MobSkeleton && m.Pos.DistCheb(g.Hero.Pos) <= 1 {
		dmg := 4 + g.rng.IntN(8)
		g.log("The skeleton explodes in a shower of bone shards!", ToneWarn)
		g.damageHero(dmg, "Skeleton's bone blast", false)
	}

	// Power Pylon destroyed -> drop DM-300's shield!
	if m.Kind == MobPylon {
		for _, other := range lvl.Mobs {
			if other.Kind == MobDM300 && other.Alive() {
				other.Invuln = false
				g.log("Power Pylon destroyed! DM-300's shield drops!", ToneSpecial)
			}
		}
	}

	// Yog Fist destroyed -> check if Yog shield drops
	if m.Kind == MobBurningFist || m.Kind == MobRottingFist {
		for _, other := range lvl.Mobs {
			if other.Kind == MobYog && other.Alive() {
				other.Invuln = false
				g.log("The Fist falls! Yog-Dzewa is vulnerable again!", ToneSpecial)
			}
		}
	}

	// Mob loot drops
	if m.Kind == MobMimic {
		lvl.DropItem(m.Pos, GenerateEquipment(g.Depth+1, g.rng))
		lvl.DropItem(m.Pos, NewGold(40+g.Depth*10))
	} else if m.Boss && m.Kind != MobBurningFist && m.Kind != MobRottingFist {
		lvl.BossDefeat = true
		lvl.SetTile(lvl.Exit.X, lvl.Exit.Y, TileExit)
		lvl.DropItem(m.Pos, NewGold(120+g.Depth*20))
		lvl.DropItem(m.Pos, GenerateEquipment(g.Depth+2, g.rng))
		lvl.DropItem(m.Pos, NewPotion(PotionHealing))
		g.log(fmt.Sprintf("%s is defeated! The stairs down are now unlocked!", m.Name), ToneSpecial)
	} else if g.rng.IntN(100) < 32 {
		if g.rng.IntN(100) < 40 {
			lvl.DropItem(m.Pos, NewGold(8+g.Depth*4+g.rng.IntN(15)))
		} else if g.rng.IntN(100) < 35 {
			lvl.DropItem(m.Pos, NewFood(FoodMeat))
		} else {
			lvl.DropItem(m.Pos, randomPotion(g.rng))
		}
	}
}

// Interact performs context-sensitive action on the hero's tile (A button).
func (g *Game) Interact() (openShop bool) {
	if g.Over {
		return false
	}
	lvl := g.curLevel()
	idx := lvl.Idx(g.Hero.Pos.X, g.Hero.Pos.Y)

	// 1. Open chest at feet
	if loot, ok := lvl.Chests[idx]; ok {
		delete(lvl.Chests, idx)
		for _, it := range loot {
			lvl.DropItem(g.Hero.Pos, it)
		}
		g.log("You open the chest!", ToneSpecial)
		g.endHeroTurn()
		return false
	}

	// 2. Pick up item at feet
	if items := lvl.Items[idx]; len(items) > 0 {
		it := items[0]
		if g.addBagItem(it) {
			if len(items) == 1 {
				delete(lvl.Items, idx)
			} else {
				lvl.Items[idx] = items[1:]
			}
			if it.Cat != CatAmulet {
				g.log(fmt.Sprintf("Picked up %s.", it.Name(&g.Ident)), ToneGood)
			}
			g.endHeroTurn()
		}
		return false
	}

	// 3. Adjacent shopkeeper?
	if lvl.Shopkeeper != nil && g.Hero.Pos.DistCheb(*lvl.Shopkeeper) <= 1 {
		return true
	}

	// 4. Tile features: Stairs, Well, Alchemy Pot
	t := lvl.TileAt(g.Hero.Pos.X, g.Hero.Pos.Y)
	switch t {
	case TileExit:
		g.changeDepth(g.Depth + 1)
		return false
	case TileLockedExit:
		g.log("The stairs are sealed until this floor's boss is defeated!", ToneWarn)
		return false
	case TileEntrance:
		if g.Depth > 1 {
			g.changeDepth(g.Depth - 1)
		} else {
			g.log("These stairs lead back to the surface. Don't leave without the Amulet!", ToneNormal)
		}
		return false
	case TileWell:
		lvl.SetTile(g.Hero.Pos.X, g.Hero.Pos.Y, TileEmptyWell)
		g.Hero.HP = g.Hero.EffectiveMaxHP()
		g.Hero.Hunger = 0
		g.Hero.Waterskin.Charges = g.Hero.Waterskin.MaxCharges
		g.Hero.Buffs = make(map[BuffKind]int)
		g.log("The Well of Health restores your body, spirit, and waterskin!", ToneSpecial)
		g.addFloat(g.Hero.Pos, "FULL HEAL!", color.RGBA{120, 255, 180, 255})
		g.endHeroTurn()
		return false
	case TileAlchemy:
		// Cook raw meat if present, otherwise brew a Potion of Healing for 40g!
		for i, it := range g.Hero.Bag {
			if it.Cat == CatFood && it.Food == FoodMeat {
				if g.Hero.Bag[i].Qty > 1 {
					g.Hero.Bag[i].Qty--
				} else {
					g.Hero.Bag = append(g.Hero.Bag[:i], g.Hero.Bag[i+1:]...)
				}
				g.addBagItem(NewFood(FoodSteak))
				g.log("You cook Mystery Meat into Chargrilled Meat at the alchemy pot.", ToneGood)
				g.endHeroTurn()
				return false
			}
		}
		if g.Hero.Gold >= 40 {
			g.Hero.Gold -= 40
			g.addBagItem(NewPotion(PotionHealing))
			g.log("You transmute 40 gold into a Potion of Healing!", ToneSpecial)
			g.endHeroTurn()
		} else {
			g.log("Alchemy Pot: bring Mystery Meat to cook or 40 Gold to brew Healing.", ToneNormal)
		}
		return false
	}

	// 5. Default: Wait 1 turn (rest)
	g.endHeroTurn()
	return false
}

// Search checks nearby tiles for hidden traps and secret doors (Y button).
func (g *Game) Search() {
	if g.Over {
		return
	}
	lvl := g.curLevel()
	found := 0
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			x, y := g.Hero.Pos.X+dx, g.Hero.Pos.Y+dy
			if !lvl.InBounds(x, y) {
				continue
			}
			idx := lvl.Idx(x, y)
			if tr, ok := lvl.Traps[idx]; ok && !tr.Visible {
				tr.Visible = true
				found++
			}
			if lvl.TileAt(x, y) == TileSecretDoor {
				lvl.SetTile(x, y, TileDoor)
				found++
			}
		}
	}
	if found > 0 {
		g.log(fmt.Sprintf("You discovered %d hidden feature(s)!", found), ToneSpecial)
	} else {
		g.log("You search the surroundings and find nothing.", ToneNormal)
	}
	g.recomputeFOV()
	g.endHeroTurn()
}

func (g *Game) changeDepth(newDepth int) {
	if newDepth < 1 || newDepth > MaxDepth {
		return
	}
	goingDown := newDepth > g.Depth
	g.Depth = newDepth
	if newDepth > g.MaxDepth {
		g.MaxDepth = newDepth
	}
	lvl, ok := g.Levels[newDepth]
	if !ok {
		lvl = GenerateLevel(newDepth, g.rng)
		g.Levels[newDepth] = lvl
	}
	if goingDown {
		g.Hero.Pos = lvl.Entrance
		g.log(fmt.Sprintf("Descended to Depth %d — %s.", newDepth, lvl.Region.Name()), ToneSpecial)
		if lvl.Feeling != "" {
			g.log(lvl.Feeling, ToneNormal)
		}
	} else {
		g.Hero.Pos = lvl.Exit
		if g.Hero.Pos.X < 0 {
			g.Hero.Pos = lvl.Entrance
		}
		g.log(fmt.Sprintf("Ascended to Depth %d — %s.", newDepth, lvl.Region.Name()), ToneNormal)
	}
	g.recomputeFOV()
	g.dirty = true
}

func (g *Game) triggerTrap(tr *Trap, pos Point) {
	tr.Visible = true
	tr.Active = false
	g.log(fmt.Sprintf("You triggered a %s!", tr.Kind.Name()), ToneWarn)
	switch tr.Kind {
	case TrapDart:
		g.damageHero(3+g.Depth, "Dart Trap", false)
	case TrapFire:
		g.Hero.AddBuff(BuffBurning, 5)
		g.damageHero(2+g.Depth/2, "Burning Trap", true)
	case TrapFrost:
		g.Hero.AddBuff(BuffChilled, 6)
		g.damageHero(2+g.Depth/2, "Frost Trap", true)
	case TrapToxic:
		g.Hero.AddBuff(BuffPoison, 6)
	case TrapParalytic:
		g.Hero.AddBuff(BuffParalyzed, 3)
	case TrapAlarm:
		lvl := g.curLevel()
		for _, m := range lvl.Mobs {
			if m.Alive() && !m.Boss {
				m.State = AIStateHunt
				m.Target = g.Hero.Pos
			}
		}
		g.log("A piercing alarm echoes across the floor!", ToneBad)
	case TrapTeleport:
		g.teleportHero()
	case TrapGripping:
		g.Hero.AddBuff(BuffBleeding, 5)
		g.Hero.AddBuff(BuffCrippled, 4)
	case TrapLightning:
		g.damageHero(6+g.Depth, "Lightning Trap", true)
	case TrapDisintegration:
		g.damageHero(8+g.Depth*3/2, "Disintegration Trap", true)
	}
}

func (g *Game) teleportHero() {
	lvl := g.curLevel()
	for tries := 0; tries < 80; tries++ {
		x := 1 + g.rng.IntN(lvl.Width-2)
		y := 1 + g.rng.IntN(lvl.Height-2)
		if lvl.TileAt(x, y).Passable() && lvl.MobAt(x, y) == nil && !lvl.IsShopkeeperAt(x, y) {
			g.Hero.Pos = Point{x, y}
			g.recomputeFOV()
			g.log("You are teleported across the dungeon!", ToneSpecial)
			return
		}
	}
}

// ---- Item Usage, Wands, Scrolls, Potions, Ranged ----

// NeedsTarget returns true if using this item requires aiming at a map tile.
func (it Item) NeedsTarget() bool {
	return it.Cat == CatWand || it.Cat == CatMissile || (it.Cat == CatWeapon && it.Weapon == WepMagesStaff)
}

// UseWaterskin drinks from the Dew Waterskin to restore health.
func (g *Game) UseWaterskin() bool {
	if g.Hero.Waterskin.Charges <= 0 {
		g.log("Your Waterskin is empty. Collect dewdrops from grass!", ToneWarn)
		return false
	}
	if g.Hero.HP >= g.Hero.EffectiveMaxHP() {
		g.log("You are already at full health.", ToneNormal)
		return false
	}
	needed := g.Hero.EffectiveMaxHP() - g.Hero.HP
	perDrop := max(2, g.Hero.EffectiveMaxHP()/16)
	drops := min(g.Hero.Waterskin.Charges, (needed+perDrop-1)/perDrop)
	g.Hero.Waterskin.Charges -= drops
	g.healHero(drops * perDrop)
	g.log(fmt.Sprintf("Drank %d dewdrop(s) from your Waterskin.", drops), ToneGood)
	g.endHeroTurn()
	return true
}

// UseCloak activates Rogue's Cloak of Shadows for stealth.
func (g *Game) UseCloak() bool {
	if g.Hero.Artifact == nil {
		return false
	}
	if g.Hero.Artifact.Charges <= 0 {
		g.log("Cloak of Shadows needs to recharge!", ToneWarn)
		return false
	}
	g.Hero.Artifact.Charges--
	g.Hero.AddBuff(BuffInvisible, 5+g.Hero.Artifact.Level)
	g.log("You vanish into the shadows!", ToneSpecial)
	g.endHeroTurn()
	return true
}

// FireRanged fires a Wand, Mage's Staff, Spirit Bow, or thrown missile at target.
func (g *Game) FireRanged(it *Item, bagIdx int, target Point) bool {
	lvl := g.curLevel()
	pts := lvl.TraceLine(g.Hero.Pos, target, true)
	if len(pts) == 0 {
		g.log("Blocked!", ToneWarn)
		return false
	}
	hitPos := pts[len(pts)-1]
	mob := lvl.MobAt(hitPos.X, hitPos.Y)

	// Spirit Bow or Thrown Missile
	if it.Cat == CatMissile {
		col := color.RGBA{210, 235, 255, 255}
		if it.Missile == MissileSpiritBow {
			col = color.RGBA{130, 255, 190, 255}
		}
		g.addProjectile(g.Hero.Pos, hitPos, col)

		if mob != nil && !mob.Invuln {
			mn, mx := 2, 6
			switch it.Missile {
			case MissileSpiritBow:
				mn = 2 + g.Hero.Level/2 + it.Level
				mx = 6 + g.Hero.Level + it.Level*2
			case MissileKnife:
				mn, mx = 2, 8
			case MissileShuriken:
				mn, mx = 4, 10
			case MissileJavelin:
				mn, mx = 8, 20
			case MissileTomahawk:
				mn, mx = 12, 26
			}
			dmg := mn + g.rng.IntN(max(1, mx-mn+1))
			surprise := mob.State == AIStateSleep || g.Hero.HasBuff(BuffInvisible)
			if g.Hero.HasBuff(BuffInvisible) {
				delete(g.Hero.Buffs, BuffInvisible)
			}
			mob.State = AIStateHunt
			mob.Target = g.Hero.Pos
			mob.HP -= dmg
			if surprise {
				dmg += max(1, dmg/3)
			}
			g.addFloat(mob.Pos, fmt.Sprintf("%d", dmg), col)
			g.log(fmt.Sprintf("Your %s hits %s for %d dmg!", it.Name(&g.Ident), mob.Name, dmg), ToneGood)
			if it.Missile == MissileTomahawk {
				mob.AddBuff(BuffBleeding, 4)
			}
			if mob.HP <= 0 {
				g.onMobKilled(mob)
			}
		} else {
			g.log(fmt.Sprintf("Your %s strikes the floor.", it.Name(&g.Ident)), ToneNormal)
		}

		// Consume non-bow missile (and drop on floor sometimes)
		if it.Missile != MissileSpiritBow && bagIdx >= 0 && bagIdx < len(g.Hero.Bag) {
			if g.Hero.Bag[bagIdx].Qty > 1 {
				g.Hero.Bag[bagIdx].Qty--
			} else {
				g.Hero.Bag = append(g.Hero.Bag[:bagIdx], g.Hero.Bag[bagIdx+1:]...)
			}
		}
		g.endHeroTurn()
		return true
	}

	// Wand or Mage's Staff zap
	if it.Cat == CatWand || (it.Cat == CatWeapon && it.Weapon == WepMagesStaff) {
		if it.Charges <= 0 {
			g.log("Out of charges! Wait for it to recharge.", ToneWarn)
			return false
		}
		it.Charges--
		if g.Hero.HasBuff(BuffInvisible) {
			delete(g.Hero.Buffs, BuffInvisible)
		}
		wand := it.Wand
		lvlBonus := it.Level
		col := color.RGBA{140, 200, 255, 255}
		switch wand {
		case WandFireblast:
			col = color.RGBA{255, 132, 56, 255}
		case WandFrost:
			col = color.RGBA{120, 232, 255, 255}
		case WandLightning:
			col = color.RGBA{255, 245, 130, 255}
		case WandDisintegration:
			col = color.RGBA{228, 110, 255, 255}
		case WandBlastWave:
			col = color.RGBA{220, 220, 235, 255}
		}
		g.addProjectile(g.Hero.Pos, hitPos, col)

		hitMob := func(m *Mob, mult float64) {
			if m == nil || !m.Alive() {
				return
			}
			m.State = AIStateHunt
			m.Target = g.Hero.Pos
			if m.Invuln {
				g.addFloat(m.Pos, "IMMUNE", color.RGBA{130, 210, 255, 255})
				return
			}
			baseMin := 4 + lvlBonus*2 + g.Hero.Level/3
			baseMax := 10 + lvlBonus*5 + g.Hero.Level/2
			dmg := int(float64(baseMin+g.rng.IntN(max(1, baseMax-baseMin+1))) * mult)
			m.HP -= dmg
			g.addFloat(m.Pos, fmt.Sprintf("%d", dmg), col)
			g.log(fmt.Sprintf("Wand zaps %s for %d dmg!", m.Name, dmg), ToneSpecial)
			switch wand {
			case WandFireblast:
				m.AddBuff(BuffBurning, 5)
			case WandFrost:
				m.AddBuff(BuffChilled, 5)
			case WandBlastWave:
				g.mobFleeStep(m)
				m.AddBuff(BuffParalyzed, 1)
			}
			if m.HP <= 0 {
				g.onMobKilled(m)
			}
		}

		if wand == WandDisintegration {
			// Hits every mob along the entire ray up to target
			fullPts := lvl.TraceLine(g.Hero.Pos, target, false)
			for _, p := range fullPts {
				if m := lvl.MobAt(p.X, p.Y); m != nil {
					hitMob(m, 1.15)
				}
			}
		} else if mob != nil {
			hitMob(mob, 1.0)
			if wand == WandLightning {
				// Arc to nearby enemies within 2 tiles
				for _, other := range lvl.Mobs {
					if other != mob && other.Alive() && other.Pos.DistCheb(mob.Pos) <= 2 {
						hitMob(other, 0.7)
					}
				}
			}
		} else {
			g.log("The arcane bolt fizzles against the stone.", ToneNormal)
		}
		g.endHeroTurn()
		return true
	}
	return false
}

// EquipOrUseBagItem handles equipping or consuming an item from Hero.Bag.
// Returns needItemPick ("upgrade", "identify", "uncurse") if the UI should ask the user to choose a target item.
func (g *Game) EquipOrUseBagItem(idx int) (needPick string) {
	if idx < 0 || idx >= len(g.Hero.Bag) || g.Over {
		return ""
	}
	it := g.Hero.Bag[idx]
	switch it.Cat {
	case CatWeapon:
		if g.Hero.Weapon != nil && g.Hero.Weapon.Cursed {
			g.Hero.Weapon.Identified = true
			g.log("You cannot unequip a cursed weapon! Use Remove Curse.", ToneBad)
			return ""
		}
		it.Identified = true
		old := g.Hero.Weapon
		cp := it
		g.Hero.Weapon = &cp
		g.Hero.Bag = append(g.Hero.Bag[:idx], g.Hero.Bag[idx+1:]...)
		if old != nil {
			g.Hero.Bag = append(g.Hero.Bag, *old)
		}
		g.log(fmt.Sprintf("Equipped %s.", cp.Name(&g.Ident)), ToneGood)
		g.endHeroTurn()

	case CatArmor:
		if g.Hero.Armor != nil && g.Hero.Armor.Cursed {
			g.Hero.Armor.Identified = true
			g.log("You cannot remove cursed armor! Use Remove Curse.", ToneBad)
			return ""
		}
		it.Identified = true
		old := g.Hero.Armor
		cp := it
		// Transfer Warrior's Broken Seal automatically!
		if old != nil && old.HasSeal {
			old.HasSeal = false
			cp.HasSeal = true
		}
		g.Hero.Armor = &cp
		g.Hero.Bag = append(g.Hero.Bag[:idx], g.Hero.Bag[idx+1:]...)
		if old != nil {
			g.Hero.Bag = append(g.Hero.Bag, *old)
		}
		g.log(fmt.Sprintf("Put on %s.", cp.Name(&g.Ident)), ToneGood)
		g.endHeroTurn()

	case CatRing:
		if g.Hero.Ring != nil && g.Hero.Ring.Cursed {
			g.Hero.Ring.Identified = true
			g.log("Your ring is cursed and stuck on your finger!", ToneBad)
			return ""
		}
		it.Identified = true
		old := g.Hero.Ring
		cp := it
		g.Hero.Ring = &cp
		g.Hero.Bag = append(g.Hero.Bag[:idx], g.Hero.Bag[idx+1:]...)
		if old != nil {
			g.Hero.Bag = append(g.Hero.Bag, *old)
		}
		g.log(fmt.Sprintf("Equipped %s.", cp.Name(&g.Ident)), ToneGood)
		g.endHeroTurn()

	case CatPotion:
		g.consumeBagSlot(idx)
		g.drinkPotion(it.Potion)
		g.endHeroTurn()

	case CatScroll:
		g.Ident.ScrollKnown[it.Scroll] = true
		switch it.Scroll {
		case ScrollUpgrade:
			return "upgrade"
		case ScrollIdentify:
			return "identify"
		case ScrollRemoveCurse:
			g.consumeBagSlot(idx)
			g.removeAllCurses()
			g.endHeroTurn()
		default:
			g.consumeBagSlot(idx)
			g.readScroll(it.Scroll)
			g.endHeroTurn()
		}

	case CatFood:
		g.consumeBagSlot(idx)
		switch it.Food {
		case FoodPasty:
			g.Hero.Hunger = 0
			g.healHero(max(4, g.Hero.EffectiveMaxHP()/6))
			g.log("That Pasty was delicious!", ToneGood)
		case FoodSteak:
			g.Hero.Hunger = max(0, g.Hero.Hunger-320)
			g.log("The Chargrilled Meat tastes great!", ToneGood)
		case FoodMeat:
			g.Hero.Hunger = max(0, g.Hero.Hunger-220)
			if g.rng.IntN(3) == 0 {
				g.Hero.AddBuff(BuffPoison, 3)
				g.log("Ugh, raw meat made you feel sick!", ToneWarn)
			} else {
				g.log("You eat the Mystery Meat.", ToneNormal)
			}
		default:
			g.Hero.Hunger = max(0, g.Hero.Hunger-300)
			g.log("You eat a Ration of Food.", ToneGood)
		}
		g.endHeroTurn()
	}
	return ""
}

func (g *Game) consumeBagSlot(idx int) {
	if idx < 0 || idx >= len(g.Hero.Bag) {
		return
	}
	if g.Hero.Bag[idx].Qty > 1 {
		g.Hero.Bag[idx].Qty--
	} else {
		g.Hero.Bag = append(g.Hero.Bag[:idx], g.Hero.Bag[idx+1:]...)
	}
}

// ApplyUpgradeScroll applies a Scroll of Upgrade to an equipped slot or bag item.
// slot: -1=Weapon, -2=Armor, -3=Ring, -4=Bow, >=0=Bag index.
func (g *Game) ApplyUpgradeScroll(scrollBagIdx int, targetSlot int) bool {
	target := g.itemPtrForSlot(targetSlot)
	if target == nil {
		return false
	}
	if target.Cat != CatWeapon && target.Cat != CatArmor && target.Cat != CatWand && target.Cat != CatRing && !(target.Cat == CatMissile && target.Missile == MissileSpiritBow) {
		g.log("That item cannot be upgraded.", ToneWarn)
		return false
	}
	target.Level++
	target.Cursed = false
	target.Identified = true
	if target.Cat == CatWand || (target.Cat == CatWeapon && target.Weapon == WepMagesStaff) {
		target.MaxCharges++
		target.Charges = target.MaxCharges
	}
	g.consumeBagSlot(scrollBagIdx)
	g.log(fmt.Sprintf("Upgraded %s!", target.Name(&g.Ident)), ToneSpecial)
	g.addFloat(g.Hero.Pos, "+1 UPGRADE!", color.RGBA{120, 235, 255, 255})
	g.endHeroTurn()
	return true
}

// ApplyIdentifyScroll identifies a chosen item (or potion/scroll type).
func (g *Game) ApplyIdentifyScroll(scrollBagIdx int, targetSlot int) bool {
	target := g.itemPtrForSlot(targetSlot)
	if target == nil {
		return false
	}
	target.Identified = true
	if target.Cat == CatPotion {
		g.Ident.PotionKnown[target.Potion] = true
	}
	if target.Cat == CatScroll {
		g.Ident.ScrollKnown[target.Scroll] = true
	}
	name := target.Name(&g.Ident)
	g.consumeBagSlot(scrollBagIdx)
	g.log(fmt.Sprintf("Identified: %s.", name), ToneSpecial)
	g.endHeroTurn()
	return true
}

func (g *Game) itemPtrForSlot(slot int) *Item {
	switch slot {
	case -1:
		return g.Hero.Weapon
	case -2:
		return g.Hero.Armor
	case -3:
		return g.Hero.Ring
	case -4:
		return g.Hero.Bow
	default:
		if slot >= 0 && slot < len(g.Hero.Bag) {
			return &g.Hero.Bag[slot]
		}
	}
	return nil
}

func (g *Game) removeAllCurses() {
	count := 0
	for _, ptr := range []*Item{g.Hero.Weapon, g.Hero.Armor, g.Hero.Ring} {
		if ptr != nil && ptr.Cursed {
			ptr.Cursed = false
			ptr.Identified = true
			count++
		}
	}
	for i := range g.Hero.Bag {
		if g.Hero.Bag[i].Cursed {
			g.Hero.Bag[i].Cursed = false
			g.Hero.Bag[i].Identified = true
			count++
		}
	}
	if count > 0 {
		g.log(fmt.Sprintf("A cleansing glow removes %d curse(s)!", count), ToneSpecial)
	} else {
		g.log("The scroll glows softly, but nothing was cursed.", ToneNormal)
	}
}

func (g *Game) drinkPotion(p PotionKind) {
	g.Ident.PotionKnown[p] = true
	lvl := g.curLevel()
	switch p {
	case PotionHealing:
		g.Hero.HP = g.Hero.EffectiveMaxHP()
		delete(g.Hero.Buffs, BuffPoison)
		delete(g.Hero.Buffs, BuffBleeding)
		delete(g.Hero.Buffs, BuffOoze)
		delete(g.Hero.Buffs, BuffCrippled)
		g.log("Your wounds are completely healed!", ToneGood)
		g.addFloat(g.Hero.Pos, "HEALED!", color.RGBA{110, 255, 140, 255})
	case PotionStrength:
		g.Hero.STR++
		g.log(fmt.Sprintf("Newfound strength surges through you! (STR %d)", g.Hero.STR), ToneSpecial)
		g.addFloat(g.Hero.Pos, "+1 STR", color.RGBA{255, 224, 96, 255})
	case PotionLiquidFlame:
		hits := 0
		for _, m := range lvl.Mobs {
			if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] && m.Pos.DistCheb(g.Hero.Pos) <= 4 {
				m.AddBuff(BuffBurning, 7)
				m.HP -= 6 + g.Depth
				if m.HP <= 0 {
					g.onMobKilled(m)
				}
				hits++
			}
		}
		if hits > 0 {
			g.log(fmt.Sprintf("You hurl Liquid Flame, igniting %d foe(s)!", hits), ToneSpecial)
		} else {
			g.Hero.AddBuff(BuffBurning, 3)
			g.log("Liquid Flame splashes onto you!", ToneWarn)
		}
	case PotionFrost:
		for _, m := range lvl.Mobs {
			if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] && m.Pos.DistCheb(g.Hero.Pos) <= 4 {
				m.AddBuff(BuffChilled, 8)
				m.AddBuff(BuffParalyzed, 3)
			}
		}
		g.log("A wave of freezing frost chills nearby foes!", ToneSpecial)
	case PotionToxicGas:
		for _, m := range lvl.Mobs {
			if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] && m.Pos.DistCheb(g.Hero.Pos) <= 5 {
				m.AddBuff(BuffPoison, 8)
			}
		}
		g.log("Choking toxic clouds envelop nearby enemies!", ToneSpecial)
	case PotionLevitation:
		g.Hero.AddBuff(BuffLevitation, 20)
		g.log("You float gently into the air!", ToneSpecial)
	case PotionInvisibility:
		g.Hero.AddBuff(BuffInvisible, 20)
		g.log("You fade from sight!", ToneSpecial)
	case PotionMindVision:
		g.Hero.AddBuff(BuffMindVision, 25)
		g.recomputeFOV()
		g.log("Your mind expands — you sense every creature on this floor!", ToneSpecial)
	case PotionHaste:
		g.Hero.AddBuff(BuffHaste, 20)
		g.log("Time slows around you as you accelerate!", ToneSpecial)
	case PotionPurification:
		g.Hero.Buffs = make(map[BuffKind]int)
		g.Hero.AddBuff(BuffBarkskin, 12)
		g.Hero.AddBuff(BuffBlessed, 12)
		g.log("A purifying aura cleanses all ailments and fortifies you!", ToneGood)
	}
}

func (g *Game) readScroll(sc ScrollKind) {
	lvl := g.curLevel()
	switch sc {
	case ScrollMagicMapping:
		for i := range lvl.Visited {
			lvl.Visited[i] = true
		}
		for _, tr := range lvl.Traps {
			tr.Visible = true
		}
		for i, t := range lvl.Tiles {
			if t == TileSecretDoor {
				lvl.Tiles[i] = TileDoor
			}
		}
		g.log("The entire layout of this floor is revealed!", ToneSpecial)
	case ScrollTeleport:
		g.teleportHero()
	case ScrollLullaby:
		for _, m := range lvl.Mobs {
			if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
				m.AddBuff(BuffSleep, 8)
				m.State = AIStateSleep
			}
		}
		g.log("A soothing melody lulls nearby enemies to sleep.", ToneSpecial)
	case ScrollRage:
		for _, m := range lvl.Mobs {
			if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
				m.AddBuff(BuffTerror, 5)
			}
		}
		g.log("A crimson shockwave sends foes into disarray!", ToneSpecial)
	case ScrollTerror:
		for _, m := range lvl.Mobs {
			if m.Alive() && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
				m.AddBuff(BuffTerror, 10)
			}
		}
		g.log("A dread flash of light terrifies your enemies!", ToneSpecial)
	case ScrollRetribution:
		dmg := 12 + g.Depth*3
		hits := 0
		for _, m := range lvl.Mobs {
			if m.Alive() && !m.Invuln && lvl.Visible[lvl.Idx(m.Pos.X, m.Pos.Y)] {
				m.HP -= dmg
				g.addFloat(m.Pos, fmt.Sprintf("%d", dmg), color.RGBA{255, 240, 140, 255})
				if m.HP <= 0 {
					g.onMobKilled(m)
				}
				hits++
			}
		}
		g.log(fmt.Sprintf("Blinding retribution blasts %d visible foe(s)!", hits), ToneSpecial)
	}
}

func (g *Game) DropBagItem(idx int) {
	if idx < 0 || idx >= len(g.Hero.Bag) || g.Over {
		return
	}
	it := g.Hero.Bag[idx]
	g.Hero.Bag = append(g.Hero.Bag[:idx], g.Hero.Bag[idx+1:]...)
	g.curLevel().DropItem(g.Hero.Pos, it)
	g.log(fmt.Sprintf("Dropped %s.", it.Name(&g.Ident)), ToneNormal)
	g.endHeroTurn()
}

func (g *Game) BuyShopItem(idx int) bool {
	lvl := g.curLevel()
	if idx < 0 || idx >= len(lvl.ShopStock) {
		return false
	}
	si := lvl.ShopStock[idx]
	if g.Hero.Gold < si.Price {
		g.log("Not enough gold!", ToneWarn)
		return false
	}
	if !g.addBagItem(si.Item) {
		return false
	}
	g.Hero.Gold -= si.Price
	lvl.ShopStock = append(lvl.ShopStock[:idx], lvl.ShopStock[idx+1:]...)
	g.log(fmt.Sprintf("Bought %s for %d gold.", si.Item.Name(&g.Ident), si.Price), ToneGood)
	return true
}

// ---- Turn Progression ----

func (g *Game) endHeroTurn() {
	if g.Over {
		return
	}
	g.Turns++

	// 1. Hero status debuffs
	if g.Hero.HasBuff(BuffBurning) {
		g.damageHero(2+g.Depth/5, "Fire", true)
	}
	if g.Hero.HasBuff(BuffPoison) {
		g.damageHero(2+g.Depth/6, "Poison", true)
	}
	if g.Hero.HasBuff(BuffOoze) {
		g.damageHero(2+g.Depth/5, "Caustic Ooze", true)
	}
	if g.Hero.HasBuff(BuffBleeding) {
		g.damageHero(2+g.Depth/5, "Bleeding", true)
	}
	if g.Over {
		return
	}
	for b, t := range g.Hero.Buffs {
		if t <= 1 {
			delete(g.Hero.Buffs, b)
		} else {
			g.Hero.Buffs[b] = t - 1
		}
	}

	// 2. Hunger & Natural Regeneration
	prevHunger := g.Hero.Hunger
	g.Hero.Hunger++
	if prevHunger < HungerHungry && g.Hero.Hunger >= HungerHungry {
		g.log("You are getting hungry.", ToneWarn)
	} else if prevHunger < HungerStarving && g.Hero.Hunger >= HungerStarving {
		g.log("You are starving! Eat food soon!", ToneBad)
	}
	if g.Hero.Hunger >= HungerStarving {
		if g.Turns%8 == 0 {
			g.damageHero(1, "Starvation", true)
			if g.Over {
				return
			}
		}
	} else if g.Hero.HP < g.Hero.EffectiveMaxHP() {
		rate := 0.14
		if g.Hero.Hunger >= HungerHungry {
			rate = 0.06
		}
		g.Hero.RegenAcc += rate
		if g.Hero.RegenAcc >= 1.0 {
			g.Hero.RegenAcc -= 1.0
			g.Hero.HP = min(g.Hero.EffectiveMaxHP(), g.Hero.HP+1)
		}
	}

	// Warrior Broken Seal shield regen
	if g.Hero.Class == ClassWarrior && g.Hero.Armor != nil && g.Hero.Armor.HasSeal && g.Hero.Shield < g.Hero.MaxShield {
		g.Hero.ShieldAcc += 0.25
		if g.Hero.ShieldAcc >= 1.0 {
			g.Hero.ShieldAcc -= 1.0
			g.Hero.Shield++
		}
	}

	// Recharge wands, Mage's Staff, and Cloak of Shadows
	wandRate := 0.06
	if g.Hero.Class == ClassMage {
		wandRate = 0.12
	}
	recharge := func(it *Item, rate float64) {
		if it == nil || it.Charges >= it.MaxCharges {
			return
		}
		it.ChargeFrac += rate
		if it.ChargeFrac >= 1.0 {
			it.ChargeFrac -= 1.0
			it.Charges++
		}
	}
	if g.Hero.Weapon != nil && g.Hero.Weapon.Weapon == WepMagesStaff {
		recharge(g.Hero.Weapon, wandRate)
	}
	if g.Hero.Artifact != nil && !g.Hero.HasBuff(BuffInvisible) {
		recharge(g.Hero.Artifact, 0.08)
	}
	for i := range g.Hero.Bag {
		if g.Hero.Bag[i].Cat == CatWand {
			recharge(&g.Hero.Bag[i], wandRate)
		}
	}

	// 3. Mob turns (Haste/Ring of Haste lets hero act twice per mob turn!)
	heroSpeed := 1.0
	if g.Hero.HasBuff(BuffHaste) {
		heroSpeed *= 2.0
	}
	if g.Hero.Ring != nil && g.Hero.Ring.Ring == RingHaste {
		heroSpeed *= 1.2 + 0.1*float64(g.Hero.Ring.Level)
	}
	if g.Hero.HasBuff(BuffCrippled) || g.Hero.HasBuff(BuffChilled) {
		heroSpeed *= 0.6
	}
	turnCost := 1.0 / heroSpeed

	lvl := g.curLevel()
	for _, m := range lvl.Mobs {
		if !m.Alive() {
			continue
		}
		spd := m.Speed
		if m.HasBuff(BuffChilled) {
			spd *= 0.5
		}
		m.Energy += spd * turnCost
		for m.Energy >= 1.0 && m.Alive() && !g.Over {
			m.Energy -= 1.0
			g.actMob(m)
		}
		if g.Over {
			break
		}
	}

	// Periodic dungeon respawn on non-boss, non-amulet floors
	if !IsBossDepth(g.Depth) && g.Depth < MaxDepth {
		lvl.SpawnTimer++
		if lvl.SpawnTimer >= 55 {
			lvl.SpawnTimer = 0
			alive := 0
			for _, m := range lvl.Mobs {
				if m.Alive() {
					alive++
				}
			}
			if alive < 8 {
				for tries := 0; tries < 25; tries++ {
					x := 1 + g.rng.IntN(lvl.Width-2)
					y := 1 + g.rng.IntN(lvl.Height-2)
					p := Point{x, y}
					if lvl.TileAt(x, y).Passable() && !lvl.Visible[lvl.Idx(x, y)] && lvl.MobAt(x, y) == nil && p.DistCheb(g.Hero.Pos) > 8 {
						lvl.Mobs = append(lvl.Mobs, NewMob(PickMobForDepth(g.Depth, g.rng), g.Depth, p))
						break
					}
				}
			}
		}
	}

	g.recomputeFOV()
}

// ---- Save / Load & Rankings ----

func SaveGame(dir string, g *Game) error {
	if g == nil || dir == "" {
		return nil
	}
	data, err := json.Marshal(g)
	if err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(dir, "save.json"), data, 0o644)
}

func LoadGame(dir string) (*Game, error) {
	data, err := os.ReadFile(filepath.Join(dir, "save.json"))
	if err != nil {
		return nil, err
	}
	var g Game
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, err
	}
	g.initTransient()
	g.recomputeFOV()
	return &g, nil
}

func DeleteSave(dir string) {
	_ = os.Remove(filepath.Join(dir, "save.json"))
}

func HasSave(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "save.json"))
	return err == nil
}

func LoadRankings(dir string) []RunRecord {
	data, err := os.ReadFile(filepath.Join(dir, "rankings.json"))
	if err != nil {
		return nil
	}
	var recs []RunRecord
	_ = json.Unmarshal(data, &recs)
	return recs
}

func SaveRanking(dir string, g *Game) {
	if dir == "" || g == nil {
		return
	}
	recs := LoadRankings(dir)
	cause := g.DeathCause
	if g.Victory {
		cause = "Obtained the Amulet of Yendor!"
	}
	recs = append(recs, RunRecord{
		Class:   g.Hero.Class,
		Depth:   g.MaxDepth,
		Level:   g.Hero.Level,
		Score:   g.Score(),
		Victory: g.Victory,
		Cause:   cause,
		Turns:   g.Turns,
		Date:    time.Now().Format("2006-01-02"),
	})
	sort.Slice(recs, func(i, j int) bool {
		if recs[i].Victory != recs[j].Victory {
			return recs[i].Victory
		}
		return recs[i].Score > recs[j].Score
	})
	if len(recs) > 10 {
		recs = recs[:10]
	}
	if b, err := json.MarshalIndent(recs, "", "  "); err == nil {
		_ = atomicfile.Write(filepath.Join(dir, "rankings.json"), b, 0o644)
	}
}
