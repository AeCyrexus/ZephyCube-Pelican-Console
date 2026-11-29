//go:build windows

package main

import (
	"fmt"

	"zephycube/pelicanconsole/gear"
)

const (
	lbsMultipleSel = 0x0008
	lbSetSel       = 0x0185
	lbGetSel       = 0x0187
	lbGetCaret     = 0x019F
)

// manageEnchants lets the user pick the max-enchant set (and levels) per gear type.
func (a *App) manageEnchants() {
	cw, ch := S(640), S(430)
	d := newDialog(a.w.Hwnd, "Max enchant sets", cw, ch)
	m := S(14)

	// working copy: category → enchant id → level (0 = off)
	on := map[string]map[string]int{}
	for _, c := range gear.Categories {
		set := c.Default
		if cu, ok := a.cfg.EnchantSets[c.Key]; ok {
			set = cu
		}
		mm := map[string]int{}
		for _, e := range set {
			mm[e.ID] = e.Level
		}
		on[c.Key] = mm
	}
	lvl := map[string]map[string]int{} // remembered level even while off
	for _, c := range gear.Categories {
		mm := map[string]int{}
		for _, e := range c.Avail {
			mm[e.ID] = e.Level
			if l := on[c.Key][e.ID]; l > 0 {
				mm[e.ID] = l
			}
		}
		lvl[c.Key] = mm
	}

	lCats := d.Label("Gear", 0)
	Muted(lCats)
	lbCats := d.Ctl("LISTBOX", "", WS_TABSTOP|WS_VSCROLL|LBS_NOTIFY|LBS_NOINTEGRALHEIGHT, WS_EX_CLIENTEDGE, 300, roleListBox)
	lEnch := d.Label("Enchants — click to turn on/off (highlighted = on)", 0)
	Muted(lEnch)
	lbEnch := d.Ctl("LISTBOX", "", WS_TABSTOP|WS_VSCROLL|LBS_NOTIFY|LBS_NOINTEGRALHEIGHT|lbsMultipleSel, WS_EX_CLIENTEDGE, 301, roleListBox)
	lLevel := d.Label("", 0)
	Muted(lLevel)
	cbLevel := d.Ctl("COMBOBOX", "", WS_TABSTOP|WS_VSCROLL|CBS_DROPDOWNLIST, 0, 302, roleCombo)
	bDefault := d.Btn("Default for this gear", 303, kNormal)
	bAll := d.Btn("Reset all", 304, kNormal)
	note := d.Ctl("STATIC", "Thorns / Silk touch toggles still apply on top. Conflicting enchants (e.g. Sharpness + Smite) work in Java /give; Bedrock /enchant refuses them.", SS_NOPREFIX, 0, 0, roleStatic)
	Muted(note)
	bOK := d.Btn("Save", IDOK, kPrimary)
	bCancel := d.Btn("Cancel", IDCANCEL, kNormal)

	lw := S(190)
	rx := m + lw + S(14)
	rw := cw - rx - m
	Move(lCats, m, m, lw, S(20))
	Move(lbCats, m, m+S(22), lw, ch-2*m-S(22)-S(44))
	Move(lEnch, rx, m, rw, S(20))
	Move(lbEnch, rx, m+S(22), rw, S(230))
	ly := m + S(22) + S(230) + S(8)
	Move(lLevel, rx, ly, S(200), S(26))
	Move(cbLevel, rx+S(204), ly+S(1), S(70), S(240))
	Move(bDefault, rx, ly+S(34), S(170), S(28))
	Move(bAll, rx+S(178), ly+S(34), S(100), S(28))
	Move(note, rx, ly+S(70), rw, S(40))
	Move(bCancel, cw-m-S(100), ch-m-S(32), S(100), S(32))
	Move(bOK, cw-m-S(208), ch-m-S(32), S(100), S(32))

	names := make([]string, len(gear.Categories))
	for i, c := range gear.Categories {
		names[i] = c.Label
	}
	lbSet(lbCats, names)
	cat := 0
	caret := -1

	showLevel := func() {
		c := gear.Categories[cat]
		caret = int(int32(SendMessage(lbEnch, lbGetCaret, 0, 0)))
		if caret < 0 || caret >= len(c.Avail) {
			SetText(lLevel, "")
			Show(cbLevel, 0)
			return
		}
		e := c.Avail[caret]
		name := gear.Pretty(gear.Ench{ID: e.ID, Level: 1})
		SetText(lLevel, "Level of "+name[:len(name)-2]+":")
		opts := make([]string, e.Level)
		for i := range opts {
			opts[i] = gear.Roman(i + 1)
		}
		comboSet(cbLevel, opts)
		SendMessage(cbLevel, CB_SETCURSEL, uintptr(max(0, lvl[c.Key][e.ID]-1)), 0)
		Show(cbLevel, SW_SHOW)
		Enable(cbLevel, e.Level > 1)
	}
	fillEnch := func() {
		c := gear.Categories[cat]
		items := make([]string, len(c.Avail))
		for i, e := range c.Avail {
			items[i] = gear.Pretty(gear.Ench{ID: e.ID, Level: lvl[c.Key][e.ID]})
		}
		top := SendMessage(lbEnch, 0x018E /*LB_GETTOPINDEX*/, 0, 0)
		lbSet(lbEnch, items)
		for i, e := range c.Avail {
			if on[c.Key][e.ID] > 0 {
				SendMessage(lbEnch, lbSetSel, 1, uintptr(i))
			}
		}
		SendMessage(lbEnch, 0x0197 /*LB_SETTOPINDEX*/, top, 0)
		if caret >= 0 && caret < len(c.Avail) {
			SendMessage(lbEnch, 0x019E /*LB_SETCARETINDEX*/, uintptr(caret), 0)
		}
		showLevel()
	}
	selectCat := func(i int) {
		cat = i
		caret = -1
		SendMessage(lbCats, LB_SETCURSEL, uintptr(i), 0)
		SendMessage(lbEnch, 0x019E, 0, 0)
		fillEnch()
	}
	readSel := func() {
		c := gear.Categories[cat]
		for i, e := range c.Avail {
			if SendMessage(lbEnch, lbGetSel, uintptr(i), 0) > 0 {
				on[c.Key][e.ID] = lvl[c.Key][e.ID]
			} else {
				delete(on[c.Key], e.ID)
			}
		}
	}
	resetCat := func(c gear.Category) {
		mm := map[string]int{}
		for _, e := range c.Default {
			mm[e.ID] = e.Level
		}
		on[c.Key] = mm
		for _, e := range c.Avail {
			lvl[c.Key][e.ID] = e.Level
			if l := mm[e.ID]; l > 0 {
				lvl[c.Key][e.ID] = l
			}
		}
	}

	d.OnCommand = func(id, code int, ctl uintptr) {
		switch id {
		case 300:
			if code == LBN_SELCHANGE {
				if i := lbSel(lbCats); i >= 0 {
					selectCat(i)
				}
			}
			return
		case 301:
			if code == LBN_SELCHANGE {
				readSel()
				showLevel()
			}
			return
		case 302:
			if code == CBN_SELCHANGE && caret >= 0 {
				c := gear.Categories[cat]
				e := c.Avail[caret]
				l := comboSel(cbLevel) + 1
				lvl[c.Key][e.ID] = l
				if on[c.Key][e.ID] > 0 {
					on[c.Key][e.ID] = l
				}
				fillEnch()
			}
			return
		}
		if code != 0 {
			return
		}
		switch id {
		case 303:
			resetCat(gear.Categories[cat])
			fillEnch()
		case 304:
			for _, c := range gear.Categories {
				resetCat(c)
			}
			fillEnch()
		case IDOK:
			out := map[string][]gear.Ench{}
			for _, c := range gear.Categories {
				var set []gear.Ench
				for _, e := range c.Avail { // keep a stable order
					if l := on[c.Key][e.ID]; l > 0 {
						set = append(set, gear.Ench{ID: e.ID, Level: l})
					}
				}
				if !sameSet(set, c.Default) {
					if set == nil {
						set = []gear.Ench{}
					}
					out[c.Key] = set
				}
			}
			a.cfg.EnchantSets = out
			_ = a.cfg.Save()
			n := len(out)
			if n == 0 {
				a.feedback("✔ Max enchant sets: defaults", fbInfo)
			} else {
				a.feedback(fmt.Sprintf("✔ Max enchant sets saved (%d customized)", n), fbOK)
			}
			d.EndModal()
		case IDCANCEL:
			d.EndModal()
		}
	}
	selectCat(0)
	runModalFocus(d, a.w.Hwnd, lbCats)
}

func sameSet(a, b []gear.Ench) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, e := range b {
		m[e.ID] = e.Level
	}
	for _, e := range a {
		if m[e.ID] != e.Level {
			return false
		}
	}
	return true
}
