-- SPDX-License-Identifier: GPL-2.0-or-later
-- @installed-components
-- The HUD and radio own their saved preferences. Only the game owns UI scale.
local widget, S = widget, Spring
if S.IsReplay() then return false end

function widget:GetInfo()
    return {
        name = "BAR-KO Options", desc = "유닛 응답과 전술 조언을 조절합니다. /baroptions로 엽니다.",
        author = "BAR-KO", license = "GNU GPL v2 or later", layer = -99020, enabled = true,
    }
end

local floor, max, min = math.floor, math.max, math.min
local function round(v) return floor(v + .5) end
local function clamp(v, a, b) return max(a, min(v, b)) end

-- Two sections per page. The HUD supplies the localized labels and indexes.
local pages = {
    {"빠른 설정", "화면", {"uiscale","typeface","icons","opacity"}, "한국어 음성", {"mode","volume","advisor"}},
    {"전술 정보", "화면 스타일", {"layout","palette","font","pace"}, "전술 분석", {"advice","combat","mods"}},
    {"정보창", "커서 정보", {"tips","tipDock","tipSize","delay"}, "상세 정보", {"detail","detailSize","depth"}},
    {"자원·명령", "자원", {"teamBars","depletion","balance","forecast"}, "전술 화면", {"mapFrame","tileStyle","orders"}},
}
pages[5]={"음성 조절", "응답 음량 비율", {"preset","report","field","base"}, "목소리 미리 듣기", {"audition"}}
local channels={"report","field","base"}
pages[6]={"전술 무전","상황별 응답  /  유닛을 하나만 선택했을 때",{"distress","arm","cor","leg"},"시설과 전술 AI",{"samples","demohelp"}}
local demoLabels={arm="아르마다  ·  블리츠",cor="코텍스  ·  브루트",leg="리전  ·  녹투아"}
local listenLabel={basedemo="기지 방송",powerdemo="전력 진단",metaldemo="금속 진단"}
local names={report="전술 조언",field="유닛",base="건물"}
local presets={{100,100,100},{100,60,45},{100,0,0}}
local mixTitles={"균형","전투 집중","조언만"}
local note,ttl=nil,0
local function clearNotice() note,ttl=nil,0 end
function widget:Update(dt)
    if ttl>0 then
        ttl=ttl-dt
        if ttl<=0 then clearNotice() end
    end
end
local modes = {"on","classic","orders","off"}
local modeNames = {"mode","유닛 응답",1,"이름과 명령","역할과 명령","명령만","응답 끔"}
if not parts.named then
    modes={"on","orders","off"}
    modeNames={"mode","유닛 응답",1,"역할과 명령","명령만","응답 끔"}
end
local advisorNames = {"advisor","전술 조언",1,"켬","끔"}
local label = {opacity="정보창 불투명도",font="하단 글자 크기",tint="화면 색상",theme="화면 색상"}
local hints = {
    "설정은 바로 적용됩니다. 다음 게임에서도 그대로 사용할 수 있습니다.",
    "통합형은 미니맵과 명령 메뉴, 자원 표시도 함께 바꿉니다.",
    "커서 정보창과 상세창의 크기를 따로 조절할 수 있습니다.",
    "미니맵과 명령 메뉴, 상단 자원바는 통합형 화면에서 바뀝니다.",
}
hints[5]="위쪽의 비율은 빠른 설정의 응답 음량에 적용됩니다. 기본 전투 알림은 게임 설정에서 조절하세요."
hints[6]="음성 조절에서 유닛, 건물, 전술 조언의 음량을 따로 바꿀 수 있습니다."
local tips = {
    preset="전투 집중은 유닛과 건물의 응답을 줄이고 전술 조언은 유지합니다.",
    report="자원과 건설 예측, 방어막과 공중 위협에 대한 전술 안내입니다.",
    field="사령관, 차량, 로봇, 항공기 등의 응답입니다. 0%로 두면 이 목소리만 꺼집니다.",
    base="공장, 방어 시설, 발전소 등의 응답입니다. 0%로 두면 이 목소리만 꺼집니다.",
    listen="전투 명령을 내리지 않고 실제 음성 파일만 들어봅니다.",
    uiscale="게임 전체 UI 크기입니다. BAR의 인터페이스 설정에도 반영됩니다.",
    opacity="커서 정보창과 상세창의 배경입니다. 숫자가 낮을수록 더 투명해집니다.",
    typeface="정보창의 본문 글꼴을 선택합니다.",
    mode="‘명령만’은 유닛 선택 시 음성을 생략합니다. ‘응답 끔’은 전술 조언도 끕니다.",
    advisor="전술 조언은 자원 부족과 건설 진행 상황, 공중 위협 등을 음성으로 알려 줍니다.",
    volume="막대를 끌거나 휠을 굴려 유닛 응답과 전술 조언의 음량을 함께 조절하세요.",
    advice="Shift를 선택하면 Shift 키를 누르는 동안에만 강점과 약점, 추천 정보를 표시합니다.",
    mods="Shift를 눌러 무기별 피해 배율을 확인할 수 있습니다.",
    reset="게임 전체 UI 크기를 제외한 BAR-KO 설정을 기본값으로 되돌립니다.",
}

local function rgb(hex)
    local c = {}
    for pair in hex:gmatch("%x%x") do c[#c + 1] = tonumber(pair, 16) / 255 end
    return c
end
local ink, white, muted = rgb("121A1E"), rgb("F6F6F1"), rgb("B7C7CD")
local body, cell, hover, line = rgb("151E23"), rgb("29373F"), rgb("40535C"), rgb("41535D")
local accents = {rgb("FF974F"), rgb("69EDCA"), rgb("FFDA5E")}
local plates = {rgb("F2EFE5"), rgb("26343B"), rgb("FFFFFF")}
local accent, plate
local W, H = 720, 608
local page, opened, confirm = 1, false, false
local panel, drag, buttons, words, mx, my
local catalog, provider, regular, bold, api
local function close()
    clearNotice()
    opened, confirm, panel, drag, buttons = false, false, nil, nil, nil
end
local function open()
    if S.GetSpectatingState() then return end
    close()
    opened = true
end
local function toggle()
    if opened then close() else open() end
end
local function visible()
    if not opened or S.IsGUIHidden() or S.GetSpectatingState() then return false end
    if WG.topbar and WG.topbar.showingQuit and WG.topbar.showingQuit() then return false end
    if WG.chat and WG.chat.isInputActive and WG.chat.isInputActive() then return false end
    if WG.options and WG.options.isvisible and WG.options.isvisible() then return false end
    if WG.unitstats and WG.unitstats.isShowing and WG.unitstats.isShowing() then return false end
    return true
end

function widget:Initialize()
    api = {open=open, close=close, toggle=toggle, isOpen=function() return opened end}
    WG.barKoOptions = api
end
function widget:Shutdown()
    close()
    if WG.barKoOptions == api then WG.barKoOptions = nil end
end
function widget:ViewResize()
    regular, bold, panel, buttons, drag = nil, nil, nil, nil, nil
end
function widget:FontsChanged() widget:ViewResize() end
function widget:PlayerChanged(id)
    if not id or not S.GetMyPlayerID or id == S.GetMyPlayerID() then close() end
end
function widget:TextCommand(cmd)
    -- With both widgets installed, Resources owns /baroptions and the HUD button.
    if cmd == "baroptions" or cmd == "barko" then
        toggle()
        return true
    end
end
function widget:KeyPress(key)
    if key == 27 and visible() then
        if confirm then confirm = false else close() end
        return true
    end
end

-- All controls share one coordinate system, including hit tests after a resize.
local function contains(r,x,y)
    return r and x >= r.x and x < r.x+r.w and y >= r.y and y < r.y+r.h
end
local function point(x,y)
    return (x-panel.left)/panel.k, (panel.top-y)/panel.k
end
local function box(x,y,w,h,c,a)
    local k = panel.k
    gl.Color(c[1],c[2],c[3],a or 1)
    gl.Rect(round(panel.left+x*k),round(panel.top-(y+h)*k),
            round(panel.left+(x+w)*k),round(panel.top-y*k))
end
local function text(s,x,y,size,width,c,center,light)
    local f = light and regular or bold
    local px = min(size,width/max(.01,f:GetTextWidth(s))) * panel.k
    words[#words+1] = {s,round(panel.left+x*panel.k),round(panel.top-y*panel.k),px,c,center,f}
end
local function target(key,value,x,y,w,h)
    local b = {key=key,value=value,x=x,y=y,w=w,h=h}
    buttons[#buttons+1] = b
    return contains(b,mx,my)
end
local function button(key,value,s,x,y,w,active,tab)
    local hot = target(key,value,x,y,w,36)
    if tab then
        if active or hot then box(x,y,w,36,hot and hover or cell) end
        if active then box(x,y+34,w,3,accent) end
        text(s,x+w/2,y+18,17,w-12,active and accent or hot and white or muted,true)
    else
        box(x,y,w,36,active and accent or hot and hover or cell)
        if hot then box(x,y+34,w,2,active and white or accent) end
        local color = active and ink or (hot or active==nil) and white or muted
        text(s,x+w/2,y+18,16,w-12,color,true)
    end
end
local function group(s,y)
    text(s,26,y,15,180,accent)
    local x = 40+bold:GetTextWidth(s)*15
    box(x,y,694-x,1,line)
end
local function slider(key,y,value)
    local hot = target(key,nil,215,y,409,36) or drag == key
    local fraction = key=="uiscale" and (value-80)/60 or value/100
    local w = 389*clamp(fraction,0,1)
    box(225,y+15,389,6,line)
    if w > 0 then box(225,y+15,w,6,accent) end
    box(219+w,y+6,12,24,hot and accent or white)
    box(630,y,64,36,hot and hover or cell)
    text(value.."%",662,y+18,16,56,white,true)
end
local function barScale()
    local o = WG.options
    if not (o and o.getOptionValue and o.applyOptionValue) then return end
    local v = o.getOptionValue("uiscale")
    if type(v)=="number" then return round(v*100) end
end
local function row(key,y,cfg,radio)
    local opt, selected = catalog[key], cfg[key]
    if key=="setupHelp" or key=="noRadio" then
        text(key=="setupHelp" and "전술 HUD 설정은 /barui로 열 수 있습니다. HUD는 별도 설치 항목입니다." or "유닛 응답 또는 전술 조언을 설치하면 세부 설정이 표시됩니다.",27,y+18,15,660,muted)
        return
    end
    if (key=="advisor" or key=="report") and not parts.advisor then return end
    if (key=="field" or key=="base" or key=="mode") and not parts.replies then return end
    if key=="distress" then
        text("피격과 치명상",27,y+18,17,175,white)
        local on=radio and radio.getDistress and radio.getDistress()
        button(key,1,"사용",215,y,237,on)
        button(key,2,"끔",456,y,237,on==false)
        return
    elseif demoLabels[key] then
        text(demoLabels[key],27,y+18,16,180,white)
        for i,tag in ipairs({"s","persona","hit","red"}) do
            local label=({"평상시","개성","피격","치명상"})[i]
            listenLabel[key..tag]=demoLabels[key].."  ·  "..label
            button("listen",key..tag,label,215+(i-1)*121,y,116,false)
        end
        return
    elseif key=="samples" then
        for i,k in ipairs({"basedemo","powerdemo","metaldemo"}) do
            if parts.advisor or k=="basedemo" then button("listen",k,listenLabel[k],26+(i-1)*224,y,218,false) end
        end
        return
    elseif key=="demohelp" then
        text("개성 대사",27,y+18,17,175,white)
        local on=radio and radio.getPersonality and radio.getPersonality()
        button("personality",1,"추가 대사 포함",215,y,237,on)
        button("personality",2,"기존 대사만",456,y,237,on==false)
        text("내 PC에서 60초간 프레임과 무전 상태를 확인하려면 채팅에 /barcheck 를 입력하세요.",27,y+54,14,655,muted)
        return
    elseif names[key] then
        text(names[key],27,y+18,17,175,white)
        if radio and radio.getMix then slider(key,y,radio.getMix(key))
        else text("유닛 응답 위젯을 켜 주세요.",216,y+18,16,465,muted) end
        return
    elseif key=="preset" then
        text("음량 구성",27,y+18,17,176,white)
        if radio and radio.getMix then
            for i,p in ipairs(presets) do
                local chosen=true
                for j,k in ipairs(channels) do if p[j]~=radio.getMix(k) then chosen=false end end
                button("preset",i,mixTitles[i],215+(i-1)*161,y,157,chosen)
            end
        end
        return
    elseif key=="audition" then
        local demo={"상황 보고","블리츠","차량 공장"}
        local test={"완공 시간 예측","기동 명령","생산 대기"}
        local tones={rgb("69EDCA"),rgb("FFB66D"),rgb("87C9FF")}
        for i,k in ipairs(channels) do
            local x=26+(i-1)*225
            local ready=(k=="report" and parts.advisor) or (k~="report" and parts.named)
            local hot=ready and target("listen",k,x,y,218,115)
            box(x,y,218,115,hot and hover or cell)
            box(x,y,218,3,tones[i])
            text(names[k],x+14,y+24,15,190,tones[i])
            text(demo[i],x+14,y+55,20,190,white)
            text(test[i],x+14,y+91,14,125,muted,false,true)
            text(ready and "듣기" or "미설치",x+184,y+91,15,50,tones[i],true)
        end
        return
    elseif key=="mode" and radio then
        opt = modeNames
        local mode = radio.getMode()
        if not parts.named and mode=="classic" then mode="on" end
        for n,v in ipairs(modes) do if mode==v then selected=n end end
    elseif key=="advisor" and radio then
        opt, selected = advisorNames, radio.getAdvisor() and 1 or 2
    elseif key=="volume" or key=="uiscale" then
        local scale = key=="uiscale"
        local value
        if scale then value = barScale() elseif radio then value = radio.getVolume() end
        text(scale and "게임 UI 크기" or "응답 음량",27,y+18,17,178,white)
        if value then slider(key,y,value)
        else text(scale and "게임 설정에서 조절하세요." or "유닛 응답 위젯이 꺼져 있습니다.",216,y+18,16,465,muted) end
        return
    end
    if not opt then
        local r = key=="mode" or key=="advisor"
        text(r and "유닛 응답 위젯이 꺼져 있습니다." or "전술 HUD 위젯을 켜 주세요.",27,y+18,16,650,muted)
        return
    end
    text(label[key] or opt[2],27,y+18,17,178,white)
    local width = 484/(#opt-3)
    for index=1,#opt-3 do
        button(key,index,opt[index+3],215+(index-1)*width,y,width-5,index==selected)
    end
end
local function hit(x,y)
    if not buttons then return end
    for _,b in ipairs(buttons) do if contains(b,x,y) then return b end end
end

function widget:DrawScreen()
    if not visible() or not (WG.fonts and WG.fonts.getFont) then panel,drag=nil,nil;return end
    local sw, sh = S.GetViewGeometry()
    if not sw or not sh or sw<1 or sh<1 then panel=nil;return end
    regular = regular or WG.fonts.getFont("fonts/exo2/zz_bar_ko_tactics_medium.ttf",1,.1,1.2)
    bold = bold or WG.fonts.getFont("fonts/exo2/zz_bar_ko_pretendard_semibold.ttf",1,.1,1.2)
    if not (regular and bold) then return end
    local hud, radio = WG.barKoHud, WG.barKoRadio
    if not catalog or provider ~= hud then
        provider, catalog = hud, {}
        if hud then for _,opt in ipairs(hud.options()) do catalog[opt[1]]=opt end end
    end
    local cfg = hud and hud.get() or {}
    local idx = cfg.tint or 1
    plate, accent = plates[idx], accents[idx]
    local k = min(sw/800,sh/670,max(1,min(sw/1440,sh/810)))
    panel = {left=round((sw-W*k)/2),top=round((sh+H*k)/2),k=k}
    mx,my = point(S.GetMouseState())
    words,buttons = {},{}
    box(-6,-7,W+12,H+16,ink,.38)
    box(0,0,W,H,line)
    box(1,1,W-2,H-2,body)
    box(1,1,W-2,65,plate)
    box(0,0,7,66,accent)
    local title = idx==2 and white or ink
    for i,offset in ipairs({8,22,12}) do
        local y=13+i*10
        box(28,y,33,2,title)
        box(28+offset,y-3,6,8,title)
    end
    text(hud and "전술 설정" or "한국어 설정",79,33,26,230,title)
    text("BAR-KO    /    1.24",584,33,15,194,title,true)
    local tabs=hud and {1,2,3,4} or {1}
    if radio then tabs[#tabs+1]=5 end
    if radio and parts.named then tabs[#tabs+1]=6 end
    local validTab=false
    for _,id in ipairs(tabs) do if page==id then validTab=true end end
    if not validTab then page=1 end
    local tw=math.floor(670/#tabs)
    for i,id in ipairs(tabs) do button("tab",id,pages[id][1],25+(i-1)*tw,76,tw-2,page==id,true) end
    local section = pages[page]
    if not hud and page==1 then
        section={"빠른 설정","화면",{"uiscale","setupHelp"},"한국어 음성",radio and {"mode","volume","advisor"} or {"noRadio"}}
    end
    group(section[2],138)
    for i,key in ipairs(section[3]) do
        if key=="palette" then key=(cfg.layout or 4)>=3 and "tint" or "theme" end
        row(key,157+(i-1)*46,cfg,radio)
    end
    group(section[4],358)
    for i,key in ipairs(section[5]) do row(key,377+(i-1)*46,cfg,radio) end
    box(26,519,668,1,line)
    if confirm then
        text("게임 UI 크기를 제외한 모든 BAR-KO 설정을 초기화할까요?",27,540,15,660,accent)
        button("cancel",nil,"취소",26,555,130)
        button("restore",nil,"초기화",565,555,129,true)
    else
        button("reset",nil,"기본값 복원",26,555,130)
        button("close",nil,"완료",565,555,129,true)
        local b = hit(mx,my)
        local hint = tips[drag or b and b.key] or hints[page]
        if page==1 and radio and not drag and not (b and tips[b.key] and b.key~="advisor") then
            if S.GetConfigString("voiceset","")~="ko/barko" then
                hint = "한국어 음성을 들으려면 게임 설정에서 ko/barko 음성팩을 선택하세요."
            elseif radio.getMode()=="off" or radio.getVolume()==0 then
                hint = "지금은 유닛 응답과 전술 조언이 모두 음소거 상태입니다."
            end
        end
        if page==5 or page==6 then
            if note then hint=note
            elseif S.GetConfigString("voiceset","")~="ko/barko" then hint="게임 설정의 알림에서 ko/barko 음성팩을 선택하세요."
            elseif not radio or radio.getMode()=="off" or radio.getVolume()==0 then hint="빠른 설정에서 유닛 응답을 켜고 음량을 확인하세요." end
        end
        text(hint,27,538,15,665,note and accent or muted,false,true)
        text("Esc로 닫기",485,573,15,120,muted,true,true)
    end
    gl.Color(1,1,1,1)
    for _,f in ipairs({regular,bold}) do
        f:Begin()
        for _,v in ipairs(words) do
            if v[7]==f then
                local c=v[5]
                f:SetTextColor(c[1],c[2],c[3],1)
                f:Print(v[1],v[2],v[3],v[4],v[6] and "cvn" or "vn")
            end
        end
        f:End()
        if regular==bold then break end
    end
    gl.Color(1,1,1,1)
end

local function adjust(key,value)
    if names[key] and WG.barKoRadio and WG.barKoRadio.setMix then
        clearNotice()
        WG.barKoRadio.setMix(key,clamp(round(value),0,100))
    elseif key=="volume" and WG.barKoRadio then
        WG.barKoRadio.setVolume(clamp(round(value),0,100))
    elseif key=="uiscale" and barScale() then
        local pct = clamp(round(value),80,140)
        if pct~=barScale() then WG.options.applyOptionValue("uiscale",pct/100) end
    end
end
local function slide(x)
    local n = clamp((point(x,0)-225)/389,0,1)
    adjust(drag,drag=="uiscale" and 80+n*60 or n*100)
end
function widget:IsAbove(x,y)
    if not panel or not visible() then return false end
    local u,v=point(x,y)
    return u>=0 and u<=W and v>=0 and v<=H
end
function widget:MousePress(x,y,buttonID)
    if not widget:IsAbove(x,y) then return false end
    local b=hit(point(x,y))
    if buttonID~=1 or not b then return true end
    local key,n=b.key,b.value
    local hud,radio=WG.barKoHud,WG.barKoRadio
    if key=="close" then close()
    elseif key=="tab" then page=n;confirm=false;buttons=nil;clearNotice()
    elseif key=="reset" then confirm=true;buttons=nil
    elseif key=="cancel" then confirm=false;buttons=nil
    elseif key=="restore" then
        if hud then hud.reset() end
        if radio then radio.setMode("on");radio.setVolume(80);radio.setAdvisor(true);if radio.setPersonality then radio.setPersonality(true) end;if radio.setDistress then radio.setDistress(true) end;if radio.setMix then for _,c in ipairs(channels) do radio.setMix(c,100) end end end
        confirm,buttons=false,nil
    else
        confirm=false
        clearNotice()
        if key=="volume" or key=="uiscale" or names[key] then drag=key;slide(x)
        elseif key=="preset" and radio and radio.setMix then
            for j,k in ipairs(channels) do radio.setMix(k,presets[n][j]) end
        elseif key=="personality" and radio and radio.setPersonality then radio.setPersonality(n==1)
        elseif key=="distress" and radio and radio.setDistress then radio.setDistress(n==1)
        elseif key=="listen" then
            local outcome=radio and radio.audition and radio.audition(n)
            local msg={soon="자원 경고가 임박했습니다. 잠시 뒤 다시 눌러 주세요.",busy="다른 음성이 끝나면 다시 눌러 주세요.", mute="음성이 꺼져 있거나 재생할 수 없는 상태입니다. 음성 설정과 일시 정지를 확인하세요.",
                missing="음성 파일을 찾을 수 없습니다. 설치 상태를 확인하세요.",playing=(names[n] or listenLabel[n] or "무전").."  ·  미리 듣는 중"}
            note,ttl=msg[outcome] or "유닛 응답 위젯을 켜 주세요.",2.6
        elseif key=="mode" then if radio then radio.setMode(modes[n]) end
        elseif key=="advisor" then if radio then radio.setAdvisor(n==1) end
        elseif hud then hud.set(key,n) end
    end
    return true
end
function widget:MouseMove(x)
    if drag and panel and visible() then slide(x) end
end
function widget:MouseRelease() drag=nil end
function widget:MouseWheel(up)
    local x,y=S.GetMouseState()
    if not widget:IsAbove(x,y) then return false end
    local b=hit(point(x,y))
    if b then
        local value
        if names[b.key] and WG.barKoRadio and WG.barKoRadio.getMix then value=WG.barKoRadio.getMix(b.key)
        elseif b.key=="volume" and WG.barKoRadio then value=WG.barKoRadio.getVolume()
        elseif b.key=="uiscale" then value=barScale() end
        if value then adjust(b.key,value+(up and 5 or -5)) end
    end
    return true
end
