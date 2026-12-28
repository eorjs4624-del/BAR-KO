// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"encoding/binary"
	"strings"
)

const namedDir = "sounds/voice/ko/barko/Named/"

func init() {
	for id, digest := range originalRadio {
		prior[namedDir+id+".wav"] = []string{digest}
	}
	for id, digest := range radio122 {
		p := namedDir + id + ".wav"
		prior[p] = append(prior[p], digest)
	}
	for id, digest := range retired {
		p := namedDir + id + ".wav"
		prior[p] = []string{digest}
		assets = append(assets, asset{"", p})
	}
	for _, id := range radioIDs {
		assets = append(assets, asset{"radio/" + id, namedDir + id + ".wav"})
	}
}

// Only trusted embedded PCM is concatenated. The combined clip is an ordinary
// installer asset with the same conflict checks, rollback and removal behavior.
func pairedAudio(id string) []byte {
	if len(id) != 8 {
		panic("bad voice id")
	}
	read := func(k string) []byte {
		b, err := content.ReadFile("payload/radio/" + k + ".wav")
		if err != nil {
			panic(err)
		}
		if len(b) < 44 || string(b[:4]) != "RIFF" || string(b[36:40]) != "data" || binary.LittleEndian.Uint32(b[24:28]) != 24000 ||
			binary.LittleEndian.Uint16(b[20:22]) != 1 || binary.LittleEndian.Uint16(b[22:24]) != 1 || binary.LittleEndian.Uint16(b[34:36]) != 16 ||
			int(binary.LittleEndian.Uint32(b[40:44])) != len(b)-44 {
			panic("invalid speech fragment: " + k)
		}
		return b
	}
	tail := id[4:]
	if stationHeads[id[:4]] && stationTails[tail] {
		tail = "station/" + tail
	}
	if fx := fxTail[id]; fx != "" {
		tail = fx
	}
	head, reply := read(id[:4]), read(tail)
	const gap = 960 // 20 ms mono, 24 kHz, 16-bit PCM
	out := make([]byte, len(head)+gap+len(reply)-44)
	copy(out, head)
	copy(out[len(head)+gap:], reply[44:])
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	binary.LittleEndian.PutUint32(out[40:44], uint32(len(out)-44))
	return out
}

func isRadio(a asset) bool { return strings.HasPrefix(a.source, "radio/") }
