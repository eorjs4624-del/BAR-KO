# BAR-KO · 1.24 베타 1

[비공식 한국어 패치 다운로드](https://github.com/eorjs4624-del/BAR-KO/releases/tag/v1.24.0-beta.1) · [번역 및 오류 제보](https://github.com/eorjs4624-del/BAR-KO/issues)

Korean menus, unit descriptions, F11 widget labels and optional synthesized radio for Beyond All Reason. The patch uses the English language slot. [BAR Tactical HUD](https://github.com/eorjs4624-del/BAR-Tactical-HUD) is a separate, optional download.

![한국어 전투 화면](docs/game.png)

## 설치 방법

1. BAR 공식 런처에서 게임을 한 번 업데이트한 뒤 게임과 런처를 모두 닫으세요.
2. 위 다운로드 링크의 **Assets**에서 **BAR-KO-1.24-beta.1-Windows.exe**를 받으세요. Windows 64비트용이며 코드 서명은 없습니다. 전체 설치 시 약 1GB의 음성 파일이 생성됩니다. 게임 실행 공간도 남겨 두세요.
3. 게임 위치를 확인하세요. 자동으로 찾지 못하면 **경로 변경**에서 공식 런처 `Beyond-All-Reason.exe`를 고르세요.
4. **선택 해제**를 누른 뒤 원하는 항목만 켜거나 추천 구성을 쓰세요. **선택 항목 적용**을 누르면 설치하고 파일을 확인합니다. 필요한 공통 파일은 자동으로 따라옵니다.
5. 런처에서 게임을 열고 언어를 **English**로 유지하세요. 음성을 설치했다면 전투 중 **설정 → 알림**에서 음성 알림을 켜고 **ko/barko**를 선택하세요. 음성 설정 패널을 설치했다면 `/baroptions` 또는 `/barko`로 조절합니다. 일시 정지를 풀고 확인하세요.

![한국어 설치기 선택 화면](docs/setup.png)

| 선택 항목 | 동작 |
| --- | --- |
| 전투 화면 · 명령 / 유닛 · 건물 · 무기 | 전투 문구와 유닛 이름 956개, 설명 961개를 각각 선택합니다. 리전 등 실험 진영도 포함합니다. |
| 로비 · 스커미시 / 홈 공지 | 공지 번역에는 로비가 필요합니다. Chobby bcd0f76 이후에 추가된 글은 영어로 남을 수 있습니다. |
| F11 위젯 번역 / 스캐빈저 설명 | 알려진 위젯의 표시 이름과 설명을 바꿉니다. 검색과 설정용 내부 이름은 유지합니다. |
| Alt+Tab 커서 복원 / 로비 화면 갱신 | 커서와 로비 갱신을 따로 켭니다. 대전 중 FPS 보장 기능은 없습니다. |
| 전술 알림 음성 / 추가 감지 알림 | 한국어 음성팩과 추가 알림을 선택합니다. 기존에 지정한 음성은 자동 변경하지 않습니다. |
| 유닛 · 건물 응답 / 개별 이름 · 개성 대사 | 역할별 응답과 이름이 포함된 응답을 고릅니다. 개별 대사는 기본 응답이 필요합니다. |
| 자원 · 전술 조언 / 시나리오 음성 | 자원 경고와 임무 브리핑을 각각 선택합니다. 전체 스토리 더빙 또는 모든 유닛의 고유 성우를 의미하지 않습니다. |
| 전술 자막 / 음성 설정 패널 | 알림 자막과 음량·미리 듣기 패널을 따로 설치할 수 있습니다. 실제 재생에는 해당 음성이 필요합니다. |

음성팩을 끄면 여기에 의존하는 선택도 해제됩니다. 전체 설치 시 알림 180개, 임무 22개, 조언 26개, 역할 응답 135개와 조합형 응답 8,108개가 생성됩니다. 실제 발동 조건과 메시지 우선순위에 따라 일부는 들리지 않을 수 있습니다. 미리 듣기 자산은 예시 모음입니다.

## 가벼운 수동 설치

`BAR-KO-1.24-beta.1-Text.zip`에는 번역과 글꼴, F11 위젯만 들어 있습니다. 압축 안의 폴더를 BAR의 **data**에 합치세요. 같은 경로에 다른 파일이 있으면 먼저 백업하세요. 수동으로 제거할 때는 ZIP에 들어 있던 파일만 제거하세요. 자동으로 생성된 Source code 압축은 개발용입니다.

## 업데이트와 제거

같은 설치 파일을 다시 실행하면 선택을 바꾸거나 **전체 제거**할 수 있습니다. 적용할 때 선택을 푼 기존 항목은 제거됩니다. 사용자가 수정한 파일을 발견하면 덮어쓰지 않고 멈춥니다. 파티클 설정 복구를 별도로 선택하면 기존 설정을 백업하며 패치 제거 후에도 복구한 값은 유지됩니다.

**기존 통합판 사용자**는 BAR-KO를 먼저 업데이트하세요. 통합판의 기존 HUD가 제거될 때 확인 창이 뜹니다. 이어서 별도 BAR Tactical HUD를 설치하고 **Advanced Korean layout**을 선택하면 기존 한국어 전술 화면을 쓸 수 있습니다. 두 제품은 서로 다른 파일을 관리합니다.

친구와 함께 쓸 때는 각자 설치하세요. 사용자 위젯을 허용하는 방에서만 위젯이 동작합니다. [공식 행동 규정](https://www.beyondallreason.info/code-of-conduct)과 방 규칙을 따라 주세요. 비공식 베타이며 인증을 받지 않았습니다.

## 개발과 검증

Go 1.26.12 이상에서 `go test ./...`로 검사합니다. Linux에서 MinGW binutils를 설치한 뒤 `sh build.sh`로 Windows 설치기를 만듭니다. Linux와 macOS에서는 `go run . list`로 항목을 확인하고 `go run . output units,lobby,widgets`로 빈 새 경로에 선택한 구성만 내보낼 수 있습니다. Windows에서는 `go run -tags portable . output units,lobby,widgets`를 사용하세요. `payload`의 원본 Lua에는 설치 시 채워지는 설정이 있습니다. 생성된 파일을 사용하세요.

BAR test-32368-452d1d6 및 Recoil 2026.09.03의 Linux 로컬 AI전과 Wine 설치기에서 확인했습니다. Windows 실기 장기전, 모든 임무 및 공개 서버 호환성은 별도 검증이 필요합니다. 제보 시 버전, 선택한 기능, 재현 절차와 개인정보를 가린 화면을 첨부해 주세요.

코드와 한국어 패치는 [GPL-2.0-or-later](LICENSE), 글꼴은 [SIL OFL 1.1](payload/Pretendard-OFL.txt)입니다. 음성은 [Supertonic 3](https://huggingface.co/Supertone/supertonic-3) F1·F2·F3로 합성한 한국어 결과물입니다. 모델과 음색 원본은 포함하지 않습니다. 게임과 화면 속 게임 자산은 각 권리자에게 귀속됩니다.
