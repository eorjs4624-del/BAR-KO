-- BAR-KO 1.18.1, GPL-2.0-or-later. The Chobby exports loader explicitly
-- @installed-components
-- includes this utility RAW_FIRST. Preserve the installed version's methods.
VFS.Include("LuaMenu/widgets/chobby/utilities/stringUtilities.lua", nil, VFS.ZIP)

-- Chobby runs before BAR constructs its Notifications widget. Supply a
-- session default only when there is no saved voice. Leave explicit choices,
-- mute switches and volume levels untouched. Never change the game language.
local function defaultKoreanVoice()
    if not parts.voice or not (Spring.GetConfigString and Spring.SetConfigString and VFS.FileExists) then return end
    if Spring.GetConfigString("voiceset","")~="" then return end
    local root="sounds/voice/ko/barko/"
    if not (VFS.FileExists(root.."GamePaused.wav",VFS.RAW)
        and VFS.FileExists(root.."LowPower.wav",VFS.RAW)) then return end
    Spring.SetConfigString("voiceset","ko/barko",true)
    if Spring.GetConfigString("voiceset","")=="ko/barko" then
        Spring.Echo("[BAR-KO] Default voice for this session: ko/barko")
    end
end
local voiceOK,voiceError=pcall(defaultKoreanVoice)
if not voiceOK then Spring.Echo("[BAR-KO] Voice default unavailable: "..tostring(voiceError)) end

local function loadKorean()
    if not parts.lobby then return end
    local lib = WG and WG.i18n
    if not lib or lib.barKoLoaded then return end
    local path = "LuaMenu/Config/BAR-KO/lobby.json"
    local source = VFS.LoadFile(path, VFS.RAW)
    if not source then return end
    local json = Json or VFS.Include("libs/json.lua", nil, VFS.ZIP)
    local strings = json.decode(source)
    if type(strings) ~= "table" or type(strings.singleplayer) ~= "string" then return end

    -- Preserve future keys and the original fallback dictionary.
    if not lib._loaded then
        lib.loadFile("LuaMenu/widgets/chobby/i18n/chililobby.lua")
        lib._loaded = true
    end
    lib.load({en = strings})
    lib.barKoLoaded = true
    Spring.Echo("[BAR-KO] Lobby language loaded")
end

local ok, err = pcall(loadKorean)
if not ok then Spring.Echo("[BAR-KO] " .. tostring(err)) end

-- Use real Korean faces for both measuring and drawing. The game's default
-- fonts do not have Hangul, so relying on fallback alone gives mixed metrics.
local medium = "exo2/zz_bar_ko_tactics_medium.ttf"
local semibold = "exo2/zz_bar_ko_pretendard_semibold.ttf"
local function typeSetup()
    local c = WG and WG.Chili
    if not (parts.lobby or parts.units or parts.interfaceText or parts.scav or parts.widgets or parts.captions or parts.options or parts.missions or parts.replies or parts.advisor) then return end
    if c and c.barKoFaces then return end
    if VFS.FileExists and (not VFS.FileExists("fonts/"..medium, VFS.RAW)
        or not VFS.FileExists("fonts/"..semibold, VFS.RAW)) then return end
    if gl and gl.AddFallbackFont then pcall(gl.AddFallbackFont, "fonts/"..medium) end
    if Spring.SetConfigString then
        -- Recoil's useOverlay=true does not edit springsettings.cfg.
        pcall(Spring.SetConfigString,"bar_font",medium,true)
        pcall(Spring.SetConfigString,"bar_font2",semibold,true)
    end
    if not (c and c.Font and type(c.Font._LoadFont)=="function") then return end
    local original=c.Font._LoadFont
    local stock = {
        ["poppins-regular.otf"]=true,["poppins-medium.otf"]=true,
        ["poppins-semibold.otf"]=true,["n019003l.pfb"]=true,
        ["freesansbold.otf"]=true,["exo2-semibold.otf"]=true
    }
    c.Font._LoadFont=function(self,...)
        local path=type(self.font)=="string" and self.font or ""
        local face=path:lower():match("([^/]+)$")
        if not stock[face] then return original(self,...) end
        local large=(self.size or 0)>=19 or face=="poppins-medium.otf" or face=="poppins-semibold.otf"
        local priorWeight,priorWidth=self.outlineWeight,self.outlineWidth
        self.font="fonts/"..(large and semibold or medium)
        -- Soften the legacy 6px hover halo without reducing text contrast.
        if self.outline then
            self.outlineWidth=math.min(self.outlineWidth or 2,2)
            self.outlineWeight=math.min(self.outlineWeight or 2,1.7)
        end
        local ok=pcall(original,self,...)
        self.font,self.outlineWeight,self.outlineWidth=path,priorWeight,priorWidth
        if not ok or not self._font then return original(self,...) end
    end
    c.barKoFaces=true
    Spring.Echo("[BAR-KO] Hangul Tactics Medium + Pretendard SemiBold")
end
local facesOK, fontErr=pcall(typeSetup)
if not facesOK then Spring.Echo("[BAR-KO] "..tostring(fontErr)) end

-- The stock string utility truncates by byte count. Avoid returning a
-- partial Korean codepoint when there is only space for part of a syllable.
if parts.lobby and StringUtilities and type(StringUtilities.GetTruncatedString)=="function"
    and not StringUtilities.barKoBoundary then
    local truncate=StringUtilities.GetTruncatedString
    StringUtilities.GetTruncatedString=function(s,font,maxWidth)
        local part=truncate(s,font,maxWidth)
        if type(part)=="string" and type(s)=="string" and #part<#s and s:find("[\234-\237][\128-\191][\128-\191]") then
            local last=#part
            while last>0 do
                local nextByte=s:byte(last+1)
                if not nextByte or nextByte<128 or nextByte>=192 then break end
                last=last-1
            end
            return part:sub(1,last)
        end
        return part
    end
    StringUtilities.barKoBoundary=true
end

-- Fixed English labels in Chobby do not go
-- through i18n. Translate known display strings, never option values, IDs,
-- input boxes, network messages, or the underlying scenario definitions.
local function loadDisplay()
    local c = WG and WG.Chili
    if not c or not WG.i18n or not WG.i18n.barKoLoaded or c.barKoDisplay then return end
    if not (c.Label and c.TextBox and c.SkinHandler and c.Label.UpdateLayout
        and c.TextBox.SetText and c.SkinHandler.LoadSkin) then return end
    local data = VFS.LoadFile("LuaMenu/Config/BAR-KO/display.json", VFS.RAW)
    if not data then return end
    local json = Json or VFS.Include("libs/json.lua", nil, VFS.ZIP)
    local words = json.decode(data)
    if type(words) ~= "table" or type(words["Adv Options"]) ~= "string" then return end
    local news={}
    for k,v in pairs(words) do
        if parts.news and k:sub(1,5)=="news|" then news[k:sub(6)]=v end
    end
    local owners = {
        ["Scenario window"]=true, ["Settings Window"]=true, ["Modoptions Panel"]=true,
        ["Optionpreset Panel"]=true, ["Battle Room Window"]=true, ["Cursor tooltip"]=true,
        ["Maplist Panel"]=true, ["Integer Selector Window"]=true, ["Keys Panel"]=true,
        ["Load Game Menu"]=true, ["Chili lobby"]=true, ["Faction change window"]=true,
        ["Replays window"]=true, ["Color change window"]=true, ["Battle List Window"]=true,
        ["Login Window"]=true, ["Download Window"]=true, ["Community Window"]=true,
        ["Steam Coop Handler"]=true, ["Plugins Window"]=true, ["Team change window"]=true, ["Terraformer Launcher"]=true,
        ["Text Entry Popop Window"]=true, ["Battle Rejoin"]=true, ["Battle Login Rejoin"]=true,
        ["Friend Window"]=true
    }
    local function owner(obj)
        local w = obj._widget
        local info = w and (w.whInfo or w._info)
        return info and info.name
    end
    local function normalize(s)
        return (s:gsub("\255...", ""):gsub("\008", ""):gsub("%s+", " "):gsub("^ ",""):gsub(" $",""))
    end
    -- Chobby 4690 leaves the map and tooltip title fields unnamed. Identify
    -- them before layout changes the positions, then check the owner at use.
    local function widgetLabel(o)
        return (o.x==8 and (o.y==105 or o.y==150)) or (o.x==15 and o.y==8)
    end
    local function identifyLiteral(o,cls)
        if cls==c.Label and widgetLabel(o) then o.barKoHubLabel=true end
        if cls==c.Label then
            if o.x==87 and o.y==5 and o.height==54 then
                o.barKoLiteralArea="Maplist Panel"
            elseif o.x==318 and o.y==12 and o.height==24 then
                o.barKoLiteralArea="Maplist Panel"
                o.barKoPrompt="Hover a map to preview"
            elseif o.y==0 and o.height==64 then
                if o.x==70 then
                    o.barKoLiteralArea="Terraformer Launcher"
                elseif o.x==10 and o.right=="58%" then
                    o.barKoLiteralArea="Terraformer Launcher"
                    o.barKoPrompt="New Map"
                elseif o.x=="42.5%" and o.right=="34%" then
                    o.barKoLiteralArea="Terraformer Launcher"
                    o.barKoPrompt="Blank canvas"
                end
            end
        elseif cls==c.TextBox and o.x==6 and o.y==0 and o.height==20 and o.right==0 then
            -- Only the first line of these tooltips contains a player or
            -- battle title. Later controls with the same x carry UI labels.
            local p=o.parent
            if p and p.height==120 and (p.width==240 or p.width==320)
                and p.children and not p.children[1] then
                o.barKoLiteralArea="Cursor tooltip"
            end
        elseif cls==c.Button and o.name=="btnBattleTitle" and o.x==13 and o.right==180 then
            o.barKoLiteralArea="Battle Room Window"
            o.barKoPrompt="\255\255\000\000Warning: Restart to get correct engine version"
        end
    end
    local names
    local function limits(t)
        if not names then
            local file = VFS.LoadFile("language/en/zz_bar_ko.json",VFS.RAW)
            local ok, units = pcall(function() return json.decode(file).units.names end)
            names = ok and units or {}
        end
        return (t:gsub("%- ([^\n]-) %(([%w_]+)%)%: ([^\n]+)", function(old,id,n)
            return "- "..(names[id] or old).." ("..id..")  "..(n=="Disabled" and "사용 불가" or n)
        end))
    end
    -- Format just the structured fields emitted by BuildPreviewInfoText.
    -- Planet, author, dates and the author's description are literal data.
    local headings = {Size="크기",Players="인원",Teams="팀 수",Type="유형",Terrain="지형",
        Wind="풍속",Tidal="조력",Gravity="중력",Extractor="채굴 반경",Planet="행성",
        Certified="인증",Status="설치",Author="제작자",Created="제작일",Updated="수정일"}
    local metadata = {
        Type={["1v1"]="1 대 1", Team="팀전", FFA="개인전"},
        Terrain={Flat="평지",Hills="언덕",Water="수역",Grassy="초원",Snow="설원",
            Desert="사막",Lava="용암",Jungle="정글",Island="섬",Wsld="황무지",Space="우주",
            Asymmetrical="비대칭", Metal="금속", Air="공중", Shallows="여울", PVE="PvE",
            Asteroid="소행성", Tar="타르", Craters="분화구", Acid="산성", Dam="댐",
            Survival="생존", ["West vs South"]="서쪽 대 남쪽", ["No Metal"]="금속 없음",
            ["Attacker vs Defender asymetrical"]="비대칭 공방전"},
        Certified={Certified="인증됨",Classic="클래식",Unofficial="비공식",["NEW!"]="신규"},
        Status={Downloaded="설치됨",Missing="미설치"}
    }
    local modes={Coop="협동전",Team="팀전",["1v1"]="1 대 1",FFA="개인전",Custom="사용자 지정"}
    local keycaps={Space=true,Home=true,End=true,Return=true,Delete=true,Insert=true,Backspace=true,Tab=true}
    local function mapPreview(raw)
        local split=raw:find("\n\n",1,true) or #raw+1
        local head=raw:sub(1,split-1)
        if not head:find("Status: ",1,true) then return end
        local out={}
        for line in head:gmatch("[^\n]+") do
            local parts={}
            for pair in (line.."   "):gmatch("(.-)   ") do
                local key,value=pair:match("^(%a+): (.*)$")
                if not headings[key] then return end
                local tags=metadata[key]
                if tags then
                    local trimmed=value:gsub("^ +","")
                    value=tags[trimmed] or (trimmed:gsub("[^,]+", function(tag)
                        local lead,term=tag:match("^( *)(.*)$")
                        return lead..(tags[term] or term)
                    end))
                end
                parts[#parts+1]=headings[key].."  "..value
            end
            out[#out+1]=table.concat(parts,"   ")
        end
        return table.concat(out,"\n")..raw:sub(split)
    end
    local function dynamic(s, area)
        if area=="Cursor tooltip" or area=="Battle Room Window" then
            local placed,teams=s:match("^Cannot start: only (%d+) of (%d+) teams have a start box%.$")
            if placed then return "모든 팀의 시작 구역을 지정하세요.  ("..placed.."/"..teams.."팀 완료)" end
        end
        if area=="Login Window" or area=="Chili lobby" then
            local target=s:match("^Cannot reach server: (%S+:%d+)$")
            if target then return "서버에 연결할 수 없습니다.\n"..target end
            local elapsed,approx=s:match("^Waiting in Login Queue for (%d+) seconds %(~(%d+)%)$")
            if elapsed then return "로그인 대기 중  "..elapsed.."초 경과 (약 "..approx.."초 예상)" end
            local domain=s:match("^Did you mean ([%w%.%-]+)%? %(Common typo detected%)$")
            if domain then return "이메일 주소를 확인하세요. 올바른 도메인이 "..domain.."인가요?" end
            local user=s:match("^Sending rename request for: ([%w_%[%]]+)$")
            if user then return "사용자 이름 변경 요청 중  ·  "..user end
            user=s:match("^Disconnected after rename request%. This usually means success; log in as: ([%w_%[%]]+)$")
            if user then return "이름 변경 요청 후 연결이 끊겼습니다. 변경이 완료되었을 수 있습니다.\n다음 이름으로 다시 로그인하세요.  "..user end
            local term=s:match("^Username contains banned word/phrase: (.+)$")
            if term then return "사용자 이름에 사용할 수 없는 표현이 있습니다.  "..term end
            local denied=s:match("^Rename denied: (.+)$")
            if denied then return "사용자 이름 변경 거부  ·  "..(denied=="No reason provided" and "사유 없음" or denied) end
            local reason=s:match("^Registration error: ?(.+)$")
            if reason then return "계정 등록 실패  ·  "..reason end
        end
        if area=="Battle List Window" or area=="Chili lobby" then
            local host,tail=s:match("^Your room (Host%[%a+%d+%]%[%d+%]) has not opened yet%. (.+)$")
            if host then
                local pass=tail:match("^If it opens later, its password is (%S+)%.$")
                if pass then return host.." 방이 아직 열리지 않았습니다.\n방이 열린 뒤 사용할 비밀번호  "..pass end
                if tail=="It may still open later." then
                    return host.." 방이 아직 열리지 않았습니다.\n잠시 후 방 목록을 다시 확인하세요."
                end
            end
        end
        if area=="Battle Room Window" or area=="Chili lobby" then
            local num=s:match("^Restore default start boxes for the current number of teams: %((%d+)%)$")
            if num then return "현재 "..num.."팀에 맞춰 기본 시작 구역을 복원할까요?" end
        end
        local n=s:match("^(%d+) online$") or s:match("^(%d+) players online$")
        if n then return "접속 "..n.."명" end
        local progress,speed=s:match("^Caching (%d+)%% (%d+)MB/s$")
        if progress then return "캐시 준비 "..progress.."%  "..speed.." MB/s" end
        local ai=s:match("^(.+) Options$")
        if ai and (ai:find("AI",1,true) or ai:find("BARb",1,true)) then
            return (words[ai] or ai).." 설정"
        end
        if area=="Cursor tooltip" then
            local map=s:match("^Map: (.+)$")
            if map then return "지도  "..map end
            local people=s:match("^Players: ([%d%/%+ ]+)$")
            if people then return "참가  "..people end
            local specs=s:match("^| Spectators: (%d+)$") or s:match("^Spectators: (%d+)$")
            if specs then return "  ·  관전 "..specs.."명" end
            local avg=s:match("^Avg OpenSkill: ([%d%.%-]+)$")
            if avg then return "평균 실력 점수  "..avg end
            local skill=s:match("^OpenSkill: ([%d%.%-%?]+)$")
            if skill then return "실력 점수  "..skill end
            local rating,uncertainty=s:match("^OpenSkill: ([%d%.%-%?]+) %(σ=([%d%.]+)%)$")
            if rating then return "실력 점수  "..rating.." (σ="..uncertainty..")" end
            local team,count=s:match("^Team (%d+) %((%d+)%)$")
            if team then return team.."팀 ("..count.."명)" end
            count=s:match("^FFA %((%d+)%)$")
            if count then return "개인전 ("..count.."명)" end
            local elapsed=s:match("^Running for ([%d:]+)$")
            if elapsed then return elapsed.." 진행 중" end
            elapsed=s:match("^Last game ended ([%d:]+) ?ago$")
            if elapsed then return "이전 대전 종료  ·  "..elapsed.." 전" end
            local lv=s:match("^Level: (%d+)$")
            if lv then return "레벨 "..lv end
            local author=s:match("^Drag box to move, drag corner to resize Last changed by (.+)$")
            if author then return "영역을 끌어 옮기거나 모서리로 크기를 조절하세요.\n마지막 변경  "..author end
        end
        local reason=s:match("^Unable to join your private battle room: (.+)$")
        if reason then return "비공개 방 입장 실패\n"..(words[reason] or reason) end
        reason=s:match("^Unable to rejoin your private battle room: (.+)$")
        if reason then return "비공개 방 재입장 실패\n"..(words[reason] or reason) end
        reason=s:match("^Unable to join battle: (.+)$")
        if reason then return "대전 입장 실패\n"..(words[reason] or reason) end
        local count = s:match("^Generate Random Game %((%d+)s%)$")
        if count then return "무작위 대전 ("..count.."초)" end
        count = s:match("^Team (%d+)$")
        if count then return count.."팀" end
        local current,total = s:match("^Loading%.%.%. (%d+)/(%d+)$")
        if current then return "불러오는 중… "..current.."/"..total end
        local hide = s:match("^%(HIDDEN%) (.*)$")
        if hide and words[hide] then return "(숨김) "..words[hide] end
        local tab = s:match("^%-%- (.*)$")
        if tab and words[tab] then return words[tab] end
        if area ~= "Scenario window" then return end
        local prefix, title = s:match("^(%d%d%d%. )(.+)$")
        if prefix and words[title] then return prefix..words[title] end
        local level = s:match("^Difficulty: (.+)$")
        if level then return "난이도  "..(words[level] or level) end
        local by = s:match("^Author: (.+)$")
        if by then return "제작  "..by end
        local n = s:match("^(%d+) minutes$")
        if n then return n.."분" end
        n = s:match("^([%d%.]+)K metal$")
        if n then return "금속 "..n.."천" end
        local diff,time,amount = s:match("^Completed On: (.-) Time: (.-) Resources: ([%d%.]+)K metal$")
        if diff then return "완료  "..(words[diff] or diff).."   시간  "..time.."   금속 "..amount.."천" end
    end
    local function translate(obj,raw)
        if type(raw)~="string" or raw=="" or #raw>32000 then return raw end
        local area=owner(obj)
        if obj.name=="lblMapName" or obj.name=="lblTitle" or obj.name=="mapCaption"
            or obj.name=="replayMap" or obj.name=="lblGame" or obj.name=="gameName" or obj.name=="saveDetails"
            or obj.name=="userName" or obj.name=="username" or obj.name=="playerName"
            or obj.editable or obj.password or obj.passwordInput then return raw end
        if obj.barKoLiteralArea and (not area or obj.barKoLiteralArea==area)
            and raw~=obj.barKoPrompt then return raw end
        -- This panel's only selector contains two built-in prompts and
        -- user-authored preset names. Keep names and the stored IDs literal.
        if area=="Optionpreset Panel" and (obj.classname=="combobox" or obj.classname=="combobox_item")
            and raw~="<new>" and raw~="<noPresetSelected>" then return raw end
        if area=="Cursor tooltip" and obj.x==6 and obj.height==20
            and raw:sub(1,6)=="Note: " then return "메모  "..raw:sub(7) end
        if area=="Optionpreset Panel" or area=="Chili lobby" then
            local preset=raw:match('^This will delete preset: "(.-)"%. Are you sure%?$')
            if preset then return "‘"..preset.."’ 프리셋을 삭제하시겠습니까?" end
        end
        if obj.barKoRole=="file" and (not area or area=="Download Window") then return raw end
        if area=="Download Window" then
            if raw=="Name" then return "파일 이름" end
            if raw=="Status" then return "진행 상태" end
        end
        if area=="Steam Coop Handler" or area=="Chili lobby" or not area then
            local content="Waiting on content:\nCancel and retry if unsuccessful"
            if raw:sub(1,#content)==content and (#raw==#content or raw:sub(#content+1,#content+3)=="\n -") then
                return "협동전에 필요한 파일을 받는 중입니다.\n실패하면 취소한 뒤 다시 시도하세요."..raw:sub(#content+1)
            end
        end
        if obj.name=="onlineCountText" or obj.name=="cachingLabel" then
            local v=dynamic(normalize(raw),area)
            if v then return "\255\209\223\236"..v.."\008" end
        end
        -- Only translate the known game report question. Multiple consent choices
        -- and the filename are owned by Chobby, and remain untouched.
        if (not area or area=="Analytics Handler" or area=="Chili lobby") and not obj.editable
            and raw:find("BAR has detected a [",1,true) then
            local message = normalize(raw)
            local kind,path = message:match("^BAR has detected a %[(%w+)%] error during one of your previous games in: • ([^ ]+) Such infologs help us")
            if kind and message:find("Do you agree to upload this infolog?",1,true)
                and message:find("This data will not be made public.",1,true) then
                return "이전 게임에서 ["..kind.."] 오류가 발생했습니다.\n  •  "..path..
                    "\n\n이 로그는 오류의 원인을 찾아 수정하는 데 도움이 됩니다."..
                    "\n\n파일에는 사용자 이름, 시스템 구성, 게임 설치 경로 등이 포함됩니다. 이 정보는 공개되지 않습니다."..
                    "\n\n오류 로그를 BAR 개발팀에 보내시겠습니까?"..
                    "\n\n설정 → 오류 로그 전송 방식에서 언제든 변경할 수 있습니다."
            end
        end
        if area=="Battle status panel" and obj.name=="playersCaption"
            and not obj.editable and not obj.password and not obj.passwordInput then
            local total=raw:match("^Players: ([%d/%+ ]+)$")
            if total then return "참가  "..total end
        end
        if area and not owners[area] then return raw end
        -- Translate the rendered copy only. The original title and text length
        -- are Chobby's read receipts. News can be refreshed after sign-in.
        local newsKey
        if area=="Community Window" or area=="Chili lobby" or area=="Cursor tooltip" or obj.barKoNews then
            if news[raw] then return news[raw] end
            if obj.barKoNews or area=="Community Window" or raw:find("[\r\n\255\008]") then newsKey=normalize(raw) end
            local article=newsKey and news[newsKey]
            if article then return article end
        end
        -- Widget Hub cards and detail title only. The manifest, ID and
        -- search input continue to use the author's original name.
        if area=="Plugins Window" and (obj.barKoHubLabel or widgetLabel(obj)) then
            local localized=words["widget|"..normalize(raw)]
            if localized then return localized end
        end
        if area=="Keys Panel" and keycaps[raw] then return raw end
        if (area=="Chili lobby" or area=="Battle List Window" or not area)
            and obj.name=="runningTimeCaption" then
            local mode,elapsed=raw:match("^(%w+) %- Running for (.+)$")
            if modes[mode] then return modes[mode].."  ·  "..elapsed.." 진행 중" end
            elapsed=raw:match("^Running for (.+)$")
            if elapsed then return elapsed.." 진행 중" end
            return modes[raw] or raw
        end
        if area=="Maplist Panel" and raw:find("Status: ",1,true) then
            local preview=mapPreview(raw)
            if preview then return preview end
        end
        if obj.name=="playersOnMapCaption" then
            local n,map=raw:match("^(%d+) players? on (.+)$")
            if n then return n.."명  ·  "..map end
            return raw
        end
        if obj.selected==true and raw:sub(1,4)=="\255\099\184\255" then
            raw="\255\158\224\255"..raw:sub(5)
        elseif obj.highlighted==true and raw:sub(1,4)=="\255\125\255\000" then
            raw="\255\205\243\255"..raw:sub(5)
        end
        if area=="Chili lobby" and obj.classname=="label" and raw:match("^[%w_]+$")
            and not (raw=="1v1" or raw=="2v2" or raw=="3v3" or raw=="Beginner" or raw=="Easy" or raw=="Hard" or raw=="Medium" or raw=="Expert") then
            return raw
        end
        if raw:find("\nUnit Limits:",1,true) then
            local summary,tail=raw:match("^(.-)\nUnit Limits:(.*)$")
            local ko=summary and words[normalize(summary)]
            if ko then return ko.."\n유닛 제한"..limits(tail) end
        end
        local key = newsKey or normalize(raw)
        local ko = words[key] or dynamic(key,area)
        if area=="Settings Window" and (obj.classname=="combobox" or obj.classname=="combobox_item") then
            if key=="Yes" then ko="표시" elseif key=="No" then ko="숨김" end
        end
        if area=="Scenario window" and key=="Bots" then ko="봇" end
        if not ko then return raw end
        local color = raw:match("^\255...") or ""
        local indent=raw:match("^( +)") or ""
        return color .. indent .. ko .. ((color~="" or raw:sub(-1)=="\008") and "\008" or "")
    end
    local function display(obj,s)
        local success,value = pcall(translate,obj,s)
        if success then return value end
        return s
    end
    -- Selectors use original English captions for comparisons and saved games.
    -- Substitute only for layout or drawing, restoring even on a renderer error.
    local function localized(fn)
        return function(self,...)
            local old=self.caption
            local ko=display(self,old)
            if ko==old then return fn(self,...) end
            self.caption=ko
            local worked,result=pcall(fn,self,...)
            self.caption=old
            if not worked then error(result,0) end
            return result
        end
    end
    -- Chobby 4690 creates the skin before assigning _widget. Identify only the
    -- known control shapes here, then verify the owning widget when drawing.
    -- Progress, queue ordering, callbacks and the archive name remain native.
    local function downloadRole(o,cls)
        if not cls then return end
        if cls==c.Panel and o.x==0 and o.y==0 and o.width=="100%" and o.draggable==false
            and o.resizable==false and type(o.padding)=="table" and o.padding[1]==0 then
            return "row"
        elseif cls==c.Button and o.y==0 and o.height==38 and o.classname=="button_small"
            and (o.caption=="Order" or o.caption=="Name" or o.caption=="Status") then
            return "heading"
        elseif cls==c.Button and o.y==5 and o.right==17 and o.width==165 and o.height==38 then
            return "rescan"
        elseif cls==c.TextBox and o.y==12 and o.right==0 and o.height==20 then
            if o.x==171 then return "file" end
            if o.x==432 then return "status" end
        elseif cls==c.Progressbar or o.classname=="progressbar" then
            if o.x==420 and o.y==2 and o.right==2 then return "progress" end
            if o.x==0 and (o.y==24 or o.y==32) and o.height==30 then return "compact" end
        elseif cls==c.Button and o.y==3 and o.bottom==3 and
            ((o.x==89 and o.width==74) or (o.x==3 and o.width==82)) then
            return o.classname=="negative_button" and "cancel" or "action"
        end
    end
    local mint,ice,amber,rose="\255\096\235\198","\255\216\234\249","\255\255\204\114","\255\255\148\149"
    local statusColors={["Complete"]=mint,["Connecting..."]=ice,Queued=amber,Failed=rose,
        Cancelled=amber,["Require spring-launcher"]=rose}
    local function progressLabel(o)
        local s=normalize(o.caption or "")
        if s=="Download complete." then return 1,mint.."완료" end
        local err=s:match("^Download failed %[(%-?%d+)%]%.$")
        if err then return 0,rose.."다운로드 실패  ["..err.."]" end
        local current,total=s:match("^([%d%.]+)%s*/%s*([%d%.]+) MB$")
        if not total then
            if o.barKoRole=="progress" and s:find("/",1,true) and s:sub(-3)==" MB" then
                return 0,amber.."용량 확인 중"
            end
            return
        end
        local v=tonumber(o.value)
        local amount=tonumber(total)
        if not amount or amount<=0 or amount>=math.huge or not v or v~=v or v<0 or v>=math.huge then
            return 0,amber.."용량 확인 중"
        end
        local fraction=math.min(1,v/100)
        return fraction,mint..math.floor(math.min(v,100)).."%",current.." / "..total.." MB"
    end
    local function fitFile(font,s,width)
        if font:GetTextWidth(s)<=width then return s end
        -- Truncate only the visible copy, at a whole UTF-8 character.
        local suffix="…"
        if font:GetTextWidth(suffix)>width then return "" end
        local lo,hi=0,#s
        while lo<hi do
            local mid=math.floor((lo+hi+1)/2)
            local last=mid
            while last>0 and (s:byte(last+1) or 0)>=128 and s:byte(last+1)<192 do last=last-1 end
            if font:GetTextWidth(s:sub(1,last)..suffix)<=width then lo=mid else hi=last-1 end
        end
        while lo>0 and (s:byte(lo+1) or 0)>=128 and s:byte(lo+1)<192 do lo=lo-1 end
        return s:sub(1,lo)..suffix
    end
    local function drawDownload(o,role)
        local w,h,font=o.width,o.height,o.font
        if not (w and w>=30 and h and h>=10
            and gl and gl.Rect and gl.Color) then return false end
        local function rect(x,y,r,b,c1,c2,c3)
            gl.Color(c1,c2,c3,0.97)
            gl.Rect(x,y,r,b)
        end
        if role=="row" then
            if h~=40 or w<=430 then return false end
            rect(0,0,w,h,.062,.102,.153)
            rect(0,h-1,w,h,.136,.208,.271)
            rect(163,8,164,h-8,.155,.235,.296)
            return true
        end
        if not (font and font.DrawInBox and font.GetTextWidth) then return false end
        local function draw(s,x,width,align,height)
            font:DrawInBox(s.."\008",x,0,width,height or h,align,"center")
        end
        if role=="progress" or role=="compact" then
            local fraction,label,amount=progressLabel(o)
            if not fraction then return false end
            if font:GetTextWidth(label)>w-8 then label=fitFile(font,normalize(label),w-8) end
            rect(0,0,w,h,0.05,0.10,0.16)
            local bar=math.max(2,math.floor(h*.12))
            rect(0,h-bar,w,h,0.16,0.26,0.34)
            if fraction>0 then rect(0,h-bar,w*fraction,h,0.28,0.86,0.72) end
            if amount and font:GetTextWidth(amount)+font:GetTextWidth(label)+30<=w then
                draw(label,9,w-18,"left",h-bar)
                draw(ice..amount,9,w-18,"right",h-bar)
            else
                draw(label,3,w-6,"center",h-bar)
            end
        elseif role=="file" then
            local width=math.min(237,w-6)
            local name=o.text or ""
            if name:find("\255",1,true) then name=normalize(name) end
            if o.barKoName~=name or o.barKoWidth~=width or o.barKoSize~=font.size or o.barKoScale~=font.uiScale then
                o.barKoShort=fitFile(font,name,width)
                o.barKoName,o.barKoWidth,o.barKoSize,o.barKoScale=name,width,font.size,font.uiScale
                if name~=o.barKoShort and not o.tooltip then o.tooltip=name end
            end
            draw(ice..o.barKoShort,0,width,"left",18)
        elseif role=="status" then
            local color=statusColors[o.barKoStatus]
            if not color then return false end
            draw(color..fitFile(font,normalize(o.text or ""),w-8),0,w-8,"left",18)
        else
            local state=o.state or {}
            local lift=state.pressed and -.04 or ((state.hovered or state.focused) and .09 or 0)
            if o.enabled==false or state.disabled then return false end
            if role=="heading" then
                rect(0,0,w-1,h,.085+lift,.157+lift,.217+lift)
                rect(0,h-2,w-1,h,.16,.45,.48)
            elseif role=="cancel" then rect(0,0,w,h,.22+lift,.12+lift,.16+lift)
            else rect(0,0,w,h,.07+lift,.20+lift,.25+lift) end
            local s=display(o,o.caption or "")
            local color=role=="cancel" and rose or (role=="heading" and ice or mint)
            draw(color..fitFile(font,s,w-8),4,w-8,"center")
        end
        return true
    end
    local function downloadSkin(o,cls)
        local role=downloadRole(o,cls)
        if not role then return end
        local draw=o.DrawControl or (cls and cls.DrawControl)
        if type(draw)~="function" then return end
        o.barKoRole=role
        o.DrawControl=function(self,...)
            local area=owner(self)
            if (area=="Download Window" or (role=="compact" and
                (area=="Chili lobby" or area=="Battle Room Window" or area=="Download Handler")))
                and not self.editable and not self.barKoFallback then
                local success,done=pcall(drawDownload,self,role)
                if gl and gl.Color then gl.Color(1,1,1,1) end
                if success and done then return end
                if not success then self.barKoFallback=true end
            end
            return draw(self,...)
        end
    end
    local setText=c.TextBox.SetText
    c.TextBox.SetText=function(self,s,...)
        if self.barKoRole=="status" and owner(self)=="Download Window" and type(s)=="string" then
            self.barKoStatus=normalize(s)
        end
        return setText(self,display(self,s),...)
    end
    c.Label.UpdateLayout=localized(c.Label.UpdateLayout)
    local filterLabels={[" Passworded"]=true,[" Non-friend"]=true,[" Running"]=true,
        [" Out of range"]=true,[" Locked"]=true}
    local skin=c.SkinHandler.LoadSkin
    c.SkinHandler.LoadSkin=function(obj,cls)
        identifyLiteral(obj,cls)
        -- Community Window builds its first TextBoxes before assigning _widget.
        if cls==c.TextBox and obj.right==4 and obj.valign=="top" and obj.objectOverrideFont
            and (obj.x==4 or obj.height==120) and not obj.editable and type(obj.text)=="string" then
            obj.barKoNews=true
            obj.text=display(obj,obj.text)
        end
        -- The native filter bar measures these captions before drawing.
        if cls==c.Checkbox and filterLabels[obj.caption] then
            local ko=words[normalize(obj.caption)]
            if ko then obj.caption="  "..ko end
        elseif cls==c.Label and obj.caption=="Filter out:" then
            obj.caption=words["Filter out:"] or obj.caption
        end
        skin(obj,cls)
        if obj.caption~=nil or (cls and cls.caption~=nil) then
            if type(obj.DrawControl)=="function" then obj.DrawControl=localized(obj.DrawControl) end
        end
        downloadSkin(obj,cls)
        if type(obj.hint)=="string" and words[obj.hint] and not obj.password and not obj.passwordInput then
            local area=owner(obj)
            local h=obj.hint
            if (area and owners[area]) or (not area and (h=="Search..." or h=="Search"
                or h=="Enter a name for your preset" or h=="Player name")) then obj.hint=words[h] end
        end
    end
    c.barKoDisplay=true
    Spring.Echo("[BAR-KO] Korean lobby and settings loaded")
end
local success, reason = pcall(loadDisplay)
if not success then Spring.Echo("[BAR-KO] " .. tostring(reason)) end

-- Recoil caches the cursor by command name. Submitting "" twice in one
-- tick only queues one change. Use a second name for the same normal
-- cursor, then relinquish it on a later tick if it is still ours.
local function installLobbyResume()
    if not WG or WG.barKoResume or not WG.Delay or not Spring.GetMouseState
        or not Spring.GetTimer or not Spring.DiffTimers then return end
    local alias="BAR-KO Lobby Pointer"
    local registered, pending, inside = false, false, false
    local checkedSync=false
    local lastX, lastY, lastTick, active, altDown
    local function poll()
        local root=WG.Chobby and WG.Chobby.interfaceRoot
        local holder=root and root.GetLobbyInterfaceHolder and root.GetLobbyInterfaceHolder()
        if not holder or not holder.visible then
            inside=false
            return 0.35
        end
        local x,y,left,middle,right,outside=Spring.GetMouseState()
        if outside then
            inside=false
            return 0.10
        end
        local now=Spring.GetTimer()
        local alt=Spring.GetModKeyState and Spring.GetModKeyState()
        local moved=x~=lastX or y~=lastY
        local resume=not inside or (altDown and not alt)
            or (lastTick and Spring.DiffTimers(now,lastTick)>1)
            or (moved and active and Spring.DiffTimers(now,active)>2)
        if resume or moved or left or middle or right then active=now end
        inside,lastX,lastY,lastTick,altDown=true,x,y,now,alt
        -- Chobby itself owns VSync, the user's FPS settings and AFK status.
        -- Only bridge short reading pauses in the visible, active lobby.
        local fps=parts.fps and WG.LimitFps
        -- Chobby bcd0f76 multiplies an unset VSyncGame by VSyncFraction
        -- when hiding/exiting the lobby. Mirror BAR's in-game fallback
        -- for this process only, leaving explicit values (including 0) alone.
        if fps and not checkedSync and Spring.GetConfigInt and Spring.SetConfigInt then
            checkedSync=true
            if Spring.GetConfigInt("VSyncGame")==nil then
                Spring.SetConfigInt("VSyncGame",-1,true)
            end
        end
        if fps and fps.ForceRedrawPeriod and Spring.DiffTimers(now,active)<30 then
            fps.ForceRedrawPeriod(0.1)
        end
        if parts.cursor and (resume or pending) and Spring.GetMouseCursor and Spring.SetMouseCursor then
            local name,scale=Spring.GetMouseCursor()
            pending=false
            if name==alias then
                Spring.SetMouseCursor("",scale)
            elseif name=="" and resume and Spring.AssignMouseCursor then
                registered=registered or Spring.AssignMouseCursor(alias,"cursornormal",true,true)
                if registered then
                    Spring.SetMouseCursor(alias,scale)
                    pending=true
                end
            end
        end
        return 0.10
    end
    local function tick()
        local ok,delay=pcall(poll)
        if ok then WG.Delay(tick,delay)
        else Spring.Echo("[BAR-KO] Lobby resume disabled: "..tostring(delay)) end
    end
    WG.barKoResume=true
    WG.Delay(tick,0.1)
end
if parts.fps or parts.cursor then installLobbyResume() end
