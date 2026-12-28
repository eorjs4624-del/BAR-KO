// SPDX-License-Identifier: GPL-2.0-or-later
package main

import "strings"

const (
	product     = "BAR-KO"
	profilePath = "LuaMenu/Config/BAR-KO/installed.txt"
	pickOne     = "설치할 기능을 하나 이상 선택하세요."
	korean      = true
)

var features = []feature{
	{"interfaceText", "전투 화면 · 명령", true, nil}, {"units", "유닛 · 건물 · 무기", true, nil},
	{"lobby", "로비 · 스커미시", true, nil}, {"news", "홈 공지", true, []string{"lobby"}},
	{"widgets", "F11 위젯 번역", true, nil}, {"scav", "스캐빈저 설명", true, nil},
	{"cursor", "Alt+Tab 커서 복원", true, nil}, {"fps", "로비 화면 갱신", true, nil},
	{"voice", "전술 알림 음성", true, nil}, {"events", "추가 감지 알림", true, []string{"voice"}},
	{"replies", "유닛 · 건물 응답", true, []string{"voice"}},
	{"named", "개별 이름 · 개성 대사", true, []string{"replies"}},
	{"advisor", "자원 · 전술 조언", true, []string{"voice"}},
	{"missions", "시나리오 음성", true, []string{"voice"}},
	{"captions", "전술 자막", true, nil}, {"options", "음성 설정 패널", true, nil},
}

func validSelection(m choices) bool { return m.list() != "" }
func include(a asset, m choices) bool {
	s := a.source
	switch s {
	case "":
		return false
	case "stringUtilities.lua":
		return m.any("interfaceText", "units", "lobby", "widgets", "scav", "cursor", "fps", "voice", "captions", "options")
	case "lobby.json", "display.json":
		return m["lobby"]
	case "interface.json", "korean.json":
		return m["interfaceText"]
	case "units.json":
		return m["units"]
	case "scavengers.txt":
		return m["scav"]
	case "gui_bar_ko_widgets.lua":
		return m["widgets"]
	case "voice/LuaUI/Widgets/gui_bar_ko_options.lua":
		return m["options"]
	case "voice/LuaUI/Widgets/gui_bar_ko_captions.lua":
		return m["captions"]
	case "voice/LuaUI/Widgets/gui_bar_ko_advisor.lua":
		return m["advisor"]
	case "voice/LuaUI/Widgets/snd_bar_ko_events.lua":
		return m["events"]
	case "voice/LuaUI/Widgets/snd_bar_ko_missions.lua":
		return m["missions"]
	case "voice/LuaUI/Widgets/snd_bar_ko_replies.lua":
		return m.any("replies", "advisor")
	case "Pretendard-SemiBold.ttf", "HangulTactics-Medium.ttf", "Pretendard-OFL.txt":
		return m.any("interfaceText", "units", "lobby", "widgets", "scav", "options", "captions", "missions", "advisor", "replies")
	case "GPL-2.0-or-later.txt":
		return true
	}
	if isRadio(a) {
		return m["named"]
	}
	if strings.Contains(s, "/Advisor/") {
		return m["advisor"]
	}
	if strings.Contains(s, "/Missions/") {
		return m["missions"]
	}
	if strings.Contains(s, "/Replies/") {
		return m["replies"]
	}
	return m["voice"] && strings.HasPrefix(s, "voice/sounds/")
}
func materialize(a asset, b []byte, m choices) []byte {
	if strings.HasSuffix(a.source, ".lua") {
		return render(b, m)
	}
	return b
}
