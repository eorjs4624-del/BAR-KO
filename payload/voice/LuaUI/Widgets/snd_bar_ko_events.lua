-- SPDX-License-Identifier: GPL-2.0-or-later
-- Listen to the local events already delivered by BAR. Never issue orders or force playback.
function widget:GetInfo()
    return {
        name = "BAR-KO Alerts", desc = "고급 레이더 손실, 샤프슈터와 기함 감지 알림",
        author = "BAR-KO", license = "GNU GPL, v2 or later", layer = 7, enabled = true,
    }
end

local S = Spring
local active, seen, watches = true, {}, {}
local lastShip, owner = {}, S.GetLocalTeamID()
local namedDelay = 180 * (Game.gameSpeed or 30)
local gaia = S.GetGaiaTeamID()
local sniper = "UnitDetected/SharpshooterDetected"
local flagship = "UnitDetected/FlagshipDetected"
local function watch(name, event, specific)
    local row = { event = event, specific = specific }
    for _, suffix in ipairs({"", "_scav"}) do
        local def = UnitDefNames[name .. suffix]
        if def then watches[def.id] = row end
    end
end

watch("armsnipe", sniper)
-- These are the two flying flagships. BAR has no separate named alerts for them.
watch("armfepocht4", flagship)
watch("corfblackhyt4", flagship)
-- Keep the first named call. BAR applies a 180-second stacked delay to each
-- hull type, so a *different* ship of that type can use the general alert.
watch("armepoch", flagship, "UnitDetected/EpochDetected")
watch("corblackhy", flagship, "UnitDetected/BlackHydraDetected")
watch("leganavyflagship", flagship, "UnitDetected/NeptuneDetected")

local function notifications()
    local n = WG.notifications
    if not active or not n or not n.addEvent or S.IsReplay() or S.GetSpectatingState()
        or S.GetConfigString("voiceset", "") ~= "ko/barko" then return end
    if (n.getSpoken and n.getSpoken()) or (n.getMessages and n.getMessages()) then return n end
end

function widget:NotificationEvent(message)
    if type(message) ~= "string" then return end
    local player = message:match("^AdvRadarLost (%d+)$")
    if not player or tonumber(player) ~= S.GetLocalPlayerID() or S.GetGameFrame() < 60 then return end
    local n = notifications()
    -- A future native alias must not lead to a second event.
    if n and not n.getNotificationAdvRadarLost then n.addEvent("AdvancedRadarLost") end
end

function widget:UnitEnteredLos(unitID, team)
    if not active or not team or team == gaia or S.GetGameFrame() <= 20 then return end
    local def = S.GetUnitDefID(unitID)
    local watchDef = watches[def]
    if not watchDef or seen[unitID] == def or S.AreTeamsAllied(team, S.GetLocalTeamID()) then return end
    local n = notifications()
    if not n then return end
    seen[unitID] = def
    if watchDef.specific then
        local enabled = n["getNotification" .. watchDef.specific]
        local frame = S.GetGameFrame()
        local last = lastShip[watchDef.specific]
        if enabled and enabled() then
            lastShip[watchDef.specific] = frame
            if not last or frame - last >= namedDelay then return end
        end
    end
    -- Use BAR's own queue: it enforces individual switches, rate limits and priority.
    n.addEvent(watchDef.event)
end

function widget:UnitDestroyed(id) seen[id] = nil end
function widget:UnitGiven(id) seen[id] = nil end
function widget:UnitTaken(id) seen[id] = nil end
function widget:PlayerChanged(id)
    if id == S.GetLocalPlayerID() and owner ~= S.GetLocalTeamID() then
        seen, lastShip, owner = {}, {}, S.GetLocalTeamID()
    end
end
function widget:GameOver() active, seen = false, {} end
