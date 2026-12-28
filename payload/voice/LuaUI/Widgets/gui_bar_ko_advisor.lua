-- SPDX-License-Identifier: GPL-2.0-or-later
-- Local estimates only. This widget neither issues orders nor queries enemy lists.
function widget:GetInfo()
    return {name="BAR-KO Advisor", desc="자원 고갈, 건설 시간, 방어막과 폭격기 안내",
        author="BAR-KO",license="GPL v2 or later",layer=30009,enabled=true}
end
local S = Spring
local read = BAR and BAR.Utilities and BAR.Utilities.GetTeamRealResources or S.GetTeamResources
local floor, max = math.floor, math.max
local clock, checkAt, nextTip, finished = 0,0,0,false
local last, stats, build, shield, team = {},{}
local live, sighting, deferred
-- Preserve updated captions without repeating identical advice every 48 s.
local voiced={}
local function speak(radio,code)
    if (code:match("^Power") or code:match("^Metal")) and voiced[code] and clock-voiced[code]<120 then return end
    local ok,status=radio.announce(code)
    if ok then voiced[code]=clock end
    return ok,status
end
local prefix="전술 AI  ·  "
local function clearTip()
    if live and WG.barKoForecast then WG.barKoForecast(nil) end
    live=nil
end
local function active()
    local radio = WG.barKoRadio
    if finished or not radio or not radio.getAdvisor() or S.IsReplay() or S.GetSpectatingState()
       or S.IsGUIHidden() or S.GetGameFrame()<=60 then return end
    local _,_,paused=S.GetGameState()
    if paused or (WG.barKoMissionVoiceUntil and S.GetGameSeconds()<WG.barKoMissionVoiceUntil) then return end
    if WG.barKoOptions and WG.barKoOptions.isOpen() then return end
    return radio
end
local function show(code, text, key, delay, urgent)
    local radio=active()
    if not radio or (not urgent and clock<nextTip) or (last[key] and clock-last[key]<delay) then return end
    local alerts=WG.notifications
    if not alerts then return end
    local shown=WG.messages and WG.messages.addMessage and (not alerts.getMessages or alerts.getMessages())
    local spoken,status
    if code~="Bomber" then spoken,status=speak(radio,code) end
    local queued=status=="busy" and (key=="metal" or key=="energy") and not code:match("^Build")
    if queued then deferred={kind=key,expiry=clock+6} end
    if code=="Bomber" then
        -- Give BAR's first-contact notifications the next audio slot.
        sighting={after=clock+1.3,untilTime=clock+7}
        radio.reserve(1.2)
        spoken=true
    end
    if shown then
        clearTip()
        if WG.barKoForecast and (key=="metal" or key=="energy") and code:sub(1,5)~="Build" then
            live={kind=key,untilTime=clock+9.5}
            WG.barKoForecast(prefix..text,true)
        else WG.messages.addMessage(prefix..text) end
    end
    if shown or spoken or queued then
        last[key]=clock
        nextTip=clock+12
        return true
    end
end

function widget:UnitEnteredLos(id,owner)
    if not owner or owner==S.GetGaiaTeamID() or S.AreTeamsAllied(owner,S.GetLocalTeamID())
       or not active() or (last.air and clock-last.air<50) then return end
    local d=UnitDefs[S.GetUnitDefID(id)]
    if not d or not d.canFly then return end
    for _,slot in ipairs(d.weapons or {}) do
        local w=WeaponDefs[slot.weaponDef]
        if w and w.type=="AircraftBomb" then
            -- BAR may also announce general air activity at first contact.
            show("Bomber","적 폭격기 포착  ·  대공망의 빈틈을 확인하세요.","air",50,true)
            return
        end
    end
end
local function resource(kind)
    local bank, cap, pull, income, cost, _, sent, received = read(team,kind)
    if not (bank and cap and cap>0 and cost and income) then stats[kind]=nil;return end
    -- Match the top bar. Unfilled demand is not actual expenditure.
    local net=cost-income
    local t=stats[kind] or {}
    stats[kind]=t
    -- Sample once a second. Do not call a change from zero a sudden spike.
    local epsilon=kind=="energy" and 10 or 1
    if t.income and t.income-income>=max(epsilon,t.income*.25) then
        t.drop,t.dropAt=t.income,clock
    end
    if t.cost and t.cost>epsilon and cost-t.cost>=max(epsilon,t.cost*.35) then
        t.spike,t.spikeAt=t.cost,clock
    end
    if t.drop and (clock-t.dropAt>8 or income>t.drop*.80) then t.drop=nil end
    if t.spike and (clock-t.spikeAt>8 or cost<t.spike*1.25) then t.spike=nil end
    t.cost,t.income=cost,income
    t.loss=net
    t.time=net>0 and max(0,bank/net) or math.huge
    t.low=bank<cap*0.04 and (pull or cost)>income+(received or 0)
    t.starved=t.low and ((t.starved or 0)+1) or 0
    t.age=(t.time<=16 and t.time>=3 and not t.low) and ((t.age or 0)+1) or 0
    return t
end
-- Inspect only our own economy during an actionable deficit. A bounded
-- sample needs to explain a share of TOTAL expense, not just the sample.
local labels={
    Factory="생산 라인", Builders="건설 유닛", Conversion="금속 변환기",
    Shield="방어막", Cloak="은폐 중인 유닛"
}
local advice={
    PowerFactory="생산을 잠시 멈추세요.",MetalFactory="생산량을 줄이세요.",
    PowerBuilders="공사를 나눠 진행하세요.",MetalBuilders="급한 공사부터 마치세요.",
    PowerConversion="변환량을 줄이세요.",PowerShield="발전량을 늘리세요.",
    PowerCloak="은폐 유지 비용을 확인하세요."
}
-- Share one roster per tick. Only one resource warning can own the audio slot.
-- Never retain unit information across sample ticks or player/team changes.
local cacheAt,cacheTeam,roster
local function consumer(kind,t)
    if t.cost<=0 or not S.GetTeamUnits or not S.GetUnitResources then return end
    if t.scanned==clock then return t.group,t.share end
    t.scanned,t.group,t.share=clock,nil,nil
    if cacheAt~=clock or cacheTeam~=team then
        cacheAt,cacheTeam,roster=clock,team,S.GetTeamUnits(team)
    end
    local units=roster
    if not units or #units==0 then return end
    local count=math.min(#units,160)
    local start=t.start or 0
    local total={}
    for n=0,count-1 do
        local id=units[1+(start+n)%#units]
        local d=UnitDefs[S.GetUnitDefID(id)]
        if d then
            local _,mu,_,eu=S.GetUnitResources(id)
            local use=kind=="energy" and (eu or 0) or (mu or 0)
            if use>0 then
                local cat
                local target=not d.isFactory and d.isBuilder and S.GetUnitIsBuilding(id)
                if d.isFactory then cat="Factory"
                elseif target then
                    local product=UnitDefs[S.GetUnitDefID(target)]
                    -- A constructor helping a factory spends resources on the mobile product.
                    cat=(product and (product.canFly or (product.speed or 0)>0)) and "Factory" or "Builders"
                elseif kind=="energy" then
                    local cp=d.customParams
                    if cp and (tonumber(cp.energyconv_capacity) or 0)>0 then cat="Conversion"
                    elseif S.GetUnitIsCloaked and S.GetUnitIsCloaked(id) then cat="Cloak"
                    elseif d.weapons and S.GetUnitShieldState then
                        for _,slot in ipairs(d.weapons) do
                            local w=WeaponDefs[slot.weaponDef]
                            if w and (w.shieldPowerRegenEnergy or 0)>0 then
                                local on,q=S.GetUnitShieldState(id)
                                if on and q and q<(w.shieldPower or 0) then
                                    use=math.min(use,w.shieldPowerRegenEnergy)
                                    cat="Shield"
                                end
                                break
                            end
                        end
                    end
                end
                if cat then total[cat]=(total[cat] or 0)+use end
            end
        end
    end
    t.start=(start+count)%#units
    local best=0
    for _,cat in ipairs({"Factory","Builders","Conversion","Shield","Cloak"}) do
        local n=total[cat] or 0
        if n>best and n>=t.cost*.4 and n<=t.cost*1.05 then best,t.group=n,cat end
    end
    if t.group then t.share=math.min(100,floor(best/t.cost*100+.5)) end
    return t.group,t.share
end
local function estimate(kind,t)
    local power=kind=="energy"
    local base=power and "Power" or "Metal"
    local label=power and "전력" or "금속"
    local sec=math.ceil(t.time)
    local desc=t.low and label.." 부족  ·  수요를 감당할 수 없습니다" or
        ("%s 초당 %.1f 부족  ·  약 %d초 후 고갈 예상"):format(label,t.loss,sec)
    local code=base
    local tip=power and "발전소를 늘리거나 생산을 잠시 줄이세요." or "주변 잔해를 회수하거나 채굴기를 늘리세요."
    local category,share=consumer(kind,t)
    if t.drop then
        code=base.."Drop"
        tip=power and "발전량 감소  ·  발전 시설을 확인하세요." or "금속 수입 감소  ·  채굴기를 확인하세요."
    elseif category then
        code=base..category
        tip=("%s 소비 비중 약 %d%%  ·  %s"):format(labels[category],share,advice[code])
    elseif t.spike then
        code=base.."Drain"
        tip=power and "전력 소모 급증  ·  가동 중인 시설을 확인하세요." or "금속 소모 급증  ·  주변 잔해를 회수하세요."
    elseif t.low then code=base.."Low"
    elseif power and sec>=9 and sec<=11 then code="Power10"
    elseif power and sec>=14 and sec<=16 then code="Power15" end
    return code,desc.."\n"..tip
end
local function needed(t)
    return t and (t.age>=2 or t.starved>=3)
end
local function warning(kind,t)
    if not needed(t) or clock<nextTip or (last[kind] and clock-last[kind]<48) then return end
    local code,text=estimate(kind,t)
    return show(code,text,kind,48)
end
local function inspectShield(id,d,e)
    for _,slot in ipairs(d.weapons or {}) do
        local w=WeaponDefs[slot.weaponDef]
        if w and w.shieldPower and w.shieldPower>0 then
            local on,charge=S.GetUnitShieldState(id)
            if on and charge and charge<=w.shieldPower*0.35 then
                local stalled=shield and shield.id==id and charge<=shield.charge and e and e.low and (w.shieldPowerRegenEnergy or 0)>0
                local msg=("방어막 %d%%  ·  "):format(floor(charge*100/w.shieldPower+0.5))
                if stalled then
                    show("ShieldPower",msg.."전력 부족 상태입니다. 충전 전력을 확보하세요.","shield",35)
                elseif shield and shield.id==id then
                    show("Shield",msg.."충전될 때까지 집중 포화를 피하세요.","shield",35)
                end
                shield={id=id,charge=charge}
                return
            end
        end
    end
    shield=nil
end
local function construction(id,d,now,e,m)
    local target=d.isBuilder and S.GetUnitIsBuilding(id)
    if not target or S.GetUnitTeam(target)~=team then build=nil;return end
    local _,_,_,_,progress=S.GetUnitHealth(target)
    local td=UnitDefs[S.GetUnitDefID(target)]
    if not progress or progress>=1 or not td or not (td.isBuilding or (td.speed==0 and not td.canFly)) then build=nil;return end
    if not build or build.target~=target or progress<build.progress then
        build={target=target,time=now,progress=progress};return
    end
    if build.done or now-build.time<3 or clock<nextTip then return end
    local elapsed,delta=now-build.time,progress-build.progress
    build.time,build.progress=now,progress
    if e and e.low and (td.energyCost or 0)>0 then
        build.done=show("BuildPower","건설 중 전력 부족  ·  다른 공사를 잠시 멈춰 보세요.","energy",48)
    elseif m and m.low and (td.metalCost or 0)>0 then
        build.done=show("BuildMetal","건설 중 금속 부족  ·  채굴기를 늘리거나 잔해를 회수하세요.","metal",48)
    elseif delta>0 then
        local eta=floor((1-progress)*elapsed/delta+0.5)
        if eta<25 or eta>1800 then return end
        local code=eta<=34 and "Build30" or eta>=53 and eta<=67 and "Build60"
            or eta>=108 and eta<=132 and "Build120" or "BuildSlow"
        local remain=eta<60 and (eta.."초") or ("%d분 %02d초"):format(floor(eta/60),eta%60)
        build.done=show(code,"현재 진척 속도 기준  ·  완공까지 약 "..remain,"construction",55)
    end
end
function widget:Update(dt)
    clock=clock+dt
    if clock<checkAt then return end
    checkAt=clock+1
    cacheAt,cacheTeam,roster=nil,nil,nil
    local radio=active()
    if not radio then clearTip();deferred=nil;build,shield,stats,sighting=nil,nil,{},nil;return end
    if sighting and clock>=sighting.after then
        if clock>sighting.untilTime or radio.announce("Bomber") then sighting=nil end
    end
    local current=S.GetLocalTeamID()
    if team~=current then
        clearTip()
        voiced={}
        team,stats,last,build,shield,deferred,nextTip=current,{},{},nil,nil,nil,0
    end
    local e,m=resource("energy"),resource("metal")
    if deferred then
        local t=stats[deferred.kind]
        if clock>deferred.expiry or not needed(t) then deferred=nil
        elseif not sighting then
            local code=estimate(deferred.kind,t)
            local played,why=speak(radio,code)
            if played or why~="busy" then deferred=nil end
        end
    end
    if live then
        local t=stats[live.kind]
        if not t or (not t.low and (t.time<=0 or t.time>30)) or clock>=live.untilTime or not WG.barKoForecast then
            clearTip()
        else
            local _,text=estimate(live.kind,t)
            WG.barKoForecast(prefix..text,false)
        end
    end
    local sel=(not S.GetSelectedUnitsCount or S.GetSelectedUnitsCount()==1) and S.GetSelectedUnits()
    local id=sel and #sel==1 and sel[1]
    if id and S.GetUnitTeam(id)==team then
        local d=UnitDefs[S.GetUnitDefID(id)]
        if d then
            inspectShield(id,d,e)
            construction(id,d,S.GetGameSeconds(),e,m)
        end
    else build,shield=nil,nil end
    if not warning("energy",e) then warning("metal",m) end
end
function widget:GameOver() finished=true;clearTip() end
function widget:Shutdown() clearTip() end
