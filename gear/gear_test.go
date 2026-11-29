package gear

import "testing"

func TestArmorSet(t *testing.T) {
	s := ArmorSet("Netherite")
	if len(s) != 4 || s[0] != "netherite_helmet" || s[3] != "netherite_boots" {
		t.Fatal(s)
	}
}

func TestMaxEnchants(t *testing.T) {
	has := func(id, e string, lvl int) bool {
		for _, x := range MaxEnchants(id) {
			if x.ID == e {
				return x.Level == lvl
			}
		}
		return false
	}
	cases := []struct {
		id, ench string
		lvl      int
	}{
		{"minecraft:diamond_helmet", "aqua_affinity", 1},
		{"netherite_chestplate", "protection", 4},
		{"iron_leggings", "swift_sneak", 3},
		{"golden_boots", "depth_strider", 3},
		{"netherite_sword", "sweeping_edge", 3},
		{"diamond_pickaxe", "fortune", 3},
		{"bow", "infinity", 1},
		{"mace", "density", 5},
		{"elytra", "mending", 1},
	}
	for _, c := range cases {
		if !has(c.id, c.ench, c.lvl) {
			t.Errorf("%s: missing %s %d in %v", c.id, c.ench, c.lvl, MaxEnchants(c.id))
		}
	}
	if has("golden_boots", "frost_walker", 2) || has("bow", "mending", 1) || has("diamond_pickaxe", "silk_touch", 1) {
		t.Error("conflicting enchant included")
	}
	if MaxEnchants("diamond") != nil || MaxEnchants("stone") != nil {
		t.Error("non-gear got enchants")
	}
	for _, id := range []string{"turtle_helmet", "leather_boots", "trident", "crossbow", "fishing_rod", "shears", "wooden_hoe", "iron_spear"} {
		if len(MaxEnchants(id)) == 0 {
			t.Errorf("%s: no enchants", id)
		}
	}
}

func TestPick(t *testing.T) {
	has := func(l []Ench, id string) bool {
		for _, e := range l {
			if e.ID == id {
				return true
			}
		}
		return false
	}
	if !has(Pick("netherite_spear", false, Opts{}), "lunge") {
		t.Error("spear lunge")
	}
	if has(Pick("diamond_boots", false, Opts{NoThorns: true}), "thorns") || !has(Pick("diamond_boots", false, Opts{}), "thorns") {
		t.Error("thorns opt")
	}
	p := Pick("netherite_pickaxe", false, Opts{SilkTouch: true})
	if has(p, "fortune") || !has(p, "silk_touch") || has(Pick("netherite_pickaxe", false, Opts{}), "silk_touch") {
		t.Error("silk touch opt")
	}
	if has(Pick("netherite_sword", false, Opts{SilkTouch: true}), "silk_touch") {
		t.Error("silk touch on sword")
	}
}

func TestGive(t *testing.T) {
	got := JavaGive(`"Ae Cyrexus"`, "minecraft:Diamond_Boots", 1, []Ench{{"protection", 4}, {"mending", 1}})
	want := `give "Ae Cyrexus" minecraft:diamond_boots[minecraft:enchantments={protection:4,mending:1}] 1`
	if got != want {
		t.Fatalf("\n got %s\nwant %s", got, want)
	}
	if JavaGive("Steve", "stone", 64, nil) != "give Steve minecraft:stone 64" {
		t.Fatal("plain")
	}
	if BedrockGive("Steve", "minecraft:iron_helmet", 1) != "give Steve iron_helmet 1" {
		t.Fatal("bedrock")
	}
}

func TestBedrockHand(t *testing.T) {
	if BedrockToHand("Steve", "minecraft:diamond_helmet", 1) != "replaceitem entity Steve slot.weapon.mainhand 0 keep diamond_helmet 1" {
		t.Fatal("hand")
	}
	for _, e := range Pick("diamond_sword", true, Opts{}) {
		if e.ID == "sweeping_edge" {
			t.Fatal("sweeping_edge on bedrock")
		}
	}
	c := EnchantCmds("Steve", []Ench{{"protection", 4}, {"mending", 1}})
	if len(c) != 2 || c[0] != "enchant Steve protection 4" || c[1] != "enchant Steve mending 1" {
		t.Fatal(c)
	}
}

func TestCustom(t *testing.T) {
	for _, e := range MaxEnchants("diamond_sword") {
		if e.ID == "knockback" {
			t.Fatal("sword default has knockback")
		}
	}
	o := Opts{Custom: map[string][]Ench{"sword": {{"smite", 5}, {"knockback", 1}}, "boots": {}}}
	p := Pick("netherite_sword", false, o)
	if len(p) != 2 || p[0] != (Ench{"smite", 5}) || p[1] != (Ench{"knockback", 1}) {
		t.Fatal(p)
	}
	if len(Pick("iron_boots", false, o)) != 0 {
		t.Fatal("empty custom set should give no enchants")
	}
	if len(Pick("iron_helmet", false, o)) == 0 {
		t.Fatal("uncustomized category lost defaults")
	}
	// silk opt with both fortune and silk in a custom set keeps one silk touch
	o2 := Opts{SilkTouch: true, Custom: map[string][]Ench{"tool": {{"fortune", 3}, {"silk_touch", 1}}}}
	if p := Pick("stone_pickaxe", false, o2); len(p) != 1 || p[0].ID != "silk_touch" {
		t.Fatal(p)
	}
	for _, c := range Categories {
		av := map[string]bool{}
		for _, e := range c.Avail {
			av[e.ID] = true
		}
		for _, e := range c.Default {
			if !av[e.ID] {
				t.Errorf("%s default %s not in Avail", c.Key, e.ID)
			}
		}
	}
	if CategoryOf("turtle_helmet").Key != "helmet" || CategoryOf("wooden_hoe").Key != "tool" || CategoryOf("golden_axe").Key != "axe" || CategoryOf("stone") != nil {
		t.Fatal("category")
	}
	if Pretty(Ench{"bane_of_arthropods", 5}) != "Bane Of Arthropods V" {
		t.Fatal(Pretty(Ench{"bane_of_arthropods", 5}))
	}
}
