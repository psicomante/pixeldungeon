package main

import (
	"fmt"
	"image/color"
	"math/rand/v2"
)

// MobKind enumerates all enemies and bosses across the 5 regions.
type MobKind int

const (
	// Sewers (1-5)
	MobRat MobKind = iota
	MobAlbinoRat
	MobSnake
	MobGnoll
	MobCrab
	MobSlime
	MobGoo // Boss Depth 5
	// Prison (6-10)
	MobSkeleton
	MobThief
	MobGuard
	MobDM100
	MobNecromancer
	MobTengu // Boss Depth 10
	// Caves (11-15)
	MobBat
	MobBrute
	MobShaman
	MobSpinner
	MobDM200
	MobDM300 // Boss Depth 15
	MobPylon // DM-300 Power Pylon
	// Dwarven City (16-20)
	MobGhoul
	MobElemental
	MobWarlock
	MobMonk
	MobGolem
	MobDwarfKing // Boss Depth 20
	// Demon Halls (21-25)
	MobRipper
	MobSuccubus
	MobEvilEye
	MobScorpio
	MobYog         // Boss Depth 25
	MobBurningFist // Yog Fist
	MobRottingFist // Yog Fist
	MobLarva       // Yog Spawn
	// Special
	MobMimic
)

type AIState int

const (
	AIStateSleep AIState = iota
	AIStateWander
	AIStateHunt
	AIStateFlee
)

// Mob represents a live monster, boss, or pylon on a dungeon level.
type Mob struct {
	ID         int              `json:"id"`
	Kind       MobKind          `json:"kind"`
	Name       string           `json:"name"`
	Pos        Point            `json:"pos"`
	HP         int              `json:"hp"`
	MaxHP      int              `json:"max_hp"`
	AtkMin     int              `json:"atk_min"`
	AtkMax     int              `json:"atk_max"`
	Acc        int              `json:"acc"`
	Eva        int              `json:"eva"`
	DR         int              `json:"dr"`
	EXP        int              `json:"exp"`
	MaxLvl     int              `json:"max_lvl"`
	Speed      float64          `json:"speed"`
	Range      int              `json:"range"`
	Flying     bool             `json:"flying"`
	Boss       bool             `json:"boss"`
	State      AIState          `json:"state"`
	Target     Point            `json:"target"`
	Charge     int              `json:"charge"` // Goo pump-up, Evil Eye laser, DM-300 supercharge
	Invuln     bool             `json:"invuln"` // DM-300 while pylon active / Yog while fist alive
	StolenItem *Item            `json:"stolen_item,omitempty"`
	Buffs      map[BuffKind]int `json:"buffs,omitempty"`
	Energy     float64          `json:"energy"`
	FacingLeft bool             `json:"facing_left"`
}

func (m *Mob) Alive() bool { return m.HP > 0 }

func (m *Mob) AddBuff(b BuffKind, turns int) {
	if m.Buffs == nil {
		m.Buffs = make(map[BuffKind]int)
	}
	if m.Buffs[b] < turns {
		m.Buffs[b] = turns
	}
}

func (m *Mob) HasBuff(b BuffKind) bool {
	return m.Buffs != nil && m.Buffs[b] > 0
}

func NewMob(kind MobKind, depth int, pos Point) *Mob {
	m := &Mob{
		Kind:  kind,
		Pos:   pos,
		Speed: 1.0,
		Range: 1,
		State: AIStateWander,
		Buffs: make(map[BuffKind]int),
	}
	switch kind {
	// ---- Sewers ----
	case MobRat:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Marsupial Rat", 8, 1, 4, 8, 2, 1, 1, 5
	case MobAlbinoRat:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Albino Rat", 15, 2, 5, 9, 3, 1, 2, 6
	case MobSnake:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Sewer Snake", 4, 1, 4, 10, 22, 0, 2, 6
	case MobGnoll:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Gnoll Scout", 12, 1, 6, 10, 4, 2, 2, 8
	case MobCrab:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Sewer Crab", 15, 1, 7, 12, 5, 4, 4, 9
		m.Speed = 1.5
	case MobSlime:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Caustic Slime", 20, 2, 5, 12, 5, 2, 4, 9
	case MobGoo:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Goo", 100, 3, 9, 15, 8, 2, 15, 12
		m.Boss = true

	// ---- Prison ----
	case MobSkeleton:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Skeleton", 25, 2, 10, 12, 9, 5, 5, 11
	case MobThief:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Crazy Thief", 20, 2, 9, 12, 12, 3, 5, 11
	case MobGuard:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Prison Guard", 40, 4, 12, 14, 10, 7, 7, 14
	case MobDM100:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "DM-100", 20, 3, 10, 14, 8, 4, 6, 13
		m.Range = 5
	case MobNecromancer:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Necromancer", 38, 4, 11, 14, 11, 5, 8, 14
		m.Range = 4
	case MobTengu:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Tengu", 160, 6, 13, 20, 14, 5, 25, 17
		m.Range = 6
		m.Boss = true

	// ---- Caves ----
	case MobBat:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Vampire Bat", 32, 5, 16, 16, 15, 4, 7, 16
		m.Speed = 1.5
		m.Flying = true
	case MobBrute:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Gnoll Brute", 45, 6, 22, 18, 13, 8, 8, 17
	case MobShaman:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Gnoll Shaman", 35, 5, 14, 18, 14, 4, 8, 17
		m.Range = 5
	case MobSpinner:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Cave Spinner", 50, 9, 18, 20, 16, 6, 9, 18
	case MobDM200:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "DM-200", 75, 10, 22, 20, 10, 10, 11, 19
		m.Speed = 0.75
	case MobPylon:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Power Pylon", 45, 0, 0, 1, 0, 2, 5, 22
	case MobDM300:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "DM-300", 280, 12, 24, 24, 14, 10, 35, 22
		m.Boss = true

	// ---- Dwarven City ----
	case MobGhoul:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Dwarven Ghoul", 48, 14, 22, 24, 18, 6, 9, 21
	case MobElemental:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Fire Elemental", 62, 16, 25, 25, 20, 5, 11, 22
		m.Flying = true
		m.Range = 4
	case MobWarlock:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Dwarf Warlock", 70, 14, 22, 25, 18, 8, 12, 23
		m.Range = 6
	case MobMonk:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Dwarf Monk", 70, 12, 24, 28, 24, 4, 12, 23
		m.Speed = 1.4
	case MobGolem:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Dwarven Golem", 115, 20, 30, 26, 14, 12, 14, 24
		m.Speed = 0.85
	case MobDwarfKing:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "King of Dwarves", 350, 16, 28, 30, 20, 10, 45, 26
		m.Boss = true

	// ---- Demon Halls ----
	case MobRipper:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Ripper Demon", 65, 18, 28, 30, 22, 6, 12, 27
		m.Speed = 1.25
	case MobSuccubus:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Succubus", 85, 22, 32, 34, 24, 10, 14, 28
	case MobEvilEye:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Evil Eye", 105, 22, 34, 34, 22, 10, 16, 29
		m.Flying = true
		m.Range = 7
	case MobScorpio:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Scorpio", 110, 26, 40, 36, 24, 12, 16, 30
		m.Range = 6
	case MobLarva:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "God's Larva", 35, 16, 24, 30, 18, 4, 2, 30
	case MobBurningFist:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Burning Fist", 180, 22, 36, 36, 20, 12, 20, 30
		m.Range = 5
		m.Boss = true
	case MobRottingFist:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Rotting Fist", 200, 24, 38, 36, 16, 14, 20, 30
		m.Boss = true
	case MobYog:
		m.Name, m.MaxHP, m.AtkMin, m.AtkMax, m.Acc, m.Eva, m.DR, m.EXP, m.MaxLvl = "Yog-Dzewa", 450, 20, 34, 38, 12, 10, 80, 30
		m.Range = 7
		m.Boss = true

	// ---- Mimic ----
	case MobMimic:
		m.Name = "Mimic"
		m.MaxHP = 12 + depth*5
		m.AtkMin = 2 + depth
		m.AtkMax = 5 + depth*2
		m.Acc = 8 + depth*2
		m.Eva = 5 + depth
		m.DR = depth / 2
		m.EXP = 4 + depth/2
		m.MaxLvl = depth + 6
	}
	m.HP = m.MaxHP
	return m
}

func PickMobForDepth(depth int, rng *rand.Rand) MobKind {
	switch depth {
	case 1:
		return pickWeighted(rng, []MobKind{MobRat, MobSnake}, []int{75, 25})
	case 2:
		return pickWeighted(rng, []MobKind{MobRat, MobAlbinoRat, MobSnake, MobGnoll}, []int{40, 15, 20, 25})
	case 3:
		return pickWeighted(rng, []MobKind{MobRat, MobGnoll, MobCrab, MobSnake}, []int{20, 40, 25, 15})
	case 4:
		return pickWeighted(rng, []MobKind{MobGnoll, MobCrab, MobSlime, MobAlbinoRat}, []int{30, 35, 25, 10})
	case 6:
		return pickWeighted(rng, []MobKind{MobSkeleton, MobThief, MobDM100}, []int{45, 35, 20})
	case 7:
		return pickWeighted(rng, []MobKind{MobSkeleton, MobThief, MobDM100, MobGuard}, []int{35, 25, 20, 20})
	case 8, 9:
		return pickWeighted(rng, []MobKind{MobSkeleton, MobGuard, MobDM100, MobNecromancer, MobThief}, []int{25, 28, 18, 19, 10})
	case 11:
		return pickWeighted(rng, []MobKind{MobBat, MobBrute, MobShaman}, []int{45, 35, 20})
	case 12:
		return pickWeighted(rng, []MobKind{MobBat, MobBrute, MobShaman, MobSpinner}, []int{30, 30, 20, 20})
	case 13, 14:
		return pickWeighted(rng, []MobKind{MobBat, MobBrute, MobShaman, MobSpinner, MobDM200}, []int{20, 25, 18, 22, 15})
	case 16:
		return pickWeighted(rng, []MobKind{MobGhoul, MobElemental, MobWarlock}, []int{45, 35, 20})
	case 17:
		return pickWeighted(rng, []MobKind{MobGhoul, MobElemental, MobWarlock, MobMonk}, []int{30, 25, 25, 20})
	case 18, 19:
		return pickWeighted(rng, []MobKind{MobGhoul, MobElemental, MobWarlock, MobMonk, MobGolem}, []int{20, 20, 20, 22, 18})
	case 21:
		return pickWeighted(rng, []MobKind{MobRipper, MobSuccubus}, []int{55, 45})
	case 22:
		return pickWeighted(rng, []MobKind{MobRipper, MobSuccubus, MobEvilEye}, []int{35, 35, 30})
	default:
		return pickWeighted(rng, []MobKind{MobRipper, MobSuccubus, MobEvilEye, MobScorpio}, []int{25, 25, 25, 25})
	}
}

func pickWeighted(rng *rand.Rand, kinds []MobKind, weights []int) MobKind {
	total := 0
	for _, w := range weights {
		total += w
	}
	r := rng.IntN(total)
	acc := 0
	for i, w := range weights {
		acc += w
		if r < acc {
			return kinds[i]
		}
	}
	return kinds[0]
}

// actMob executes one turn of monster/boss AI.
func (g *Game) actMob(m *Mob) {
	if !m.Alive() {
		return
	}
	lvl := g.curLevel()

	// Process mob debuffs
	if m.HasBuff(BuffBurning) {
		dmg := 2 + g.Depth/4
		m.HP -= dmg
		g.addFloat(m.Pos, fmt.Sprintf("-%d", dmg), color.RGBA{255, 140, 60, 255})
		if m.HP <= 0 {
			g.onMobKilled(m)
			return
		}
	}
	if m.HasBuff(BuffPoison) {
		dmg := 2 + g.Depth/5
		m.HP -= dmg
		g.addFloat(m.Pos, fmt.Sprintf("-%d", dmg), color.RGBA{120, 224, 96, 255})
		if m.HP <= 0 {
			g.onMobKilled(m)
			return
		}
	}
	for b, t := range m.Buffs {
		if t <= 1 {
			delete(m.Buffs, b)
		} else {
			m.Buffs[b] = t - 1
		}
	}
	if m.HasBuff(BuffParalyzed) || m.HasBuff(BuffSleep) {
		return
	}

	// Power Pylons don't move; they just shield DM-300.
	if m.Kind == MobPylon {
		return
	}

	// Goo regenerates 1 HP/turn in water
	if m.Kind == MobGoo && lvl.TileAt(m.Pos.X, m.Pos.Y) == TileWater && m.HP < m.MaxHP {
		m.HP = min(m.MaxHP, m.HP+2)
	}

	dist := m.Pos.DistCheb(g.Hero.Pos)
	canSeeHero := !g.Hero.HasBuff(BuffInvisible) && dist <= 8 && lvl.HasLOS(m.Pos, g.Hero.Pos)

	if m.State == AIStateSleep {
		if canSeeHero && (dist <= 4 || m.Boss) {
			m.State = AIStateHunt
			m.Target = g.Hero.Pos
			if m.Boss {
				g.log(fmt.Sprintf("%s notices you!", m.Name), ToneBad)
			}
		}
		return
	}

	if canSeeHero {
		m.State = AIStateHunt
		m.Target = g.Hero.Pos
	}

	// Terror makes enemies flee
	if m.HasBuff(BuffTerror) || m.State == AIStateFlee {
		g.mobFleeStep(m)
		return
	}

	// ---- Special Boss Mechanics ----
	if m.Boss {
		if g.actBossSpecial(m, canSeeHero, dist) {
			return
		}
	}

	// Evil Eye charged Deathgaze
	if m.Kind == MobEvilEye {
		if m.Charge > 0 {
			m.Charge--
			if m.Charge == 0 && canSeeHero {
				g.addProjectile(m.Pos, g.Hero.Pos, color.RGBA{255, 80, 220, 255})
				dmg := 26 + g.rng.IntN(16)
				g.damageHero(dmg, "Evil Eye's Deathgaze", true)
				return
			}
			return
		}
		if canSeeHero && dist <= 7 && g.rng.IntN(100) < 35 {
			m.Charge = 2
			g.log("Evil Eye is charging its Deathgaze!", ToneWarn)
			g.addFloat(m.Pos, "CHARGING!", color.RGBA{255, 110, 230, 255})
			return
		}
	}

	// Scorpio kites away if adjacent
	if m.Kind == MobScorpio && dist == 1 && canSeeHero && g.rng.IntN(100) < 60 {
		g.mobFleeStep(m)
		return
	}

	// Adjacent melee attack
	if dist == 1 && canSeeHero {
		g.mobMeleeAttack(m)
		return
	}

	// Ranged attack
	if m.Range > 1 && canSeeHero && dist <= m.Range {
		g.mobRangedAttack(m)
		return
	}

	// Move toward hero or wander
	if m.State == AIStateHunt {
		if m.Pos == m.Target {
			m.State = AIStateWander
		} else if np, ok := lvl.NextStepToward(m.Pos, m.Target, m.Flying); ok && np != g.Hero.Pos {
			if np.X < m.Pos.X {
				m.FacingLeft = true
			} else if np.X > m.Pos.X {
				m.FacingLeft = false
			}
			m.Pos = np
		}
	} else if g.rng.IntN(100) < 40 {
		dirs := [4]Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
		d := dirs[g.rng.IntN(4)]
		np := Point{m.Pos.X + d.X, m.Pos.Y + d.Y}
		if lvl.InBounds(np.X, np.Y) && lvl.TileAt(np.X, np.Y).Passable() && lvl.MobAt(np.X, np.Y) == nil && np != g.Hero.Pos && !lvl.IsShopkeeperAt(np.X, np.Y) {
			m.Pos = np
		}
	}
}

func (g *Game) actBossSpecial(m *Mob, canSeeHero bool, dist int) bool {
	lvl := g.curLevel()
	switch m.Kind {
	case MobGoo:
		if m.Charge > 0 {
			m.Charge--
			if m.Charge == 0 {
				if dist <= 2 {
					dmg := 14 + g.rng.IntN(10)
					g.log("Goo unleashes a massive caustic blast!", ToneBad)
					g.damageHero(dmg, "Goo's pumped-up blast", false)
					g.Hero.AddBuff(BuffOoze, 6)
				} else {
					g.log("You dodged Goo's pumped-up blast!", ToneGood)
				}
				return true
			}
			g.addFloat(m.Pos, "PUMPING!", color.RGBA{180, 90, 255, 255})
			return true
		}
		if canSeeHero && dist <= 2 && g.rng.IntN(100) < 28 {
			m.Charge = 2
			g.log("Goo is pumping itself up! Move back!", ToneWarn)
			g.addFloat(m.Pos, "!!!", color.RGBA{255, 80, 80, 255})
			return true
		}

	case MobTengu:
		if canSeeHero && g.rng.IntN(100) < 30 {
			// Teleport to a random open arena tile away from hero
			for tries := 0; tries < 25; tries++ {
				tx := 9 + g.rng.IntN(18)
				ty := 7 + g.rng.IntN(12)
				p := Point{tx, ty}
				if lvl.TileAt(tx, ty).Passable() && lvl.MobAt(tx, ty) == nil && p.DistCheb(g.Hero.Pos) >= 3 {
					m.Pos = p
					g.log("Tengu vanishes in a puff of smoke!", ToneWarn)
					g.addFloat(m.Pos, "POOF", color.RGBA{200, 200, 220, 255})
					return true
				}
			}
		}

	case MobDM300:
		// Check if any pylon is still alive when DM-300 drops below 65% or 35% HP
		if !m.Invuln && ((lvl.BossPhase == 0 && m.HP <= m.MaxHP*2/3) || (lvl.BossPhase == 1 && m.HP <= m.MaxHP/3)) {
			// Activate an alive pylon
			for _, other := range lvl.Mobs {
				if other.Kind == MobPylon && other.Alive() && other.State == AIStateSleep {
					other.State = AIStateHunt
					m.Invuln = true
					lvl.BossPhase++
					g.log("DM-300 supercharges! Destroy the active Power Pylon!", ToneBad)
					g.addFloat(m.Pos, "SHIELDED!", color.RGBA{100, 220, 255, 255})
					return true
				}
			}
		}

	case MobDwarfKing:
		// Summon undead minions at 75% and 40% HP
		if (lvl.BossPhase == 0 && m.HP <= m.MaxHP*3/4) || (lvl.BossPhase == 1 && m.HP <= m.MaxHP*2/5) {
			lvl.BossPhase++
			pedestals := []Point{{10, 8}, {25, 8}, {10, 17}, {25, 17}}
			summoned := 0
			for i, p := range pedestals {
				if lvl.MobAt(p.X, p.Y) == nil && p != g.Hero.Pos {
					kind := MobGhoul
					if i%2 == 1 {
						kind = MobWarlock
					}
					if lvl.BossPhase == 2 && i == 0 {
						kind = MobMonk
					}
					sub := NewMob(kind, 20, p)
					sub.State = AIStateHunt
					sub.Target = g.Hero.Pos
					lvl.Mobs = append(lvl.Mobs, sub)
					summoned++
					if summoned >= 2 {
						break
					}
				}
			}
			g.log("The Dwarf King summons his undead court!", ToneBad)
			return true
		}

	case MobYog:
		// Spawn Burning Fist at 75% HP and Rotting Fist at 40% HP; Yog is shielded while a fist lives!
		fistAlive := false
		for _, other := range lvl.Mobs {
			if other.Alive() && (other.Kind == MobBurningFist || other.Kind == MobRottingFist) {
				fistAlive = true
				break
			}
		}
		m.Invuln = fistAlive
		if !fistAlive && lvl.BossPhase == 0 && m.HP <= m.MaxHP*3/4 {
			lvl.BossPhase = 1
			fp := Point{13, 12}
			if lvl.MobAt(fp.X, fp.Y) != nil || fp == g.Hero.Pos {
				fp = Point{21, 12}
			}
			f := NewMob(MobBurningFist, 25, fp)
			f.State = AIStateHunt
			f.Target = g.Hero.Pos
			lvl.Mobs = append(lvl.Mobs, f)
			m.Invuln = true
			g.log("Yog-Dzewa summons the Burning Fist! Defeat it to break Yog's shield!", ToneBad)
			return true
		}
		if !fistAlive && lvl.BossPhase == 1 && m.HP <= m.MaxHP*2/5 {
			lvl.BossPhase = 2
			fp := Point{21, 12}
			if lvl.MobAt(fp.X, fp.Y) != nil || fp == g.Hero.Pos {
				fp = Point{13, 12}
			}
			f := NewMob(MobRottingFist, 25, fp)
			f.State = AIStateHunt
			f.Target = g.Hero.Pos
			lvl.Mobs = append(lvl.Mobs, f)
			m.Invuln = true
			g.log("Yog-Dzewa summons the Rotting Fist!", ToneBad)
			return true
		}
		// Yog stays stationary and fires eye beams or spawns larvae
		if canSeeHero {
			if g.rng.IntN(100) < 35 && len(lvl.Mobs) < 8 {
				for _, d := range []Point{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
					lp := Point{m.Pos.X + d.X, m.Pos.Y + d.Y}
					if lvl.TileAt(lp.X, lp.Y).Passable() && lvl.MobAt(lp.X, lp.Y) == nil && lp != g.Hero.Pos {
						larva := NewMob(MobLarva, 25, lp)
						larva.State = AIStateHunt
						larva.Target = g.Hero.Pos
						lvl.Mobs = append(lvl.Mobs, larva)
						g.log("Yog-Dzewa spawns a God's Larva!", ToneWarn)
						return true
					}
				}
			}
			g.mobRangedAttack(m)
			return true
		}
		return true
	}
	return false
}

func (g *Game) mobFleeStep(m *Mob) {
	lvl := g.curLevel()
	best := m.Pos
	bestD := m.Pos.DistCheb(g.Hero.Pos)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			np := Point{m.Pos.X + dx, m.Pos.Y + dy}
			if !lvl.InBounds(np.X, np.Y) || !lvl.TileAt(np.X, np.Y).Passable() {
				continue
			}
			if lvl.MobAt(np.X, np.Y) != nil || np == g.Hero.Pos || lvl.IsShopkeeperAt(np.X, np.Y) {
				continue
			}
			d := np.DistCheb(g.Hero.Pos)
			if d > bestD {
				bestD = d
				best = np
			}
		}
	}
	m.Pos = best
}

func (g *Game) mobMeleeAttack(m *Mob) {
	if g.Hero.Pos.X < m.Pos.X {
		m.FacingLeft = true
	} else if g.Hero.Pos.X > m.Pos.X {
		m.FacingLeft = false
	}
	hitRoll := g.rng.IntN(max(1, m.Acc))
	evaRoll := g.rng.IntN(max(1, g.heroEvasion()))
	if hitRoll < evaRoll {
		g.addFloat(g.Hero.Pos, "DODGE", color.RGBA{180, 220, 255, 255})
		return
	}
	raw := m.AtkMin + g.rng.IntN(max(1, m.AtkMax-m.AtkMin+1))
	if m.Kind == MobBrute && m.HP < m.MaxHP/2 {
		raw = raw * 3 / 2
	}
	dealt := g.damageHero(raw, m.Name, false)

	// Special on-hit effects
	switch m.Kind {
	case MobAlbinoRat, MobRipper:
		if g.rng.IntN(3) == 0 {
			g.Hero.AddBuff(BuffBleeding, 4)
		}
	case MobGoo, MobSlime, MobRottingFist:
		if g.rng.IntN(2) == 0 {
			g.Hero.AddBuff(BuffOoze, 6)
			g.log("Caustic ooze clings to you! Step in water to wash it off!", ToneWarn)
		}
	case MobBat:
		if dealt > 0 {
			heal := max(1, dealt/2)
			m.HP = min(m.MaxHP, m.HP+heal)
			g.addFloat(m.Pos, fmt.Sprintf("+%d", heal), color.RGBA{120, 230, 120, 255})
		}
	case MobSpinner:
		g.Hero.AddBuff(BuffPoison, 5)
	case MobElemental, MobBurningFist:
		g.Hero.AddBuff(BuffBurning, 4)
	case MobThief:
		if m.StolenItem == nil && len(g.Hero.Bag) > 0 && g.rng.IntN(100) < 45 {
			for i, it := range g.Hero.Bag {
				if it.Cat != CatKey && it.Cat != CatWaterskin && it.Cat != CatArtifact && it.Cat != CatAmulet {
					cp := it
					cp.Qty = 1
					m.StolenItem = &cp
					if g.Hero.Bag[i].Qty > 1 {
						g.Hero.Bag[i].Qty--
					} else {
						g.Hero.Bag = append(g.Hero.Bag[:i], g.Hero.Bag[i+1:]...)
					}
					m.State = AIStateFlee
					g.log(fmt.Sprintf("Crazy Thief stole your %s!", cp.Name(&g.Ident)), ToneBad)
					break
				}
			}
		}
	case MobGuard:
		if g.rng.IntN(3) == 0 {
			g.Hero.AddBuff(BuffCrippled, 3)
		}
	case MobSuccubus:
		if g.rng.IntN(3) == 0 {
			g.Hero.AddBuff(BuffCharmed, 3)
		}
	}
}

func (g *Game) mobRangedAttack(m *Mob) {
	col := color.RGBA{255, 220, 120, 255}
	switch m.Kind {
	case MobDM100:
		col = color.RGBA{120, 220, 255, 255}
	case MobWarlock, MobShaman, MobYog:
		col = color.RGBA{190, 110, 255, 255}
	case MobBurningFist, MobElemental:
		col = color.RGBA{255, 130, 60, 255}
	}
	g.addProjectile(m.Pos, g.Hero.Pos, col)

	hitRoll := g.rng.IntN(max(1, m.Acc+4))
	evaRoll := g.rng.IntN(max(1, g.heroEvasion()))
	if hitRoll < evaRoll {
		g.addFloat(g.Hero.Pos, "DODGE", color.RGBA{180, 220, 255, 255})
		return
	}
	raw := m.AtkMin + g.rng.IntN(max(1, m.AtkMax-m.AtkMin+1))
	magic := m.Kind == MobDM100 || m.Kind == MobShaman || m.Kind == MobWarlock || m.Kind == MobYog || m.Kind == MobElemental
	g.damageHero(raw, m.Name, magic)

	switch m.Kind {
	case MobWarlock:
		if g.rng.IntN(3) == 0 {
			g.Hero.AddBuff(BuffDegraded, 5)
		}
	case MobScorpio:
		if g.rng.IntN(2) == 0 {
			g.Hero.AddBuff(BuffCrippled, 4)
		}
	case MobBurningFist, MobElemental:
		g.Hero.AddBuff(BuffBurning, 4)
	}
}
