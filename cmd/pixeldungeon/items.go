package main

import (
	"fmt"
	"math/rand/v2"
)

// ItemCat classifies inventory items.
type ItemCat int

const (
	CatWeapon ItemCat = iota
	CatArmor
	CatWand
	CatRing
	CatArtifact
	CatPotion
	CatScroll
	CatFood
	CatMissile
	CatKey
	CatGold
	CatDew
	CatAnkh
	CatWaterskin
	CatAmulet
)

// WeaponKind enumerates melee weapons (tiers 1..5).
type WeaponKind int

const (
	WepWornShortsword WeaponKind = iota
	WepMagesStaff
	WepDagger
	WepGloves
	WepShortsword
	WepHandAxe
	WepSpear
	WepQuarterstaff
	WepDirk
	WepSword
	WepMace
	WepScimitar
	WepRoundShield
	WepLongsword
	WepBattleAxe
	WepFlail
	WepRunicBlade
	WepAssassinsBlade
	WepGreatsword
	WepWarHammer
	WepGlaive
	WepGreataxe
	WepGreatshield
)

type WeaponSpec struct {
	Name        string
	Tier        int
	BaseMin     int
	BaseMax     int
	ScaleMin    int
	ScaleMax    int
	StrReq      int
	Reach       int
	BonusAcc    float64
	BonusDef    int
	SurpriseBns bool
	Sprite      int
}

var weaponSpecs = map[WeaponKind]WeaponSpec{
	WepWornShortsword: {"Worn Shortsword", 1, 1, 10, 1, 2, 10, 1, 1.0, 0, false, SprWornShortsword},
	WepMagesStaff:     {"Mage's Staff", 1, 1, 8, 1, 2, 10, 1, 1.0, 0, false, SprMagesStaff},
	WepDagger:         {"Dagger", 1, 1, 8, 1, 2, 10, 1, 1.0, 0, true, SprDagger},
	WepGloves:         {"Studded Gloves", 1, 1, 6, 1, 2, 10, 1, 1.15, 0, false, SprGloves},
	WepShortsword:     {"Shortsword", 2, 2, 15, 1, 3, 12, 1, 1.0, 0, false, SprShortsword},
	WepHandAxe:        {"Hand Axe", 2, 2, 12, 1, 3, 12, 1, 1.25, 0, false, SprHandAxe},
	WepSpear:          {"Spear", 2, 2, 20, 1, 4, 12, 2, 1.0, 0, false, SprSpear},
	WepQuarterstaff:   {"Quarterstaff", 2, 2, 12, 1, 3, 12, 1, 1.0, 2, false, SprQuarterstaff},
	WepDirk:           {"Dirk", 2, 2, 12, 1, 3, 12, 1, 1.0, 0, true, SprDirk},
	WepSword:          {"Sword", 3, 3, 20, 1, 4, 14, 1, 1.0, 0, false, SprSword},
	WepMace:           {"Mace", 3, 3, 16, 1, 4, 14, 1, 1.25, 0, false, SprMace},
	WepScimitar:       {"Scimitar", 3, 3, 17, 1, 4, 14, 1, 1.1, 0, false, SprScimitar},
	WepRoundShield:    {"Round Shield", 3, 3, 12, 1, 3, 14, 1, 1.0, 4, false, SprRoundShield},
	WepLongsword:      {"Longsword", 4, 4, 25, 1, 5, 16, 1, 1.0, 0, false, SprLongsword},
	WepBattleAxe:      {"Battle Axe", 4, 4, 20, 1, 5, 16, 1, 1.25, 0, false, SprBattleAxe},
	WepFlail:          {"Flail", 4, 4, 34, 1, 7, 16, 1, 0.85, 0, false, SprFlail},
	WepRunicBlade:     {"Runic Blade", 4, 4, 20, 1, 6, 16, 1, 1.0, 0, false, SprRunicBlade},
	WepAssassinsBlade: {"Assassin's Blade", 4, 4, 20, 1, 5, 16, 1, 1.0, 0, true, SprAssassinsBlade},
	WepGreatsword:     {"Greatsword", 5, 5, 30, 1, 6, 18, 1, 1.0, 0, false, SprGreatsword},
	WepWarHammer:      {"War Hammer", 5, 5, 24, 1, 6, 18, 1, 1.25, 0, false, SprWarHammer},
	WepGlaive:         {"Glaive", 5, 5, 40, 1, 8, 18, 2, 1.0, 0, false, SprGlaive},
	WepGreataxe:       {"Greataxe", 5, 5, 45, 1, 6, 20, 1, 1.0, 0, false, SprGreataxe},
	WepGreatshield:    {"Greatshield", 5, 5, 18, 1, 4, 18, 1, 1.0, 7, false, SprGreatshield},
}

// ArmorKind enumerates armor tiers 1..5.
type ArmorKind int

const (
	ArmorCloth ArmorKind = iota
	ArmorLeather
	ArmorMail
	ArmorScale
	ArmorPlate
)

type ArmorSpec struct {
	Name   string
	Tier   int
	StrReq int
	BaseDR int
	Sprite int
}

var armorSpecs = map[ArmorKind]ArmorSpec{
	ArmorCloth:   {"Cloth Armor", 1, 10, 2, SprArmorCloth},
	ArmorLeather: {"Leather Armor", 2, 12, 4, SprArmorLeather},
	ArmorMail:    {"Mail Armor", 3, 14, 6, SprArmorMail},
	ArmorScale:   {"Scale Armor", 4, 16, 8, SprArmorScale},
	ArmorPlate:   {"Plate Armor", 5, 18, 10, SprArmorPlate},
}

// PotionKind enumerates all 10 potions.
type PotionKind int

const (
	PotionHealing PotionKind = iota
	PotionStrength
	PotionLiquidFlame
	PotionFrost
	PotionToxicGas
	PotionLevitation
	PotionInvisibility
	PotionMindVision
	PotionHaste
	PotionPurification
	PotionCount
)

var potionNames = [PotionCount]string{
	"Potion of Healing",
	"Potion of Strength",
	"Potion of Liquid Flame",
	"Potion of Frost",
	"Potion of Toxic Gas",
	"Potion of Levitation",
	"Potion of Invisibility",
	"Potion of Mind Vision",
	"Potion of Haste",
	"Potion of Purity",
}

var potionColors = [PotionCount]string{
	"Crimson", "Amber", "Golden", "Jade", "Turquoise",
	"Azure", "Indigo", "Magenta", "Bistre", "Silver",
}

// ScrollKind enumerates all 9 scrolls.
type ScrollKind int

const (
	ScrollUpgrade ScrollKind = iota
	ScrollIdentify
	ScrollRemoveCurse
	ScrollMagicMapping
	ScrollTeleport
	ScrollLullaby
	ScrollRage
	ScrollTerror
	ScrollRetribution
	ScrollCount
)

var scrollNames = [ScrollCount]string{
	"Scroll of Upgrade",
	"Scroll of Identify",
	"Scroll of Remove Curse",
	"Scroll of Magic Mapping",
	"Scroll of Teleportation",
	"Scroll of Lullaby",
	"Scroll of Rage",
	"Scroll of Terror",
	"Scroll of Retribution",
}

var scrollRunes = [ScrollCount]string{
	"KAUNAN", "SOWILO", "LAGUZ", "YNGVI", "GYFU",
	"RAIDO", "ISAZ", "MANNAZ", "NAUDIZ",
}

// WandKind enumerates rechargeable wands.
type WandKind int

const (
	WandMagicMissile WandKind = iota
	WandFireblast
	WandFrost
	WandLightning
	WandDisintegration
	WandBlastWave
	WandCount
)

type WandSpec struct {
	Name   string
	Sprite int
	Desc   string
}

var wandSpecs = [WandCount]WandSpec{
	{"Wand of Magic Missile", SprWandBase + 0, "Fires pure arcane bolts."},
	{"Wand of Fireblast", SprWandBase + 1, "Scorches enemies and ignites them."},
	{"Wand of Frost", SprWandBase + 2, "Chills and slows foes with ice."},
	{"Wand of Lightning", SprWandBase + 3, "Arcs high-voltage lightning between foes."},
	{"Wand of Disintegration", SprWandBase + 4, "Piercing beam through walls and mobs."},
	{"Wand of Blast Wave", SprWandBase + 8, "Concussive blast knocking enemies back."},
}

// RingKind enumerates passive rings.
type RingKind int

const (
	RingMight RingKind = iota
	RingHaste
	RingEvasion
	RingAccuracy
	RingFuror
	RingTenacity
	RingCount
)

var ringNames = [RingCount]string{
	"Ring of Might",
	"Ring of Haste",
	"Ring of Evasion",
	"Ring of Accuracy",
	"Ring of Furor",
	"Ring of Tenacity",
}

// FoodKind enumerates food items.
type FoodKind int

const (
	FoodRation FoodKind = iota
	FoodPasty
	FoodMeat
	FoodSteak
)

// MissileKind enumerates thrown weapons & Spirit Bow.
type MissileKind int

const (
	MissileSpiritBow MissileKind = iota
	MissileKnife
	MissileShuriken
	MissileJavelin
	MissileTomahawk
)

// Item is any collectible, equippable, or consumable dungeon object.
type Item struct {
	ID         int         `json:"id"`
	Cat        ItemCat     `json:"cat"`
	Weapon     WeaponKind  `json:"weapon,omitempty"`
	Armor      ArmorKind   `json:"armor,omitempty"`
	Potion     PotionKind  `json:"potion,omitempty"`
	Scroll     ScrollKind  `json:"scroll,omitempty"`
	Wand       WandKind    `json:"wand,omitempty"`
	Ring       RingKind    `json:"ring,omitempty"`
	Food       FoodKind    `json:"food,omitempty"`
	Missile    MissileKind `json:"missile,omitempty"`
	Level      int         `json:"level,omitempty"`
	Qty        int         `json:"qty"`
	Charges    int         `json:"charges,omitempty"`
	MaxCharges int         `json:"max_charges,omitempty"`
	ChargeFrac float64     `json:"charge_frac,omitempty"`
	Cursed     bool        `json:"cursed,omitempty"`
	Identified bool        `json:"identified,omitempty"`
	GoldenKey  bool        `json:"golden_key,omitempty"`
	HasSeal    bool        `json:"has_seal,omitempty"` // Warrior's Broken Seal affixed
}

// IdentState tracks per-run randomized appearances & identified potions/scrolls.
type IdentState struct {
	PotionAppear [PotionCount]int  `json:"potion_appear"`
	PotionKnown  [PotionCount]bool `json:"potion_known"`
	ScrollAppear [ScrollCount]int  `json:"scroll_appear"`
	ScrollKnown  [ScrollCount]bool `json:"scroll_known"`
}

func NewIdentState(rng *rand.Rand) IdentState {
	var s IdentState
	pPerm := rng.Perm(int(PotionCount))
	for i := 0; i < int(PotionCount); i++ {
		s.PotionAppear[i] = pPerm[i]
	}
	sPerm := rng.Perm(int(ScrollCount))
	for i := 0; i < int(ScrollCount); i++ {
		s.ScrollAppear[i] = sPerm[i]
	}
	return s
}

func (it Item) Stackable() bool {
	switch it.Cat {
	case CatPotion, CatScroll, CatFood, CatGold, CatDew, CatKey:
		return true
	case CatMissile:
		return it.Missile != MissileSpiritBow
	default:
		return false
	}
}

func (it Item) CanStackWith(o Item) bool {
	if !it.Stackable() || it.Cat != o.Cat {
		return false
	}
	switch it.Cat {
	case CatPotion:
		return it.Potion == o.Potion
	case CatScroll:
		return it.Scroll == o.Scroll
	case CatFood:
		return it.Food == o.Food
	case CatMissile:
		return it.Missile == o.Missile && it.Level == o.Level
	case CatKey:
		return it.GoldenKey == o.GoldenKey
	case CatGold, CatDew:
		return true
	default:
		return false
	}
}

func (it Item) Sprite(id *IdentState) int {
	switch it.Cat {
	case CatWeapon:
		return weaponSpecs[it.Weapon].Sprite
	case CatArmor:
		return armorSpecs[it.Armor].Sprite
	case CatWand:
		return wandSpecs[it.Wand].Sprite
	case CatRing:
		return SprRingBase + int(it.Ring)
	case CatArtifact:
		return SprCloak
	case CatPotion:
		idx := int(it.Potion)
		if id != nil {
			idx = id.PotionAppear[it.Potion]
		}
		return SprPotionBase + idx
	case CatScroll:
		idx := int(it.Scroll)
		if id != nil {
			idx = id.ScrollAppear[it.Scroll]
		}
		return SprScrollBase + idx
	case CatFood:
		switch it.Food {
		case FoodPasty:
			return SprPasty
		case FoodMeat:
			return SprMeat
		case FoodSteak:
			return SprSteak
		default:
			return SprRation
		}
	case CatMissile:
		switch it.Missile {
		case MissileSpiritBow:
			return SprSpiritBow
		case MissileKnife:
			return SprThrowingKnife
		case MissileShuriken:
			return SprShuriken
		case MissileJavelin:
			return SprJavelin
		default:
			return SprTomahawk
		}
	case CatKey:
		if it.GoldenKey {
			return SprGoldenKey
		}
		return SprIronKey
	case CatGold:
		return SprGold
	case CatDew:
		return SprDewdrop
	case CatAnkh:
		return SprAnkh
	case CatWaterskin:
		return SprWaterskin
	case CatAmulet:
		return SprAmulet
	default:
		return 0
	}
}

func (it Item) Name(id *IdentState) string {
	lvlTag := ""
	if it.Identified && it.Level > 0 {
		lvlTag = fmt.Sprintf(" +%d", it.Level)
	}
	curseTag := ""
	if it.Identified && it.Cursed {
		curseTag = " (Cursed)"
	}
	switch it.Cat {
	case CatWeapon:
		base := weaponSpecs[it.Weapon].Name
		if it.Weapon == WepMagesStaff {
			return fmt.Sprintf("%s%s [%d/%d]", base, lvlTag, it.Charges, it.MaxCharges)
		}
		return base + lvlTag + curseTag
	case CatArmor:
		base := armorSpecs[it.Armor].Name
		if it.HasSeal {
			base += " [Seal]"
		}
		return base + lvlTag + curseTag
	case CatWand:
		return fmt.Sprintf("%s%s [%d/%d]", wandSpecs[it.Wand].Name, lvlTag, it.Charges, it.MaxCharges)
	case CatRing:
		return ringNames[it.Ring] + lvlTag + curseTag
	case CatArtifact:
		return fmt.Sprintf("Cloak of Shadows%s [%d/%d]", lvlTag, it.Charges, it.MaxCharges)
	case CatPotion:
		name := potionNames[it.Potion]
		if id != nil && !id.PotionKnown[it.Potion] {
			name = potionColors[id.PotionAppear[it.Potion]] + " Potion"
		}
		if it.Qty > 1 {
			return fmt.Sprintf("%s x%d", name, it.Qty)
		}
		return name
	case CatScroll:
		name := scrollNames[it.Scroll]
		if id != nil && !id.ScrollKnown[it.Scroll] {
			name = "Scroll of " + scrollRunes[id.ScrollAppear[it.Scroll]]
		}
		if it.Qty > 1 {
			return fmt.Sprintf("%s x%d", name, it.Qty)
		}
		return name
	case CatFood:
		var name string
		switch it.Food {
		case FoodPasty:
			name = "Pasty"
		case FoodMeat:
			name = "Mystery Meat"
		case FoodSteak:
			name = "Chargrilled Meat"
		default:
			name = "Ration of Food"
		}
		if it.Qty > 1 {
			return fmt.Sprintf("%s x%d", name, it.Qty)
		}
		return name
	case CatMissile:
		var name string
		switch it.Missile {
		case MissileSpiritBow:
			return fmt.Sprintf("Spirit Bow +%d", it.Level)
		case MissileKnife:
			name = "Throwing Knife"
		case MissileShuriken:
			name = "Shuriken"
		case MissileJavelin:
			name = "Javelin"
		default:
			name = "Tomahawk"
		}
		if it.Qty > 1 {
			return fmt.Sprintf("%s x%d", name, it.Qty)
		}
		return name
	case CatKey:
		if it.GoldenKey {
			return fmt.Sprintf("Golden Key x%d", it.Qty)
		}
		return fmt.Sprintf("Iron Key x%d", it.Qty)
	case CatGold:
		return fmt.Sprintf("%d Gold", it.Qty)
	case CatDew:
		return "Dewdrop"
	case CatAnkh:
		return "Ankh"
	case CatWaterskin:
		return fmt.Sprintf("Waterskin [%d/%d]", it.Charges, it.MaxCharges)
	case CatAmulet:
		return "Amulet of Yendor"
	default:
		return "Unknown Item"
	}
}

func (it Item) StrReq() int {
	switch it.Cat {
	case CatWeapon:
		req := weaponSpecs[it.Weapon].StrReq - strengthReduction(it.Level)
		return max(8, req)
	case CatArmor:
		req := armorSpecs[it.Armor].StrReq - strengthReduction(it.Level)
		return max(8, req)
	default:
		return 0
	}
}

// strengthReduction matches Shattered Pixel Dungeon's upgrade STR thresholds (+1, +3, +6, +10, +15).
func strengthReduction(lvl int) int {
	switch {
	case lvl >= 15:
		return 5
	case lvl >= 10:
		return 4
	case lvl >= 6:
		return 3
	case lvl >= 3:
		return 2
	case lvl >= 1:
		return 1
	default:
		return 0
	}
}

func (it Item) DamageRange() (int, int) {
	if it.Cat != CatWeapon {
		return 1, 5
	}
	sp := weaponSpecs[it.Weapon]
	return sp.BaseMin + sp.ScaleMin*it.Level, sp.BaseMax + sp.ScaleMax*it.Level
}

func (it Item) DefenseRange() (int, int) {
	if it.Cat != CatArmor {
		return 0, 0
	}
	sp := armorSpecs[it.Armor]
	mn := it.Level
	mx := sp.BaseDR + it.Level*(sp.Tier+1)
	if it.HasSeal {
		mx++
	}
	return mn, mx
}

func (it Item) Detail(id *IdentState) string {
	switch it.Cat {
	case CatWeapon:
		mn, mx := it.DamageRange()
		sp := weaponSpecs[it.Weapon]
		extra := ""
		if sp.Reach > 1 {
			extra += " Reach:2"
		}
		if sp.BonusDef > 0 {
			extra += fmt.Sprintf(" Block:+%d", sp.BonusDef)
		}
		if sp.SurpriseBns {
			extra += " Sneak+"
		}
		return fmt.Sprintf("T%d Melee  Dmg %d-%d  STR %d%s", sp.Tier, mn, mx, it.StrReq(), extra)
	case CatArmor:
		mn, mx := it.DefenseRange()
		sp := armorSpecs[it.Armor]
		return fmt.Sprintf("T%d Armor  Block %d-%d  STR %d", sp.Tier, mn, mx, it.StrReq())
	case CatWand:
		return fmt.Sprintf("Charges %d/%d  %s", it.Charges, it.MaxCharges, wandSpecs[it.Wand].Desc)
	case CatRing:
		return fmt.Sprintf("Passive ring +%d (equip to activate)", it.Level)
	case CatArtifact:
		return fmt.Sprintf("Charges %d/%d  Grants invisibility for surprise strikes", it.Charges, it.MaxCharges)
	case CatPotion:
		if id != nil && !id.PotionKnown[it.Potion] {
			return "Unidentified potion. Drink or use Scroll of Identify."
		}
		switch it.Potion {
		case PotionHealing:
			return "Fully restores HP and cures poison, bleeding & ooze."
		case PotionStrength:
			return "Permanently increases your Strength by +1."
		case PotionLiquidFlame:
			return "Ignites nearby foes and burns wooden barricades."
		case PotionFrost:
			return "Freezes and chills nearby enemies."
		case PotionToxicGas:
			return "Releases a cloud of deadly poison around enemies."
		case PotionLevitation:
			return "Float safely over traps and chasms for 20 turns."
		case PotionInvisibility:
			return "Become unseen for 20 turns (breaks on attack)."
		case PotionMindVision:
			return "Reveal all enemies on this floor for 25 turns."
		case PotionHaste:
			return "Move at double speed for 20 turns."
		case PotionPurification:
			return "Cleanses debuffs and shields against gas/elements."
		}
	case CatScroll:
		if id != nil && !id.ScrollKnown[it.Scroll] {
			return "Unidentified scroll. Read to discover its rune."
		}
		switch it.Scroll {
		case ScrollUpgrade:
			return "Permanently upgrades a weapon, armor, wand or ring by +1."
		case ScrollIdentify:
			return "Reveals the true nature and level of any item."
		case ScrollRemoveCurse:
			return "Uncurses your equipped gear and selected item."
		case ScrollMagicMapping:
			return "Reveals the entire floor layout, doors, and traps."
		case ScrollTeleport:
			return "Instantly teleports you to a random room on this floor."
		case ScrollLullaby:
			return "Puts nearby enemies into a deep sleep."
		case ScrollRage:
			return "Enrages enemies on the floor, distracting them."
		case ScrollTerror:
			return "Causes visible enemies to flee in terror."
		case ScrollRetribution:
			return "Blasts all visible enemies with arcane damage."
		}
	case CatFood:
		switch it.Food {
		case FoodPasty:
			return "Hearty meal: restores full hunger and a bit of HP."
		case FoodSteak:
			return "Savory cooked meat: restores hunger."
		case FoodMeat:
			return "Raw meat: restores hunger (small risk of debuff)."
		default:
			return "Standard dungeon ration: restores hunger."
		}
	case CatMissile:
		if it.Missile == MissileSpiritBow {
			return fmt.Sprintf("Infinite ranged arrows (scales with Hero Level, +%d).", it.Level)
		}
		return "Aim and throw at enemies from range."
	case CatWaterskin:
		return fmt.Sprintf("Holds %d/%d dewdrops. Drink to restore HP.", it.Charges, it.MaxCharges)
	case CatAnkh:
		return "Saves you from death once with restored health."
	case CatKey:
		return "Unlocks a locked door on this floor."
	case CatAmulet:
		return "The legendary Amulet of Yendor!"
	}
	return ""
}

// ---- Item Constructors & Procedural Loot ----

func NewWeapon(k WeaponKind, lvl int, cursed bool) Item {
	it := Item{
		Cat:        CatWeapon,
		Weapon:     k,
		Level:      lvl,
		Qty:        1,
		Cursed:     cursed,
		Identified: lvl == 0 && !cursed,
	}
	if k == WepMagesStaff {
		it.Wand = WandMagicMissile
		it.Charges = 4 + lvl
		it.MaxCharges = 4 + lvl
		it.Identified = true
	}
	return it
}

func NewArmor(k ArmorKind, lvl int, cursed bool) Item {
	return Item{
		Cat:        CatArmor,
		Armor:      k,
		Level:      lvl,
		Qty:        1,
		Cursed:     cursed,
		Identified: lvl == 0 && !cursed,
	}
}

func NewWand(k WandKind, lvl int) Item {
	ch := 3 + lvl
	return Item{
		Cat:        CatWand,
		Wand:       k,
		Level:      lvl,
		Qty:        1,
		Charges:    ch,
		MaxCharges: ch,
		Identified: true,
	}
}

func NewRing(k RingKind, lvl int, cursed bool) Item {
	return Item{
		Cat:        CatRing,
		Ring:       k,
		Level:      lvl,
		Qty:        1,
		Cursed:     cursed,
		Identified: !cursed,
	}
}

func NewCloak() Item {
	return Item{
		Cat:        CatArtifact,
		Qty:        1,
		Charges:    4,
		MaxCharges: 4,
		Identified: true,
	}
}

func NewPotion(k PotionKind) Item {
	return Item{Cat: CatPotion, Potion: k, Qty: 1}
}

func NewScroll(k ScrollKind) Item {
	return Item{Cat: CatScroll, Scroll: k, Qty: 1}
}

func NewFood(k FoodKind) Item {
	return Item{Cat: CatFood, Food: k, Qty: 1}
}

func NewMissile(k MissileKind, qty int) Item {
	return Item{Cat: CatMissile, Missile: k, Qty: qty, Identified: true}
}

func NewGold(qty int) Item {
	return Item{Cat: CatGold, Qty: qty, Identified: true}
}

func NewDewdrop() Item {
	return Item{Cat: CatDew, Qty: 1, Identified: true}
}

func NewKeyItem(golden bool) Item {
	return Item{Cat: CatKey, Qty: 1, GoldenKey: golden, Identified: true}
}

func NewAnkh() Item {
	return Item{Cat: CatAnkh, Qty: 1, Identified: true}
}

func NewWaterskin() Item {
	return Item{Cat: CatWaterskin, Qty: 1, Charges: 0, MaxCharges: 20, Identified: true}
}

func NewAmulet() Item {
	return Item{Cat: CatAmulet, Qty: 1, Identified: true}
}

func GenerateEquipment(depth int, rng *rand.Rand) Item {
	tier := clampInt(1+(depth-1)/5, 1, 5)
	if rng.IntN(4) == 0 && tier < 5 {
		tier++
	}
	lvl := 0
	r := rng.IntN(100)
	if r < 12 {
		lvl = 2
	} else if r < 40 {
		lvl = 1
	}
	cursed := rng.IntN(100) < 18

	roll := rng.IntN(100)
	switch {
	case roll < 42:
		return NewWeapon(pickWeaponForTier(tier, rng), lvl, cursed)
	case roll < 76:
		return NewArmor(ArmorKind(tier-1), lvl, cursed)
	case roll < 89:
		return NewWand(WandKind(rng.IntN(int(WandCount))), lvl)
	default:
		return NewRing(RingKind(rng.IntN(int(RingCount))), lvl, cursed)
	}
}

func pickWeaponForTier(tier int, rng *rand.Rand) WeaponKind {
	var pool []WeaponKind
	switch tier {
	case 1:
		pool = []WeaponKind{WepWornShortsword, WepDagger, WepGloves}
	case 2:
		pool = []WeaponKind{WepShortsword, WepHandAxe, WepSpear, WepQuarterstaff, WepDirk}
	case 3:
		pool = []WeaponKind{WepSword, WepMace, WepScimitar, WepRoundShield}
	case 4:
		pool = []WeaponKind{WepLongsword, WepBattleAxe, WepFlail, WepRunicBlade, WepAssassinsBlade}
	default:
		pool = []WeaponKind{WepGreatsword, WepWarHammer, WepGlaive, WepGreataxe, WepGreatshield}
	}
	return pool[rng.IntN(len(pool))]
}

func GenerateRandomLoot(depth int, rng *rand.Rand) Item {
	r := rng.IntN(100)
	switch {
	case r < 24:
		return NewGold(15 + depth*8 + rng.IntN(20+depth*4))
	case r < 46:
		return randomPotion(rng)
	case r < 66:
		return randomScroll(rng)
	case r < 82:
		return GenerateEquipment(depth, rng)
	case r < 92:
		missiles := []MissileKind{MissileKnife, MissileShuriken, MissileJavelin, MissileTomahawk}
		idx := clampInt((depth-1)/6+rng.IntN(2), 0, len(missiles)-1)
		return NewMissile(missiles[idx], 2+rng.IntN(3))
	default:
		return NewFood(FoodRation)
	}
}

func randomPotion(rng *rand.Rand) Item {
	// Weight healing higher so runs stay fair and tactical.
	if rng.IntN(100) < 32 {
		return NewPotion(PotionHealing)
	}
	pool := []PotionKind{
		PotionLiquidFlame, PotionFrost, PotionToxicGas,
		PotionLevitation, PotionInvisibility, PotionMindVision,
		PotionHaste, PotionPurification,
	}
	return NewPotion(pool[rng.IntN(len(pool))])
}

func randomScroll(rng *rand.Rand) Item {
	pool := []ScrollKind{
		ScrollIdentify, ScrollRemoveCurse, ScrollMagicMapping,
		ScrollTeleport, ScrollLullaby, ScrollRage, ScrollTerror, ScrollRetribution,
	}
	return NewScroll(pool[rng.IntN(len(pool))])
}

func generateShopStock(depth int, rng *rand.Rand) []ShopItem {
	scale := 1 + depth/5
	tier := clampInt(1+depth/5, 2, 5)
	return []ShopItem{
		{Item: NewPotion(PotionHealing), Price: 60 * scale},
		{Item: NewPotion(PotionHealing), Price: 65 * scale},
		{Item: NewFood(FoodPasty), Price: 50 * scale},
		{Item: NewScroll(ScrollIdentify), Price: 45 * scale},
		{Item: NewScroll(ScrollRemoveCurse), Price: 55 * scale},
		{Item: NewScroll(ScrollMagicMapping), Price: 60 * scale},
		{Item: NewAnkh(), Price: 160 * scale},
		{Item: NewWeapon(pickWeaponForTier(tier, rng), 1, false), Price: 140 * scale},
		{Item: NewArmor(ArmorKind(tier-1), 1, false), Price: 130 * scale},
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
