// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestNamedRadio(t *testing.T) {
	root := os.Getenv("BAR_KO_EXPORT_NAMED")
	count := 0
	widget := bytesOf(asset{source: "voice/LuaUI/Widgets/snd_bar_ko_replies.lua"})
	for _, a := range assets {
		if !isRadio(a) {
			continue
		}
		id := a.source[6:]
		x := bytesOf(a)
		if a.path != namedDir+id+".wav" || !bytes.Contains(widget, []byte(id)) || int(binary.LittleEndian.Uint32(x[4:])) != len(x)-8 || int(binary.LittleEndian.Uint32(x[40:])) != len(x)-44 || len(x) < 20000 || len(x) > 48000*6 {
			t.Fatal(a.path)
		}
		if root != "" {
			q := filepath.Join(root, a.path)
			check(t, os.MkdirAll(filepath.Dir(q), 0755))
			check(t, os.WriteFile(q, x, 0644))
		}
		count++
	}
	if count != len(radioIDs) || count < 2500 {
		t.Fatal(count)
	}
	t.Logf("%d named clips", count)
}
