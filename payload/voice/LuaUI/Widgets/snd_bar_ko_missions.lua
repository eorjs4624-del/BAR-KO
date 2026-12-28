-- BAR-KO • local mission companion for BAR 32368. GPL-2.0-or-later.
-- All scenario data below is generated at build time; no scenario file is changed.
function widget:GetInfo()
    return {
        name = "BAR-KO Missions",
        desc = "한국어 임무 정보, 시작 브리핑 및 지휘탑 파괴 경고",
        author = "BAR-KO",
        license = "GNU GPL, v2 or later",
        layer = -99991, -- draw directly over the stock Mission Info body
        modalExempt = true,
        enabled = true,
    }
end

local S = Spring
local opt = S.GetModOptions()
local raw = opt and opt.scenariooptions
if type(raw) ~= "string" or #raw == 0 or S.IsReplay() or S.GetSpectatingState() then return false end
local gt = BAR and BAR.Utilities and BAR.Utilities.Gametype
if not (gt and gt.IsSinglePlayer and gt.IsSinglePlayer()) then return false end
-- Use only BAR's own archive decoder, accepting both standard payload formats.
local ok, payload = pcall(require, "common/luaUtilities/modoption_payload", nil, VFS.ZIP)
if not ok or type(payload) ~= "table" then return false end
local parsed, data = pcall(payload.Decode, raw)
if not parsed or type(data) ~= "table" or type(data.scenarioid) ~= "string" then return false end

local missions = {
    ["supcrossingvsbarbs001"] = {
        id = "sc001",
        rating = 8,
        title = "바바리안의 허를 찔러라",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "공격적인 바바리안 부대 셋이 지도 북동쪽에 상륙했습니다. 적 사령관을 모두 격파하세요.",
        body = "적이 몰려오기 전에 아군 쪽 여울목부터 요새화하세요. 중앙의 얕은 물길은 틱을 제외하면 거의 모든 유닛이 건널 수 있습니다. 이 물길은 두 바다를 잇습니다. 양쪽 바다에 매장된 막대한 금속을 누가 차지하느냐에 승패가 달렸습니다.\n\n평가 기준\n적 사령관을 빠르게 처치하고 금속과 에너지를 적게 쓸수록 유리합니다.\n\n도움말\n지도 곳곳의 바위를 회수하면 초반에 금속을 빠르게 확보할 수 있습니다.",
        line = "지도 북동쪽에 바바리안 부대가 상륙했습니다. 적 사령관 세 기를 모두 격파하십시오.",
    },
    ["threebarbscomet"] = {
        id = "sc003",
        rating = 10,
        title = "보기 드문 혜성을 잡아라",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "금속이 풍부한 넓은 평원에서 바바리안 AI 셋을 격파하세요.",
        body = "실력을 제대로 시험할 기회입니다. 금속이 이렇게 많은 지도에서 바바리안 셋을 감당할 수 있는 사람은 최상위권에서도 손에 꼽습니다. 보통 이상 난이도에서 승리했다면 공식 디스코드에 리플레이를 올려 실력을 뽐내 보세요.\n\n도움말\n• 적 하나는 첫 건물로 항공기 공장을 지을 가능성이 큽니다.\n• 적의 확장이 무척 빠릅니다. 초반부터 금속 확보를 방해하세요.\n• 일찍 기지를 급습해 적이 수비에 매달리게 만드세요.\n• 적은 아르마다와 코텍스 중 무작위 진영으로 시작합니다.\n• 공격의 고삐를 늦추면 순식간에 밀립니다.\n\n행운을 빕니다. 실력을 남김없이 발휘해야 할 겁니다!",
        line = "금속이 풍부한 평원입니다. 자원을 선점하고 적 사령관 세 기를 격파하십시오.",
    },
    ["tma20ffabarbs"] = {
        id = "sc004",
        rating = 6,
        title = "하나씩 차례로",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "자원을 차지하려는 사령관들이 맞붙었습니다. 동맹 없는 전장에서 적 사령관 일곱 기를 모두 격파하세요.",
        body = "풍부한 자원을 품은 소행성 타이코 자기 이상 지대 20에 경쟁자들이 몰려들었습니다. 적 사령관 일곱 기 모두가 눈에 띄는 상대를 없애려 혈안입니다. 사령관은 은폐해도 레이더에 잡히지만 교란기가 있으면 신호마저 감출 수 있습니다. 아르마다의 은폐형 레이더 교란탑 스니키 피트로 기습에 대비하세요.\n\n평가 기준\n적 사령관을 빠르게 처치하고 금속과 에너지를 적게 쓸수록 유리합니다.\n\n도움말\n• 적끼리도 싸웁니다. 서로 맞붙게 유도하세요.\n• 중앙에는 자원이 풍부하지만 욕심을 내면 표적이 됩니다.\n• 교란기로 이동 경로와 외딴 채굴 기지를 숨기세요.\n• 적 하나가 쓰러지는 즉시 달려들어 잔해를 차지하세요.\n• 사령관을 최우선으로 지키면서 가장 강한 상대를 파악하세요.\n• 적 사령관을 노릴 기회를 놓치지 마세요. 기술 단계를 올리기 전에 적 사령관을 하나라도 잡으면 잔해에서 회수한 금속으로 더 빨리 발전할 수 있습니다.",
        line = "적 사령관 일곱 기가 각자 세력을 키우고 있습니다. 하나씩 격파하십시오.",
    },
    ["stealtech005"] = {
        id = "sc005",
        rating = 5,
        title = "코텍스의 기술을 훔쳐라!",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "아르마다 사령관이 공장과 유닛 설계도를 대부분 잃었습니다. 다행히 적 코텍스에 해결책이 있을지도 모릅니다.",
        body = "아르마다의 전투 유닛과 공장 대부분을 사용할 수 없습니다. 사령관과 고정 방어 시설로 전선과 확장 기지를 지키세요. 적 건설 유닛의 잔해를 찾아 복구하면 전투 유닛을 생산할 수 있습니다.\n\n코텍스의 그레이브로버와 아르마다의 라자루스는 유닛을 되살리고 수리할 수 있지만 건물은 짓지 못합니다. 스텔스 기능 덕분에 적 레이더에도 잡히지 않습니다. 분해포(디건)를 쓰면 잔해까지 사라지니 신중히 조준하세요. 수비할 때는 지형도 적극 활용하세요.\n\n평가 기준\n적 사령관을 빠르게 처치하고 금속과 에너지를 적게 쓸수록 유리합니다.\n\n도움말\n• 적 기술을 얻기 전까지 값싼 경량 레이저 포탑으로 전선과 확장 기지를 지키세요.\n• 전선에 건설 유닛을 보내 포탑과 방어 시설을 지으세요.\n• 건설 포탑은 넓은 범위의 아군을 효율적으로 수리합니다.\n• 이 임무에서는 아르마다로 시작합니다. 코텍스 기술을 손에 넣으세요!",
        line = "아르마다의 설계도를 잃었습니다. 적 건설 유닛의 잔해를 복구해 코텍스의 기술을 확보하고 적 사령관을 격파하십시오.",
    },
    ["twobarbspwakonly006"] = {
        id = "sc006",
        rating = 7,
        title = "보병 전투 훈련",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "기본 보병만으로 바바리안 두 부대를 격파하세요. 적도 기본 보병만 운용할 수 있습니다.",
        body = "양쪽 모두 보병만 생산할 수 있습니다. 적의 수가 많으니 빠르게 확장하고 잔해를 회수하거나 복구해 우위를 지키세요. 적 후방을 습격하는 것도 잊지 마세요!\n\n평가 기준\n적 사령관을 빠르게 처치하고 금속과 에너지를 적게 쓸수록 유리합니다.\n\n도움말\n• 소수의 보병을 상대로는 경량 레이저 포탑이 아주 효과적입니다.\n• 쓰러진 보병을 복구하면 즉시 아군에 합류합니다. 역전의 발판으로 삼으세요.\n• 보병은 적 사령관을 찾아 처치하기에 좋습니다. 첫 사령관을 쓰러뜨리면 잔해를 꼭 확보하세요.\n• 그런트는 폰보다 사거리가 길지만 비용 대비 공격력은 낮습니다. 두 유닛의 장단점을 살리세요.",
        line = "양측 모두 기본 보병만 운용할 수 있습니다. 적 사령관 두 기를 격파하십시오.",
    },
    ["acidicquarrybarbs"] = {
        id = "sc007",
        rating = 6,
        title = "하늘을 지배하라",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "산성비 때문에 육군과 해군을 운용할 수 없습니다. 일반 대공 포탑마저 쓸 수 없는 이곳에서 항공 전력으로 적 사령관 두 기를 격파하세요.",
        body = "평소 쓰던 주력 부대를 투입할 수 없습니다. 적이 자리 잡은 바위 기둥을 어떻게 공습할지 신중히 계획하세요.\n\n도움말\n• 적 항공기를 막을 수단은 전투기뿐입니다. 서둘러 확보하세요.\n• 풍력 발전기는 파괴될 때 주변에 피해를 줍니다. 격자로 배치할 때 Z와 X로 간격을 넓히세요.\n• 항공기 생산에는 에너지가 많이 듭니다. 풍력은 출력이 들쭉날쭉하니 에너지 저장소를 하나 이상 지으세요.\n• 수송기로 사령관을 다른 기둥에 옮길 수 있습니다. 격추되면 탑승자도 즉사하니 안전할 때만 이동하세요. 건설 포탑도 수송할 수 있습니다.\n• 아르마다의 밴시는 초반에 강력한 경량 건십입니다.\n• 아르마다의 트와일라이트는 은폐와 스텔스를 갖춘 금속 채굴기입니다. 기습에 강하지만 에너지가 바닥나면 전력이 회복될 때까지 은폐가 풀릴 수 있습니다.\n\n평가 기준\n적 사령관을 빠르게 처치하고 금속과 에너지를 적게 쓸수록 유리합니다.",
        line = "산성비로 지상과 해상 작전은 불가능합니다. 항공 전력으로 적 사령관 두 기를 격파하십시오.",
    },
    ["Fallendellheadstart008"] = {
        id = "sc008",
        rating = 1,
        title = "한발 앞서서",
        win = "적 건설 유닛과 공장 모두 제거",
        loss = "아군 건설 유닛과 공장을 모두 잃음",
        summary = "이미 아군이 거점을 확보한 폴렌델에 적 사령관이 나타났습니다. 더는 세력을 넓히지 못하게 막으세요.",
        body = "사령관과 복구 봇도 건설 유닛에 포함됩니다.\n\n작은 기지와 넉넉한 자원으로 시작합니다. 정찰대로 적 사령관의 위치를 찾아 자리를 잡기 전에 처치하세요.\n\n도움말\n• 건설 포탑은 범위 안의 모든 생산과 건설을 지원합니다.\n• 적 사령관은 자원을 찾아 확장합니다. 준비가 되는 대로 저지하세요.\n• 지키기 쉬운 언덕에 풍력 발전 단지를 계속 확장하세요.\n• 전투 유닛을 곧바로 생산하거나, 초반 우위를 살려 2단계 봇 공장에서 고급 유닛을 뽑으세요.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.",
        line = "폴렌델에 적 사령관이 나타났습니다. 적의 확장을 막고 건설 유닛과 공장을 모두 제거하십시오.",
    },
    ["Tundrabackfromthedead009"] = {
        id = "sc009",
        rating = 3,
        title = "잔해 속에서 다시",
        win = "적 건설 유닛과 공장 모두 제거",
        loss = "아군 건설 유닛과 공장을 모두 잃음",
        summary = "치열한 전투 끝에 복구 봇 몇 기만 남았습니다. 잔해에서 유닛을 복구해 부대를 재건하세요. 적도 같은 계획을 세운 듯합니다.",
        body = "사령관과 복구 봇도 건설 유닛에 포함됩니다.\n\n그레이브로버 몇 기로 시작합니다. 이 복구·수리 봇은 잔해에서 유닛을 되살리지만 완전히 부서져 파편만 남으면 복구할 수 없습니다. 그레이브로버는 유닛을 생산할 수 없습니다. 건설 봇의 잔해를 찾아 복구한 뒤 기지부터 다시 세우세요.\n\n복구된 유닛은 체력 0으로 가동을 시작합니다. 그레이브로버가 계속 수리해 체력을 채워 줍니다. 금속이 급하면 잔해를 빠르게 회수할 수도 있습니다.\n\n도움말\n• 유닛을 복구하는 동안 봇 한 기당 초당 에너지 75를 씁니다. 수리에는 자원이 들지 않습니다.\n• ‘잔해 복구’ 또는 ‘회수’ 명령을 선택한 다음 마우스 왼쪽 버튼으로 끌어 범위를 지정하세요.\n• 잔해에는 원래 금속 비용의 약 60%가 남습니다. 복구는 자원을 아끼고, 회수는 시간을 아껴 초반 경제를 키워 줍니다.\n• 건설 유닛과 공장부터 복구하세요!\n• 잔해 사이의 중립 유닛은 공격받을 때만 반격합니다.\n• 사령관과 미끼 사령관은 중립 및 적 유닛과 건물을 노획할 수 있습니다.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.",
        line = "건설 로봇의 잔해부터 찾아 복구하세요. 적의 건설 유닛과 공장을 모두 파괴하십시오.",
    },
    ["strongholdkilltraitor010"] = {
        id = "sc010",
        rating = 4,
        title = "기밀을 사수하라",
        win = "포로가 된 코텍스 사령관 처치",
        loss = "내 사령관 파괴",
        summary = "아르마다가 코텍스 사령관을 생포했습니다. 아군의 기술을 훔쳐 아군 진영에 잠입하려는 적의 계획을 저지하세요.",
        body = "정보부에 따르면 사령관은 여전히 억류 중이며 제어 프로그램도 침해당했습니다. 기술 유출을 막기 위해 소규모 전진 기지를 세우고 레이더 교란기로 숨겨 뒀습니다. 적이 눈치채기 전에 포로가 된 사령관을 신속하게 제거하세요.\n\n도움말\n• 임무가 버거우면 난이도를 낮춰 보세요.\n• 자원이 풍부해 적의 확장 속도가 빠릅니다.\n• 초반 공습에 대비해 전진 기지에는 대공 포탑이 설치돼 있습니다.\n• 적 기지는 2단계 지상 방어 시설과 대공망이 겹겹이 지키고 있습니다.\n\n평가 기준\n임무 완료 시간과 목표 사령관을 처치하는 데 사용한 자원입니다.",
        line = "아르마다가 코텍스 사령관을 생포했습니다. 기밀이 유출되기 전에 포로가 된 사령관을 제거하십시오.",
    },
    ["SpeedMetalSnipe011"] = {
        id = "sc011",
        rating = 8,
        title = "째깍째깍",
        win = "적 사령관 처치",
        loss = "내 사령관 파괴",
        summary = "금속이 풍부한 스피드 메탈의 길목에서 코텍스 사령관과 그가 애지중지하는 베히모스 네 기가 앞을 막아섭니다.",
        body = "적은 손꼽히는 맷집을 자랑하는 코텍스의 베히모스를 네 기나 보유했다고 합니다. 느려도 일단 기지에 도달하면 승산이 거의 없습니다. 정보부가 적 기지와 도로를 따라 은폐형 감시 장치 비홀더를 설치해 두었습니다. 적의 위치는 알 수 있지만 막아 주지는 못합니다. 적 사령관을 먼저 저격해 전의를 꺾는 건 어떨까요?\n\n도움말\n• 어디에나 고효율 채굴기를 지을 수 있습니다. 풍속이 항상 최대라 풍력 발전기 한 기가 초당 에너지 25를 생산합니다.\n• 비홀더 열두 기와 은폐를 유지할 에너지가 있습니다. 베히모스가 도착할 때까지 남은 시간을 가늠하세요.\n• 지상 경로는 베히모스가 막을 테니 공중 침투를 고려하세요. 아르마다의 밴시는 기관총을 갖춘 날렵한 경량 건십이고, 스톰브링어는 폭탄 다섯 발을 일렬로 투하합니다. 폭격에 앞서 정찰기를 보내세요.\n• 스토크로 병력을 투하할 수도 있습니다. 적 경량 대공 포탑을 피해 신중히 접근하세요.\n• 최후의 수단으로 사령관의 분해포(디건)를 쓰면 베히모스도 한 방입니다. 다만 사령관이 죽으면 패배합니다!\n\n평가 기준\n완료 시간과 적 사령관 처치에 사용한 자원입니다.",
        line = "베히모스 네 기가 접근하고 있습니다. 기지에 도달하기 전에 적 사령관을 제거하십시오.",
    },
    ["avalanchemines012"] = {
        id = "sc012",
        rating = 2,
        title = "지뢰밭은 내 세상!",
        win = "아르마다 증원군 전멸",
        loss = "내 유닛 전멸",
        summary = "은밀한 전초 기지 근처에 아르마다 증원군이 집결하고 있습니다. 가용 전력은 지뢰 매설 차량과 정찰 차량뿐입니다. 기지를 들키지 않게 주변에 지뢰를 깔고 적을 유인하세요.",
        body = "도움말\n• 지뢰는 적이 접근하거나 지뢰 자체가 파괴되면 폭발합니다. Ctrl + D로 자폭시켜 즉시 터뜨릴 수도 있습니다.\n• 정찰 차량으로 적을 지뢰밭에 유인하세요.\n• 매설 차량은 적 레이더에 잡히지 않고 단거리 교란기로 매설 중인 지뢰도 숨깁니다.\n• 지뢰는 스텔스 기능이 있고 완성되면 자동으로 은폐합니다. 에너지가 바닥나면 잠시 은폐가 풀릴 수 있습니다.\n• 매설 차량으로 지면을 강제 공격하면 넓은 범위의 지뢰를 제거합니다.\n• 지뢰를 포함한 모든 은폐 유닛은 적과 너무 가까워지면 드러납니다.\n• 드래곤스 티스로 벽을 세워 적을 지뢰밭으로 몰아넣으세요.\n\n평가 기준\n적을 유인해 전멸시키는 데 걸린 시간과 소모한 자원입니다.",
        line = "아르마다 증원군이 집결하고 있습니다. 기지를 숨기고 정찰 차량으로 적을 지뢰밭에 유인하십시오.",
    },
    ["shoretoshorevsbarb013"] = {
        id = "sc013",
        rating = 1,
        title = "바다로 나아가다",
        win = "적 건설 유닛과 공장 모두 제거",
        loss = "아군 건설 유닛과 공장을 모두 잃음",
        summary = "손꼽히게 넓은 지도에서 해군과 공군을 지휘해 적을 격파하세요. 상대도 해전에 익숙하지 않습니다.",
        body = "사령관과 복구 봇도 건설 유닛에 포함됩니다.\n\n해전에서는 수상함과 잠수함, 호버크래프트, 항공기, 때로는 수륙양용 유닛까지 서로의 약점을 보완해야 합니다.\n\n도움말\n• 코텍스의 2단계 봇 덕은 단거리 레이저와 어뢰를 갖췄습니다. 수중에서 사격할 수 있는 유일한 수륙양용 유닛입니다.\n• 아르마다의 2단계 봇 플래티퍼스는 단거리 레이저와 대공 미사일을 갖췄습니다. 수면을 헤엄치며 습격과 지원에 활약합니다.\n• 3단계 실험형 조립 공장의 일부 유닛은 물을 건널 수 있습니다. 키가 커서 물속에서도 수상 목표를 공격하는 기체도 있습니다.\n• 대형 지도에서는 핵미사일이 위협적입니다. 지상형 또는 이동식 핵 요격 체계를 갖추세요.\n• 항공모함은 해상에서 항공기를 수리하며 핵 요격 미사일도 갖추고 있습니다.\n• 기함의 장거리 집중 화력은 타의 추종을 불허합니다.\n• 대공 방어가 부족한 함대는 뇌격기로 순식간에 격파할 수 있습니다.\n\n평가 기준\n임무를 빨리 완수하고 적을 제거하는 데 쓴 자원이 적을수록 유리합니다.",
        line = "바다 건너편에 적이 있습니다. 해군과 공군을 동원해 적의 건설 유닛과 공장을 모두 제거하십시오.",
    },
    ["pinewoodvsbarb014"] = {
        id = "sc014",
        rating = 2,
        title = "안전한 피난처",
        win = "적 건설 유닛과 공장 모두 제거",
        loss = "아군 건설 유닛과 공장을 모두 잃음",
        summary = "지도 남동쪽에 적 사령관이 상륙했습니다. 사령관과 남은 적 건설 유닛, 공장을 모두 제거해 이곳의 자원을 차지하세요.",
        body = "사령관과 복구 봇도 건설 유닛에 포함됩니다.\n\n강이 지도를 둘로 가릅니다. 호버크래프트와 수륙양용 유닛은 강 양쪽을 자유롭게 오갈 수 있습니다. 중앙 다리는 위쪽의 돌출된 고지에서 방어하기 좋습니다. 아군 쪽 교두보에 간단한 방어 시설부터 서둘러 지으세요. 산맥이 장거리 플라스마 포격을 막아 줍니다.\n\n도움말\n• 금속 채굴기 3기, 태양광 발전기 2기, 봇 공장 순으로 지으세요.\n• 초반에 전투 유닛 몇 기를 보내 다리를 확보하세요.\n• 강을 건너오는 수륙양용 유닛과 호버크래프트에 주의하세요.\n• 다리를 지키며 강 서쪽의 금속을 확보하면 2단계로 올라갈 자원이 모일 겁니다.\n• 경합 지역에는 자원이 적으니 아군 쪽 매장지부터 확보하세요.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.\n\n난이도별 자원 보정\n입문 · 아군 +50%, 적 -50%\n초급 · 아군 +25%, 적 -25%\n보통 · 양쪽 모두 기본값\n어려움 · 아군 기본값, 적 +50%\n극악 · 아군 기본값, 적 +100%",
        line = "남동쪽에 적 사령관이 상륙했습니다. 사령관을 비롯한 적 건설 유닛과 공장을 모두 제거하십시오.",
    },
    ["thronekoth015"] = {
        id = "sc015",
        rating = 3,
        title = "고지의 왕",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "스론의 정상을 차지한 당신을 끌어내리려고 적 사령관 일곱 기가 손을 잡았습니다. 모두 격파해 왕관을 지키세요.",
        body = "스론 가장자리의 일곱 돌출 지형을 적 사령관들이 하나씩 차지했습니다. 이들은 일찍부터 정찰대를 보냅니다. 마음껏 확장하게 내버려 두면 기술 수준도 빠르게 올라갑니다. 아군은 기초 방어 시설과 소규모 대공망으로 3층을 확보한 상태입니다.\n\n도움말\n• 최소한 3층만큼은 재빨리 장악하고 모든 금속 매장지로 확장하세요.\n• 이 지도에서는 풍력 발전이 아주 효율적입니다.\n• 적이 영리하지는 않아도 2층까지 내주면 위협적입니다.\n• 버겁다면 난이도를 낮춰 도전해 보세요.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.\n\n난이도별 자원 보정\n입문 · 아군 +50%, 적 -50%\n초급 · 아군 +25%, 적 -25%\n보통 · 양쪽 모두 기본값\n어려움 · 아군 기본값, 적 +50%\n극악 · 아군 기본값, 적 +100%",
        line = "적 사령관 일곱 기가 연합했습니다. 고지를 지키며 적 사령관을 모두 격파하십시오.",
    },
    ["neuropeww225"] = {
        id = "sc016",
        rating = 5,
        title = "제25차 세계 대전",
        win = "적 사령관 모두 격파",
        loss = "내 사령관 파괴",
        summary = "뉴로프 대륙 곳곳에 여러 동맹이 결성됐습니다. 북서쪽 섬에서 출발해 대륙 전역을 되찾으세요.",
        body = "사령관 세 기가 대륙 중앙을 장악했고 동쪽과 남동쪽, 남서쪽 세력도 동맹을 맺었습니다. 중립을 지키려던 북부와 중부 지역마저 전쟁을 준비 중입니다. 아군은 북서쪽 큰 섬에서 시작합니다. 정찰에 따르면 자원이 풍부한 북쪽 섬은 아직 어느 세력도 차지하지 않았습니다.\n\n도움말\n• 북서쪽 바다는 금속이 풍부하며 조력 발전에도 적합합니다.\n• 차량 공장이나 봇 공장으로 본섬을 확보하세요. 이어서 항공기 공장을 짓고 수송기로 건설 유닛을 실어 나르며 북쪽 섬을 선점하세요.\n• 초기에는 적끼리 싸우느라 바쁘겠지만 항공기와 호버크래프트로 정찰을 올 수 있습니다.\n• 육상 핵 요격 시설이나 핵 요격 능력이 있는 함선으로 핵공격에 대비하세요.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.\n\n난이도별 자원 보정\n입문 · 아군 +50%, 적 -50%\n초급 · 아군 +25%, 적 -25%\n보통 · 양쪽 모두 기본값\n어려움 · 아군 기본값, 적 +50%\n극악 · 아군 기본값, 적 +100%",
        line = "뉴로프 대륙에 여러 동맹이 결성됐습니다. 북서쪽 섬에서 출발해 적 사령관을 모두 격파하십시오.",
    },
    ["archsimkatshelpers017"] = {
        id = "sc017",
        rating = 1,
        title = "도움이 필요할 때",
        win = "적 사령관 모두 격파",
        loss = "아군 사령관 전멸",
        summary = "아군 사령관 두 기와 힘을 합쳐 적 사령관을 모두 격파하세요.",
        body = "적 사령관 세 기도 이 지역에 거점을 세우고 있습니다. 주요 진격로는 세 갈래입니다. 맡은 길을 돌파해 적을 전멸시키세요. 아군 사령관 두 기가 썩 영리하지는 않아도 전선을 지키는 데 힘이 될 겁니다.\n\n도움말\n• 진격로 사이의 물은 얕아서 거의 모든 유닛이 건널 수 있습니다.\n• 바람이 강하게 불다가도 순식간에 멎습니다.\n• 에너지 저장소로 발전량 변동에 대비하거나 태양광 발전기를 병행하세요.\n• 초반부터 공습을 받을 수 있으니 기지에 간단한 대공망을 갖추세요.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.\n\n난이도별 자원 보정\n입문 · 아군 +50%, 적 -50%\n초급 · 아군 +25%, 적 -25%\n보통 · 양쪽 모두 기본값\n어려움 · 아군 기본값, 적 +50%\n극악 · 아군 기본값, 적 +100%",
        line = "아군 사령관 두 기와 합류해 적 사령관을 모두 격파하십시오.",
    },
    ["pinewoodfatboy018"] = {
        id = "sc018",
        rating = 5,
        title = "일당백 로봇 부대",
        win = "적 사령관 모두 격파",
        loss = "내 유닛 전멸",
        summary = "기지를 잃은 소수의 잔존 병력으로 막강한 코텍스에 맞서야 합니다. 팻보이와 건슬링어, 웰더, 그리고 약간의 지원 병력이 마지막 희망입니다.",
        body = "전투에서 패해 기지는 복구할 수 없는 상태입니다. 남은 병력을 최대한 살려 코텍스 요새를 무너뜨리고 사령관을 처치하세요.\n\n팻보이, 건슬링어, 웰더, 레이더 봇 컴퍼스, 첩보 봇 고스트 몇 기와 복구 봇 라자루스 두 기로 시작합니다. 에너지는 은폐와 레이더를 유지할 만큼만 있습니다. 적도 기술력에 타격을 입어 2단계 유닛을 만들지 못하지만, 시간을 주면 1단계 병력만으로도 아군을 압도할 수 있습니다. 다리에 적이 지뢰를 매설했다는 보고가 있으니 접근할 때 각별히 주의하세요.\n\n도움말\n• 고스트는 은폐와 스텔스를 갖췄습니다. 자폭시키면 광역 전자기파로 적을 마비시킵니다.\n• 팻보이는 사거리와 폭발 범위가 크지만 둔합니다. 건슬링어로 1단계 소형 유닛의 접근을 막으세요.\n• 건슬링어는 피해를 입어도 빠르게 회복합니다. 적에게 피해를 줘 경험치를 쌓으면 체력이 늘고 재장전도 빨라집니다.\n• 튼튼한 웰더를 앞세워 방어 시설의 화력을 받아 내세요.\n• 컴퍼스는 시야가 매우 넓지만 무척 약합니다.\n• 라자루스로 잔해에서 유닛을 복구하세요. 광역 공격으로 파편만 남으면 복구할 수 없습니다.\n• 이동 유닛에 위치 사수 명령을 내리면 시야에 적이 들어와도 쫓아가지 않습니다.\n• 지도 곳곳에서 쓸 만한 잔해를 찾아보세요.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.\n\n난이도별 자원 보정\n입문 · 아군 +50%, 적 -50%\n초급 · 아군 +25%, 적 -25%\n보통 · 양쪽 모두 기본값\n어려움 · 아군 기본값, 적 +50%\n극악 · 아군 기본값, 적 +100%",
        line = "기지를 잃었습니다. 팻보이와 지원 병력을 지켜 코텍스 사령관을 제거하십시오.",
    },
    ["glaciergoliath018"] = {
        id = "sc019",
        rating = 6,
        title = "다윗과 골리앗",
        win = "적 사령관 모두 격파",
        loss = "내 유닛 전멸",
        summary = "차르, 타이거, 네고시에이터와 소수의 지원 병력만 남았습니다. 기지 없이 빙하 협곡을 돌파하고 몰려오는 아르마다 1단계 병력을 뚫어 사령관을 처치하세요.",
        body = "차량 몇 대로 험난한 빙하 협곡을 지나 아르마다 기지 한가운데로 진입해야 합니다. 다행히 적 사령관이 쓸 수 있는 기술은 많지 않습니다. 적 본진의 방벽 입구 주변에 지뢰가 매설됐다는 보고가 있습니다. 조심스레 접근하거나 차르의 강력한 광역 포격으로 지뢰를 제거하세요. 이번 임무에서는 기지를 지을 수 없습니다.\n\n도움말\n• 스펙터는 은폐와 스텔스를 갖춘 첩보 봇입니다. 자폭시키면 광역 전자기파로 적을 마비시킵니다.\n• 차르는 사거리와 폭발 범위가 크지만 둔합니다. 타이거로 작은 1단계 유닛의 접근을 막으세요.\n• 네고시에이터는 느리지만 사거리가 매우 길어 정지한 표적을 쉽게 제거합니다.\n• 그레이브로버는 잔해를 복구할 수 있습니다. 광역 공격으로 파편만 남으면 복구가 불가능합니다.\n• 지도 곳곳에 임무에 도움이 될 만한 잔해가 있을 수 있습니다.\n\n평가 기준\n임무를 빨리 완수하고 적을 전멸시키는 데 쓴 자원이 적을수록 유리합니다.\n\n난이도별 자원 보정\n입문 · 아군 +50%, 적 -50%\n초급 · 아군 +25%, 적 -25%\n보통 · 양쪽 모두 기본값\n어려움 · 아군 기본값, 적 +50%\n극악 · 아군 기본값, 적 +100%",
        line = "기지를 건설할 수 없습니다. 차르를 앞세워 빙하 협곡을 돌파하고 적 사령관을 제거하십시오.",
    },
    ["FortressAssault"] = {
        id = "sc020",
        rating = 0,
        title = "요새 공략전",
        win = "적 공장 전부 파괴",
        loss = "아군 건설 유닛과 공장을 모두 잃음",
        summary = "근처에 버려진 적 기지가 있습니다. 방어 시설은 여전히 작동합니다. 사령관님, 기지를 파괴하십시오!",
        body = "공장을 모두 파괴한 뒤에도 전투가 계속되면 남은 적 건설 유닛과 복구 봇을 제거하세요.\n\n적은 방어에만 전념하므로 먼저 공격해 올 걱정은 없습니다. 기지로 들어가는 길은 여러 갈래이고 경로마다 방어 수준이 다릅니다.",
        line = "버려진 요새의 방어 시설이 아직 작동합니다. 방어선을 뚫고 적 공장을 모두 파괴하십시오.",
    },
    ["Begin04"] = {
        id = "sc021",
        rating = 9,
        title = "새로운 시작",
        win = "적 공장 전부 파괴",
        loss = "아군 건설 유닛과 공장을 모두 잃음",
        summary = "교신 수신 중…\n사령관님, 정보에 따르면 코텍스 기지가… 아직 가동… 수색하여 파괴…\n교신이 끊겼습니다.",
        body = "공장을 모두 파괴한 뒤에도 전투가 계속되면 남은 적 건설 유닛과 복구 봇을 제거하세요.\n\n도움말\n• 최대한 빨리 방어막을 구축하세요.\n• 적 건설 유닛을 노획해 상대 기술을 확보하세요.\n• 초반 대공 방어를 잊지 마세요.",
        line = "교신 수신 중. 사령관님, 정보에 따르면 코텍스 기지가… 아직 가동… 수색하여 파괴… 교신이 끊겼습니다.",
    },
    ["Begin06"] = {
        id = "sc022",
        rating = 10,
        title = "패권",
        win = "적 건설 유닛과 공장 모두 제거",
        loss = "아군 건설 유닛과 공장을 모두 잃음 또는 아군 AI 지휘탑 파괴",
        summary = "격전 끝에 코텍스 사령관 한 기가 아르마다에 합류하기로 했습니다. 이 계획을 알아챈 다른 코텍스 사령관들이 이탈을 막으려고 대군을 보냈습니다.",
        body = "사령관과 복구 봇도 건설 유닛에 포함됩니다.\n\n잔해에서 유닛을 복구하는 라자루스 몇 기로 시작합니다. 적에게 위치를 들키지 않고 압도적인 군대를 키워야 승산이 있습니다.\n\n적을 절대 얕보지 마세요!\n살아남기 위해 싸우는 동안 아군 방어도 보강해야 합니다. 아군 코텍스 지휘탑이 파괴되면 즉시 패배합니다.\n\n증원 일정\n• 임무 시작 약 9분 후에 플레이어와 동맹군 모두 첫 증원군을 받습니다.\n• 적 지원군은 8분 주기와 20분 주기로 도착합니다.\n\n도움말\n• 한정된 병력과 건물을 아군과 나누면 양쪽의 경제력과 전투력을 함께 키울 수 있습니다.\n• 미끼 사령관으로 아군 건설 유닛을 노획하면 아군 진영의 유닛을 생산할 수 있습니다.\n• 레이더 교란 유닛과 시설로 위치를 숨기세요.\n• 복구 봇은 잔해에서 유닛을 복구할 때 초당 에너지 75를 씁니다. 수리에는 자원이 들지 않습니다.\n• ‘잔해 복구’ 또는 ‘회수’ 명령을 선택한 다음 마우스 왼쪽 버튼으로 끌어 범위를 지정하세요.\n\n평가 기준\n임무 완료 시간과 승리 조건 달성에 쓴 자원입니다.\n\n이 임무의 자원 보정에 주의하세요.\n입문 · 아군 +50%, 적 -20%\n초급 · 아군 +25%, 적 -10%\n보통 · 양쪽 모두 기본값\n어려움 · 아군 -10%, 적 +25%\n극악 · 아군 -20%, 적 +50%",
        line = "코텍스의 추격대가 오고 있습니다. 아군 지휘탑을 지키고 적의 건설 유닛과 공장을 모두 제거하십시오.",
    },
}
local failure = "아군 지휘탑이 파괴됐습니다. 임무에 실패했습니다."
local mission = missions[data.scenarioid]
if not mission then return false end
missions, data, raw, payload, opt = nil, nil, nil, nil, nil

local function selected()
    return S.GetConfigString("voiceset", "") == "ko/barko"
end
local function koreanUI()
    return BAR.I18N and BAR.I18N("ui.missioninfo.title") == "임무 정보"
end
local function volume()
    local n = WG.notifications
    if not (n and n.getSpoken and n.getSpoken() and n.getVolume) then return 0 end
    local v = tonumber((n.getVolume())) or 0
    return v > 0 and math.min(1, v) or 0
end
local function caption(line)
    local n = WG.notifications
    if n and n.getMessages and n.getMessages() and WG.messages and WG.messages.addMessage and koreanUI() then
        WG.messages.addMessage(line)
    end
end
local function play(id)
    local v = volume()
    if v <= 0 or not selected() then return false end
    -- Sound item names are registered by BAR's gamedata/soundsVoice.lua.
    -- Only bundled IDs from the table above and the literal failure ID are used.
    local called, result = pcall(S.PlaySoundFile, "sounds/voice/ko/barko/Missions/" .. id .. ".wav", v, "ui")
    return called and result ~= false
end
local function restored()
    if S.GetGameState then
        local _, fromSave = S.GetGameState()
        if fromSave then return true end
    end
    local id = S.GetGameRulesParam("save_gameID")
    return (id and id ~= "" and id ~= 0) or (tonumber((S.GetGameRulesParam("totalSaveGameFrame"))) or 0) > 0
end

local fresh = S.GetGameFrame() <= 0 and not restored()
local elapsed, hold, ownUntil, failed, failedWait, endFrame
local idleGap
local function release()
    if ownUntil and WG.barKoMissionVoiceUntil == ownUntil then WG.barKoMissionVoiceUntil = nil end
    ownUntil, hold = nil, nil
end
local function reserve(seconds)
    ownUntil = S.GetGameSeconds() + seconds
    WG.barKoMissionVoiceUntil = ownUntil
end
local function cancelIntro()
    elapsed, idleGap = nil, nil
    release()
end

function widget:GameStart()
    if not fresh then return end
    fresh = false
    if endFrame or failed or not selected() or S.GetGameFrame() > 1 or restored() or S.GetSpectatingState() then return end
    elapsed = 0
    if volume() > 0 then reserve(19) end
end

function widget:GameOver()
    endFrame = S.GetGameFrame()
    fresh = false
    cancelIntro()
end

function widget:Shutdown()
    failedWait = nil
    cancelIntro()
end

-- In Begin06 the one critical Allied AI unit is mission_command_tower, team 1.
-- Respond to the engine event, never to arbitrary chat, console or replay text.
if mission.id == "sc022" then
    function widget:UnitDestroyed(_, defID, teamID)
        local tower = UnitDefNames and UnitDefNames.mission_command_tower
        if failed or teamID ~= 1 or not tower or not tower.id or defID ~= tower.id then return end
        if endFrame and S.GetGameFrame() ~= endFrame then return end
        if not endFrame and S.GetSpectatingState() then return end
        failed = true
        cancelIntro()
        if selected() then
            caption(failure)
            -- BAR queues BattleDefeat immediately. Leave its audio channel clear first.
            if volume() > 0 then failedWait = 3.5 end
        end
    end
end

function widget:Update(dt)
    if failedWait then
        failedWait = failedWait - dt
        if failedWait <= 0 or not selected() then
            failedWait = nil
            if selected() then play("sc022_failed") end
        end
    end
    if not elapsed and not hold then return end
    if not selected() or S.GetSpectatingState() or restored() then
        cancelIntro()
        return
    end
    if hold then
        hold = hold - dt
        if hold <= 0 then release() else reserve(hold + 1) end
        return
    end
    if volume() == 0 then release() elseif not ownUntil or ownUntil < S.GetGameSeconds() + 3 then reserve(19) end
    local _, _, paused = S.GetGameSpeed()
    if paused then return end
    elapsed = elapsed + dt
    -- Wait at least seven seconds of both gameplay and wall time, even at high speed.
    local gameSeconds = S.GetGameSeconds()
    if elapsed < 7 or gameSeconds < 7 then return end
    -- Stronghold starts with idle builders. BAR checks them around frame 315.
    -- Leave real playback time after this check, even when simulation speed changes.
    if mission.id == "sc010" then
        if gameSeconds < 11 then return end
        if not idleGap then idleGap = elapsed + 3.2 end
        if elapsed < idleGap then return end
    end
    elapsed = nil
    caption(mission.line)
    if play(mission.id) then
        hold = 12
        reserve(hold)
    else
        release()
    end
end

-- BAR's mission modal owns all clicks, Escape, pause state and reopening.
-- Read its public visibility flag and redraw only its text area in Korean.
local panel
local function visible()
    return WG.missioninfo and WG.missioninfo.isvisible and WG.missioninfo.isvisible()
        and selected() and koreanUI() and WG.fonts and WG.fonts.getFont
end
local function layout()
    local w, h = S.GetViewGeometry()
    if w < 1 or h < 1 then return end
    local scale = ((w + h) / 2000) * 0.65 * (1 - 0.11 * (w / h - 1.78))
    local width, height = math.floor(1050 * scale), math.floor(520 * scale)
    if width < 1 or height < 1 or width > w or height > h then return end
    local left, top = math.floor((w - width) * 0.5), math.floor((h + height) * 0.5)
    local font = WG.fonts.getFont()
    if not font then return end
    local rows, rowHeight = {}, 24 * scale
    local function add(text, emphasis)
        local size = emphasis and 18 or 17
        local line = ""
        local function push()
            rows[#rows+1] = {text = line, emphasis = emphasis, size = size * scale}
        end
        for word in text:gmatch("%S+") do
            local nextLine = (line == "") and word or (line .. " " .. word)
            if line ~= "" and font:GetTextWidth(nextLine) * size > 965 then
                push()
                line = word
            else
                line = nextLine
            end
        end
        if line ~= "" then push() end
    end
    add("승리 조건    " .. mission.win, true)
    add("패배 조건    " .. mission.loss, true)
    add("작전 개요", true)
    for line in mission.summary:gmatch("[^\n]+") do add(line) end
    add("작전 설명", true)
    for line in mission.body:gmatch("[^\n]+") do
        add(line, line == "도움말" or line == "평가 기준" or line == "난이도별 자원 보정" or line == "증원 일정")
    end
    return {x = left, y = top, w = width, h = height, s = scale, rows = rows,
        first = 1, count = 17, step = rowHeight, font = font}
end
function widget:ViewResize() panel = nil end
function widget:FontsChanged() panel = nil end
function widget:LanguageChanged() panel = nil end

function widget:MouseWheel(up, value)
    if not panel or not visible() or value == 0 then return false end
    local last = math.max(1, #panel.rows - panel.count + 1)
    panel.first = math.max(1, math.min(last, panel.first + (up and -3 or 3)))
    -- Native Mission Info consumes this event; never claim a world input here.
    return false
end

-- Mission Info keeps its last display list for one more DrawScreen after
-- Escape or an outside click. Keep the translated face over that last frame.
local drewPanel = false
function widget:DrawScreen()
    local show = visible()
    local closing = drewPanel and not show
    drewPanel = not not show
    if not show and not (closing and panel and selected() and koreanUI()
        and WG.missioninfo and WG.fonts and WG.fonts.getFont and not S.IsGUIHidden()) then return end
    panel = panel or layout()
    if not panel then return end
    local p, f = panel, panel.font
    local x, y, s, w, h = p.x, p.y, p.s, p.w, p.h
    local below = math.min(#p.rows, p.first + p.count - 1)
    gl.Texture(false)
    gl.Color(0.047, 0.064, 0.083, 1)
    gl.Rect(x + 5*s, y - h + 5*s, x + w - 5*s, y - 5*s)
    gl.Color(0.27, 0.62, 0.70, 0.65)
    gl.Rect(x + 24*s, y - 55*s, x + w - 24*s, y - 54*s)
    if #p.rows > p.count then
        local bar = p.step * p.count / #p.rows
        local start = y - 65*s - (p.first - 1) * bar
        gl.Color(0.31, 0.67, 0.75, 1)
        gl.Rect(x + w - 19*s, start - bar * p.count, x + w - 14*s, start)
    end
    gl.Color(1, 1, 1, 1)
    f:Begin()
    f:SetTextColor(0.92, 0.97, 1, 1)
    f:Print(mission.title, x + 30*s, y - 38*s, 24*s, "n")
    f:SetTextColor(0.7, 0.82, 0.88, 1)
    local rating = "기본 난이도   보통"
    if mission.rating > 0 then rating = rating .. "    ·    체감 난이도   " .. mission.rating .. "/10" end
    f:Print(rating, x + w - 32*s, y - 35*s, 16*s, "rn")
    for i = p.first, below do
        local row = p.rows[i]
        if row.emphasis then f:SetTextColor(1, 0.82, 0.48, 1) else f:SetTextColor(0.90, 0.92, 0.95, 1) end
        f:Print(row.text, x + 30*s, y - 82*s - (i - p.first) * p.step, row.size, "n")
    end
    f:SetTextColor(0.68, 0.8, 0.87, 1)
    local hint = "Esc로 닫기"
    if #p.rows > p.count then hint = "마우스 휠로 스크롤    ·    " .. hint end
    f:Print(hint, x + 30*s, y - h + 20*s, 15*s, "n")
    f:Print(p.first .. "–" .. below .. " / " .. #p.rows, x + w - 32*s, y - h + 20*s, 15*s, "rn")
    f:End()
end
