// Package gear knows Minecraft armor sets and the best non-conflicting
// ("max") enchantments for gear, and builds Java /give commands for them.
package gear

import (
	"fmt"
	"strings"
)

// Ench is one enchantment id (Java/Bedrock share these ids) and level.
type Ench struct {
	ID    string
	Level int
}

// ArmorMaterials in UI order.
var ArmorMaterials = []string{"Netherite", "Diamond", "Iron", "Copper", "Golden", "Chainmail", "Leather"}

// ArmorPieces in head-to-feet order.
var ArmorPieces = []string{"helmet", "chestplate", "leggings", "boots"}

// ArmorSet returns the item ids of a full set for a material ("Diamond" → diamond_helmet …).
func ArmorSet(material string) []string {
	m := strings.ToLower(strings.TrimSpace(material))
	out := make([]string, len(ArmorPieces))
	for i, p := range ArmorPieces {
		out[i] = m + "_" + p
	}
	return out
}

var (
	base   = []Ench{{"unbreaking", 3}, {"mending", 1}}
	armor  = append([]Ench{{"protection", 4}, {"thorns", 3}}, base...)
	weapon = []Ench{{"sharpness", 5}, {"looting", 3}, {"fire_aspect", 2}}
	tool   = []Ench{{"efficiency", 5}, {"fortune", 3}}

	// everything each kind of gear can take (max levels), for the Enchants dialog
	durab     = []Ench{{"unbreaking", 3}, {"mending", 1}, {"vanishing_curse", 1}}
	protects  = []Ench{{"protection", 4}, {"fire_protection", 4}, {"blast_protection", 4}, {"projectile_protection", 4}, {"thorns", 3}}
	armorTail = append(append([]Ench{}, durab...), Ench{"binding_curse", 1})
	damage    = []Ench{{"sharpness", 5}, {"smite", 5}, {"bane_of_arthropods", 5}}
	melee     = append(append([]Ench{}, damage...), Ench{"knockback", 2}, Ench{"fire_aspect", 2}, Ench{"looting", 3})
	mining    = []Ench{{"efficiency", 5}, {"fortune", 3}, {"silk_touch", 1}}
)

func join(parts ...[]Ench) []Ench {
	var out []Ench
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Category is a kind of gear with its default ("max") set and everything it can take.
type Category struct {
	Key, Label string
	Default    []Ench
	Avail      []Ench
}

// Categories in dialog order. Defaults resolve conflicts toward the usual picks:
// Protection, Depth Strider, Sharpness, Fortune, Infinity (bow), Loyalty.
var Categories = []Category{
	{"helmet", "Helmet", join([]Ench{{"respiration", 3}, {"aqua_affinity", 1}}, armor),
		join(protects, []Ench{{"respiration", 3}, {"aqua_affinity", 1}}, armorTail)},
	{"chestplate", "Chestplate", armor, join(protects, armorTail)},
	{"leggings", "Leggings", join([]Ench{{"swift_sneak", 3}}, armor), join(protects, []Ench{{"swift_sneak", 3}}, armorTail)},
	{"boots", "Boots", join([]Ench{{"feather_falling", 4}, {"depth_strider", 3}, {"soul_speed", 3}}, armor),
		join(protects, []Ench{{"feather_falling", 4}, {"depth_strider", 3}, {"frost_walker", 2}, {"soul_speed", 3}}, armorTail)},
	{"sword", "Sword", join(weapon, []Ench{{"sweeping_edge", 3}}, base), join(melee, []Ench{{"sweeping_edge", 3}}, durab)},
	{"spear", "Spear", join(weapon, []Ench{{"knockback", 2}, {"lunge", 3}}, base), join(melee, []Ench{{"lunge", 3}}, durab)},
	{"axe", "Axe", join([]Ench{{"sharpness", 5}}, tool, base), join(damage, mining, durab)},
	{"tool", "Pickaxe / Shovel / Hoe", join(tool, base), join(mining, durab)},
	{"bow", "Bow", []Ench{{"power", 5}, {"punch", 2}, {"flame", 1}, {"infinity", 1}, {"unbreaking", 3}},
		join([]Ench{{"power", 5}, {"punch", 2}, {"flame", 1}, {"infinity", 1}}, durab)},
	{"crossbow", "Crossbow", join([]Ench{{"quick_charge", 3}, {"multishot", 1}}, base),
		join([]Ench{{"quick_charge", 3}, {"multishot", 1}, {"piercing", 4}}, durab)},
	{"trident", "Trident", join([]Ench{{"loyalty", 3}, {"impaling", 5}, {"channeling", 1}}, base),
		join([]Ench{{"loyalty", 3}, {"riptide", 3}, {"channeling", 1}, {"impaling", 5}}, durab)},
	{"mace", "Mace", join([]Ench{{"density", 5}, {"wind_burst", 3}, {"fire_aspect", 2}}, base),
		join([]Ench{{"density", 5}, {"breach", 4}, {"smite", 5}, {"bane_of_arthropods", 5}, {"wind_burst", 3}, {"fire_aspect", 2}}, durab)},
	{"fishing_rod", "Fishing rod", join([]Ench{{"luck_of_the_sea", 3}, {"lure", 3}}, base),
		join([]Ench{{"luck_of_the_sea", 3}, {"lure", 3}}, durab)},
	{"shears", "Shears", join([]Ench{{"efficiency", 5}}, base), join([]Ench{{"efficiency", 5}}, durab)},
	{"other", "Elytra / Shield / other", base, durab},
}

// CategoryOf returns the gear category of an item id, or nil.
func CategoryOf(id string) *Category {
	id = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(id), "minecraft:"))
	key := ""
	for _, suf := range []string{"helmet", "chestplate", "leggings", "boots", "sword", "spear", "pickaxe", "shovel", "hoe", "axe"} {
		if strings.HasSuffix(id, "_"+suf) {
			key = suf
			break
		}
	}
	switch key {
	case "pickaxe", "shovel", "hoe":
		key = "tool"
	case "":
		switch id {
		case "bow", "crossbow", "trident", "mace", "fishing_rod", "shears":
			key = id
		case "elytra", "shield", "flint_and_steel", "carrot_on_a_stick", "warped_fungus_on_a_stick", "brush":
			key = "other"
		}
	}
	for i := range Categories {
		if Categories[i].Key == key {
			return &Categories[i]
		}
	}
	return nil
}

// MaxEnchants returns the default enchantment set for an item id
// (with or without "minecraft:"), or nil if it's not gear we know.
func MaxEnchants(id string) []Ench {
	if c := CategoryOf(id); c != nil {
		return c.Default
	}
	return nil
}

// Opts tweaks the max set.
type Opts struct {
	NoThorns  bool              // drop Thorns from armor
	SilkTouch bool              // Silk Touch instead of Fortune on tools
	Custom    map[string][]Ench // category key → user's set (replaces the default)
}

// Pick returns the set to apply: the user's custom set for the category if any,
// else the default; then the options, and Bedrock filtering (no Sweeping Edge).
func Pick(id string, bedrock bool, o Opts) []Ench {
	c := CategoryOf(id)
	if c == nil {
		return nil
	}
	set := c.Default
	if cu, ok := o.Custom[c.Key]; ok {
		set = cu
	}
	silk := false
	for _, e := range set {
		silk = silk || e.ID == "silk_touch"
	}
	var out []Ench
	for _, e := range set {
		switch {
		case e.ID == "sweeping_edge" && bedrock:
			continue
		case e.ID == "thorns" && o.NoThorns:
			continue
		case e.ID == "fortune" && o.SilkTouch:
			if silk {
				continue
			}
			e = Ench{"silk_touch", 1}
		}
		out = append(out, e)
	}
	return out
}

// Pretty turns "bane_of_arthropods" into "Bane Of Arthropods" and adds a roman level.
func Pretty(e Ench) string {
	w := strings.Split(e.ID, "_")
	for i, x := range w {
		if x != "" {
			w[i] = strings.ToUpper(x[:1]) + x[1:]
		}
	}
	return strings.Join(w, " ") + " " + Roman(e.Level)
}

// Roman returns I..X for 1..10, else the number.
func Roman(n int) string {
	r := []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"}
	if n >= 1 && n <= len(r) {
		return r[n-1]
	}
	return fmt.Sprint(n)
}

// BedrockToHand puts an item into the target's main hand only if it is empty
// ("keep"), so the following /enchant commands can't hit another item.
func BedrockToHand(target, id string, qty int) string {
	id = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(id)), "minecraft:")
	return fmt.Sprintf("replaceitem entity %s slot.weapon.mainhand 0 keep %s %d", target, id, qty)
}

// EnchantCmds returns one /enchant command per enchantment (works on the held item).
func EnchantCmds(target string, ench []Ench) []string {
	out := make([]string, len(ench))
	for i, e := range ench {
		out[i] = fmt.Sprintf("enchant %s %s %d", target, e.ID, e.Level)
	}
	return out
}

// JavaGive builds a Java 1.21.5+ give command (item components syntax).
// target is inserted as-is (already quoted if needed).
func JavaGive(target, id string, qty int, ench []Ench) string {
	id = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(id)), "minecraft:")
	item := "minecraft:" + id
	if len(ench) > 0 {
		parts := make([]string, len(ench))
		for i, e := range ench {
			parts[i] = fmt.Sprintf("%s:%d", e.ID, e.Level)
		}
		item += "[minecraft:enchantments={" + strings.Join(parts, ",") + "}]"
	}
	return fmt.Sprintf("give %s %s %d", target, item, qty)
}

// BedrockGive builds a Bedrock give command (vanilla Bedrock cannot enchant via /give).
func BedrockGive(target, id string, qty int) string {
	id = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(id)), "minecraft:")
	return fmt.Sprintf("give %s %s %d", target, id, qty)
}
