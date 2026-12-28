// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

var cfgAsset = asset{path: "springsettings.cfg"}
var particleLine = regexp.MustCompile(`(?m)^[ \t]*MaxParticles[ \t]*=[ \t]*([+-]?[0-9]+)[ \t]*(?:[#;][^\r\n]*)?\r?$`)

// Only intervene when FireSmokeGL4 would call Define with a nonpositive size.
// BAR 452d1d6, gfx_fire_smoke_gl4.lua lines 97 and 920, settings gfx.lua line 1216.
func checkParticles(root string) (*step, string, error) {
	old, err := readExisting(root, cfgAsset)
	if err != nil || old == nil {
		return nil, "", err
	}
	data := bytes.TrimPrefix(old, []byte{0xef, 0xbb, 0xbf})
	indices := particleLine.FindAllSubmatchIndex(data, -1)
	if len(indices) == 0 {
		return nil, "", nil
	}
	if len(indices) > 1 {
		return nil, "", errors.New("springsettings.cfg에 MaxParticles 항목이 여러 개 있어 값을 자동으로 복구할 수 없습니다. 항목을 한 줄만 남기고 15000으로 설정해 주세요.")
	}
	start, end := indices[0][2]+len(old)-len(data), indices[0][3]+len(old)-len(data)
	n, err := strconv.ParseInt(string(old[start:end]), 10, 32)
	if err != nil {
		return nil, "", err
	}
	if n > 3001 {
		return nil, "", nil
	}
	fixed := append(append(bytes.Clone(old[:start]), "15000"...), old[end:]...)
	return &step{cfgAsset, old, fixed}, strconv.FormatInt(n, 10), nil
}

func backupSettings(root string, x step) (err error) {
	orig, e := readExisting(root, cfgAsset)
	if e != nil {
		return e
	}
	if !same(orig, x.before) {
		return errors.New("설정이 바뀌었습니다. 게임과 런처를 닫은 뒤 다시 실행하세요.")
	}
	f, e := os.CreateTemp(root, "springsettings.cfg.bar-ko-*.bak")
	if e != nil {
		return e
	}
	defer func() {
		if err != nil {
			os.Remove(f.Name())
		}
	}()
	_, err = f.Write(orig)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	saved, e := os.ReadFile(f.Name())
	if e != nil {
		return e
	}
	if !same(saved, orig) {
		return fmt.Errorf("설정 백업을 확인할 수 없습니다. %s", filepath.Base(f.Name()))
	}
	return nil
}
