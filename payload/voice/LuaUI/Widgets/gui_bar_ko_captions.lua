-- SPDX-License-Identifier: GPL-2.0-or-later
-- A local renderer for Korean messages sent to BAR's shared message interface.
-- English and other messages are delegated to the existing renderer unchanged.
function widget:GetInfo()
    return {
        name = "BAR-KO Captions", desc = "글자 단위로 줄을 맞추는 한국어 전술 자막",
        author = "BAR-KO", license = "GNU GPL, v2 or later", layer = 30008, enabled = true,
    }
end

local S, floor, min, max = Spring, math.floor, math.min, math.max
local items, clock, refresh, font, width, height, px, limit = {}, 0, 0
local service, adapter, previous, stopped
local function layout()
    if not (WG.fonts and WG.fonts.getFont) then return false end
    local w, h = S.GetViewGeometry()
    if not w or w < 1 or not h or h < 1 then return false end
    width, height = w, h
    local scale = min(w / 1280, h / 720)
    px = max(12, floor(15 * scale * min(1.25, max(0.85, S.GetConfigFloat("ui_scale", 1))) + 0.5))
    limit = min(w * 0.37, 35 * px)
    font = WG.fonts.getFont()
    return font ~= nil
end

-- Consume complete scalar values only. Strip Spring RGB switches before measuring
-- a plain white subtitle, so none of their three binary payload bytes reach a font.
local function clean(text)
    text = text:gsub("\255...", ""):gsub("\255.*$", ""):gsub("\008", "")
    local chars, korean, start = {}, false, 1
    while start <= #text do
        local b, c = text:byte(start, start + 1)
        local n = b < 128 and 1 or b >= 194 and b <= 223 and 2 or b >= 224 and b <= 239 and 3
            or b >= 240 and b <= 244 and 4 or 0
        if n == 0 or start + n - 1 > #text then return end
        for i = 1, n - 1 do
            local cont = text:byte(start + i)
            if cont < 128 or cont > 191 then return end
        end
        if (b == 224 and c < 160) or (b == 237 and c > 159) or (b == 240 and c < 144)
            or (b == 244 and c > 143) then return end
        if (b == 234 and c >= 176) or b == 235 or b == 236 or (b == 237 and c <= 158)
            or (b == 225 and c >= 132 and c <= 135) or (b == 227 and (c == 132 or c == 133)) then
            korean = true
        end
        chars[#chars + 1] = text:sub(start, start + n - 1)
        start = start + n
    end
    if korean then return table.concat(chars) end
end

local function wrap(text)
    local rows, widest = {}, 0
    local function length(line) return font:GetTextWidth(line) * px end
    local function push(line)
        if line == "" then return end
        rows[#rows + 1] = line
        widest = max(widest, length(line))
    end
    for block in text:gmatch("[^\r\n]+") do
        local line = ""
        for word in block:gmatch("%S+") do
            local test = line == "" and word or (line .. " " .. word)
            if length(test) <= limit then
                line = test
            else
                push(line)
                line = ""
                -- An exceptionally long word must also wrap at a UTF-8 boundary.
                for ch in word:gmatch("[%z\1-\127\194-\244][\128-\191]*") do
                    if length(line .. ch) > limit then push(line); line = "" end
                    line = line .. ch
                end
            end
        end
        push(line)
    end
    return rows, math.ceil(widest)
end

local function add(text)
    if type(text) ~= "string" or #text > 4096 then return false end
    local plain = clean(text)
    if not plain or (not font and not layout()) then return false end
    local last = items[#items]
    if last and last.text == plain and clock - last.at < 0.75 then return true end
    local rows, w = wrap(plain)
    if #rows == 0 or #rows > 5 then return false end
    local ttl = min(15, 6 + #rows * 1.7)
    items[#items + 1] = {text = plain, rows = rows, w = w, at = clock, finish = clock + ttl}
    if #items > 3 then table.remove(items, 1) end
    return true
end

-- Change a forecast in place. Do not restart the spoken cue or extend its TTL.
local function forecast(text, start)
    local row
    for i=#items,1,-1 do
        if items[i].forecast then
            if start or not text then table.remove(items,i) else row=items[i] end
            break
        end
    end
    if not text then return end
    if start then
        if add(text) and #items>0 then items[#items].forecast=true end
    elseif row and row.text~=text and font then
        local plain=clean(text)
        if not plain then return end
        row.text=plain
        row.rows,row.w=wrap(plain)
    end
end

local function detach()
    if service and service.addMessage == adapter then service.addMessage = previous end
    service, adapter, previous = nil, nil, nil
end
local function connect()
    if service == WG.messages then return end
    detach()
    local api = WG.messages
    if not api or type(api.addMessage) ~= "function" then return end
    local pass = api.addMessage
    local function deliver(text, ...)
        if not stopped and api == service then
            -- The stock notifier delivers captions just after starting the WAV.
            local radio = WG.barKoRadio
            local voice = WG.notifications
            if not (type(text)=="string" and text:find("전술 AI  ·  ",1,true)==1) and radio and radio.reserve and voice and voice.getSpoken and voice.getSpoken() then
                if radio.caption then radio.caption() else radio.reserve(3.6) end
            end
            local ok, shown = pcall(add, text)
            if ok and shown then return end
        end
        return pass(text, ...)
    end
    service, previous, adapter = api, pass, deliver
    api.addMessage = deliver
end
-- Include the full caption stack, even when the HUD draws before this widget.
local function captionBounds()
    if #items==0 or not font then return end
    local center=floor(width*.51)
    local dock=WG.buildmenu and WG.buildmenu.getBottomPosition and WG.buildmenu.getBottomPosition()
    local low=floor(height*(dock and .245 or .205))
    local y,edge=low,0
    for i=#items,1,-1 do
        local row=items[i]
        local h=#row.rows*math.ceil(1.4*px)+floor(.66*px)
        if y+h>height*.47 then break end
        edge=max(edge,math.ceil(max(4.7*px,row.w*.5+px)))
        y=y+h+math.ceil(px*.27)
    end
    if edge>0 then return center-edge,low,center+edge,y end
end
function widget:Initialize()
    WG.barKoCaptionBounds=captionBounds
    WG.barKoForecast=forecast
    stopped = false
    connect()
end
function widget:Shutdown()
    if WG.barKoCaptionBounds==captionBounds then WG.barKoCaptionBounds=nil end
    if WG.barKoForecast==forecast then WG.barKoForecast=nil end
    stopped = true
    detach()
    items, font = {}, nil
end
function widget:ViewResize() font = nil end
function widget:FontsChanged() font = nil end
function widget:Update(dt)
    clock = clock + dt
    if clock >= refresh then
        refresh = clock + 0.5
        connect()
        if font and WG.fonts and WG.fonts.getFont and WG.fonts.getFont() ~= font then font = nil end
    end
    for i = #items, 1, -1 do
        if items[i].finish <= clock then table.remove(items, i) end
    end
end
function widget:DrawScreen()
    if #items == 0 or S.IsGUIHidden() then return end
    if WG.scavengerinfo and WG.scavengerinfo.isvisible and WG.scavengerinfo.isvisible() then return end
    if WG.missioninfo and WG.missioninfo.isvisible and WG.missioninfo.isvisible() then return end
    if not font then
        if not layout() then return end
        for _, row in ipairs(items) do row.rows, row.w = wrap(row.text) end
    end
    local center = floor(width * 0.51)
    local bottom = WG.buildmenu and WG.buildmenu.getBottomPosition and WG.buildmenu.getBottomPosition()
    local y = floor(height * (bottom and 0.245 or 0.205))
    local step = math.ceil(1.4 * px)
    for i = #items, 1, -1 do
        local row = items[i]
        local alpha = min(1, (row.finish - clock) / 0.5) * (i == #items and 1 or 0.82)
        local edge = math.ceil(max(4.7 * px, row.w * 0.5 + px))
        local h = #row.rows * step + floor(0.66 * px)
        if y + h > height * 0.47 then break end
        gl.Color(0.025, 0.053, 0.084, 0.88 * alpha)
        gl.Rect(center - edge, y, center + edge, y + h)
        gl.Color(0.28, 0.92, 0.80, alpha)
        gl.Rect(center - edge, y, center - edge + max(2, floor(px * 0.18)), y + h)
        gl.Color(1, 1, 1, 1)
        font:Begin()
        font:SetTextColor(0.96, 0.99, 1, alpha)
        for j, line in ipairs(row.rows) do
            font:Print(line, center, y + h - floor(0.24 * px + (j - 0.5) * step), px, "cvn")
        end
        font:End()
        y = y + h + math.ceil(px * 0.27)
    end
    gl.Color(1, 1, 1, 1)
end
