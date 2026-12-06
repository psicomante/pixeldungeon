# Shattered Pixel Dungeon (Miyoo Mini Port)

A native pure-Go port of [**Shattered Pixel Dungeon**](https://github.com/00-Evan/shattered-pixel-dungeon) (based on the original [**Pixel Dungeon**](https://github.com/watabou/pixel-dungeon) by [Watabou](https://watabou.itch.io/)) for the Miyoo Mini and Miyoo Mini Plus, built with [`go-miyoolib`](https://github.com/psicomante/go-miyoolib) and reusing the official pixel-art tile and sprite sheets (GPLv3).

## Features

- **Full 26-Floor Campaign**: All 5 regions — **Sewers** (1–5), **Prison** (6–10), **Caves** (11–15), **Dwarven City** (16–20), **Demon Halls** (21–25), and the **Amulet of Yendor** pedestal on Depth 26.
- **5 Boss Battles**: Goo (water healing & pumped-up blast), Tengu (teleporting shuriken arena), DM-300 (supercharge shield & Power Pylons), Dwarf King (multi-phase undead summoning), and Yog-Dzewa (Burning/Rotting Fists & Larvae).
- **4 Classic Hero Classes**: Warrior (Broken Seal shield), Mage (rechargeable Mage's Staff), Rogue (Cloak of Shadows stealth + surprise attacks), and Huntress (infinite Spirit Bow).
- **Core Roguelike Systems**: Line-of-sight FOV, surprise attacks, randomized unidentified potions & scrolls per run, Scrolls of Upgrade & Identify, wands, rings, thrown weapons, Dew Waterskin, dungeon shops (Depths 6/11/16/21), locked treasure rooms & keys, hidden traps, Alchemy Pots, Health Wells, auto-save/resume, and Hall of Fame rankings.
- **Zero External Dependencies**: Pure Go (`CGO_ENABLED=0`), embedded pixel-art assets, runs directly on `/dev/fb0` at 640×480.

## Controls (Miyoo Mini / Mini Plus)

| Button | Action |
|---|---|
| **D-Pad** | Move, bump-to-attack, open doors, navigate menus |
| **A** | Context interact (pick up, descend/ascend stairs, open chest, drink well, brew, shop, or wait 1 turn) |
| **B** | Open Backpack & Equipment (or cancel / go back) |
| **X** | Quick Action (Mage's Staff, Cloak of Shadows, Spirit Bow, Dew Waterskin, or custom Quickslot item) |
| **Y** | Search surroundings for hidden traps and secret doors (or drop item in Bag) |
| **L1 / L2** | Drink from Dew Waterskin (quick heal) |
| **R1 / R2** | Aim / Inspect mode (D-Pad aims, L1/R1 cycles visible enemies, A/X fires) |
| **SELECT** | Toggle full-floor Minimap overlay |
| **START** | Pause menu, character sheet, Controls Guide & Save |
| **MENU** | Auto-save and return to Title Screen |

## Development

Requires Go 1.27+ (or Docker with `just go=docker ...`) and [just](https://github.com/casey/just).

```sh
just test          # run unit tests
just check         # fmt check, vet (host + ARMv7), and test
just icon          # regenerate app/icon.png
just build 1.0.0   # cross-compile ARMv7 binary and pack dist/pixeldungeon-1.0.0.zip
```

## Install on Miyoo

Unzip `dist/pixeldungeon-<version>.zip` onto the root of your Miyoo SD card (`App/PixelDungeon/`).

## Original Games & Attribution

This Miyoo Mini port is a derivative work inspired by and reusing the pixel-art assets of:

- **Shattered Pixel Dungeon** by Evan Debenham — [shatteredpixel.com](https://shatteredpixel.com/shatteredpd/) · [GitHub (`00-Evan/shattered-pixel-dungeon`)](https://github.com/00-Evan/shattered-pixel-dungeon) (Copyright © 2014–2026 Evan Debenham, GNU GPLv3)
- **Pixel Dungeon** (the original roguelike) by Oleg Dolya ([Watabou](https://watabou.itch.io/)) — [GitHub (`watabou/pixel-dungeon`)](https://github.com/watabou/pixel-dungeon) (Copyright © 2012–2015 Oleg Dolya, GNU GPLv3)

## License

- Game code & Miyoo port licensed under **GNU GPLv3** (see [`licenses/shattered-pixel-dungeon-GPLv3.txt`](licenses/shattered-pixel-dungeon-GPLv3.txt)).
- Built on [`go-miyoolib`](https://github.com/psicomante/go-miyoolib) (MIT; third-party licenses in `licenses/`).
