local periods = {
    { id = "today", label = "Today" },
    { id = "week", label = "Week" },
    { id = "month", label = "Month" },
    { id = "year", label = "Year" },
}

local selectedPeriod = "today"
local entries = {}
local iconPaths = {}
local isLoading = false
local errorMessage = nil
local lastActiveSignature = nil

local function formatDuration(seconds)
    if seconds > 0 and seconds < 0.5 then
        return "<1s"
    end
    seconds = math.floor((seconds or 0) + 0.5)
    local hours = math.floor(seconds / 3600)
    local minutes = math.floor((seconds % 3600) / 60)
    local remainingSeconds = seconds % 60

    if hours > 0 then
        return string.format("%dh %dm", hours, minutes)
    end
    if minutes > 0 then
        return string.format("%dm %ds", minutes, remainingSeconds)
    end
    return string.format("%ds", remainingSeconds)
end

local function durationAt(item, nowMs)
    local seconds = tonumber(item.duration_seconds) or 0
    local activeSince = tonumber(item.active_period_since_unix_ms)
    local snapshot = tonumber(item.snapshot_unix_ms)
    if activeSince and snapshot then
        local activeAtSnapshot = math.max(0, (snapshot - activeSince) / 1000)
        local closedTime = math.max(0, seconds - activeAtSnapshot)
        seconds = closedTime + math.max(0, (nowMs - activeSince) / 1000)
    end
    return seconds
end

local function signatureFromEntries(items)
    for _, item in ipairs(items) do
        local startedAt = tonumber(item.active_since_unix_ms)
        if startedAt then
            return item.class .. ":" .. tostring(startedAt)
        end
    end
    return nil
end

local function readActiveSignature()
    local runtimeDir = noctalia.getenv("XDG_RUNTIME_DIR")
    if not runtimeDir or runtimeDir == "" then
        return nil
    end

    local contents = noctalia.readFile(runtimeDir .. "/ttracker/active.json")
    if not contents then
        return nil
    end
    local ok, status = pcall(function()
        return noctalia.json.decode(contents)
    end)
    if not ok or type(status) ~= "table" or not status.class or not status.start_unix_ms then
        return nil
    end
    return status.class .. ":" .. tostring(status.start_unix_ms)
end

local function render()
    local nowMs = noctalia.nowMs()
    local displayEntries = {}
    local totalSeconds = 0
    for _, item in ipairs(entries) do
        local seconds = durationAt(item, nowMs)
        if item.active_since_unix_ms or math.floor(seconds + 0.5) > 0 then
            table.insert(displayEntries, item)
            totalSeconds += seconds
        end
    end

    local periodButtons = {}
    for _, period in ipairs(periods) do
        local periodId = period.id
        table.insert(periodButtons, ui.button({
            key = periodId,
            text = period.label,
            variant = if selectedPeriod == periodId then "primary" else "ghost",
            onClick = function()
                if selectedPeriod ~= periodId then
                    loadStats(periodId)
                end
            end,
        }))
    end

    local content = {
        ui.row({ align = "center", gap = 8 }, {
            ui.label({
                text = "ttracker",
                fontSize = 17,
                fontWeight = "bold",
                color = "on_surface",
                flexGrow = 1,
            }),
            ui.button({
                glyph = "refresh",
                variant = "ghost",
                tooltip = "Refresh",
                enabled = not isLoading,
                onClick = function() loadStats(selectedPeriod) end,
            }),
        }),
        ui.row({ gap = 4 }, periodButtons),
        ui.row({ align = "center" }, {
            ui.label({
                text = if isLoading then "Loading..." else "Total",
                color = "on_surface_variant",
                flexGrow = 1,
            }),
            ui.label({
                    text = formatDuration(totalSeconds),
                fontWeight = "bold",
                color = "primary",
            }),
        }),
        ui.separator({}),
    }

    if errorMessage then
        table.insert(content, ui.label({
            text = errorMessage,
            color = "error",
            maxLines = 3,
        }))
    elseif #displayEntries == 0 and not isLoading then
        table.insert(content, ui.label({
            text = "No tracked activity for this period.",
            color = "on_surface_variant",
        }))
    else
        local rows = {}
        for _, item in ipairs(displayEntries) do
            local iconPath = iconPaths[item.class]
            local appIcon = if iconPath then
                ui.image({ path = iconPath, width = 24, height = 24, fit = "contain" })
            else
                ui.glyph({ name = "apps", size = 20, color = "on_surface_variant" })

            table.insert(rows, ui.row({
                key = item.class,
                align = "center",
                gap = 10,
                paddingV = 4,
            }, {
                appIcon,
                ui.label({
                    text = item.class,
                    color = "on_surface",
                    flexGrow = 1,
                }),
                ui.label({
                    text = formatDuration(durationAt(item, nowMs)),
                    color = "on_surface_variant",
                }),
            }))
        end
        table.insert(content, ui.scroll({ flexGrow = 1 }, rows))
    end

    panel.render(ui.column({ gap = 12, flexGrow = 1 }, content))
end

function loadStats(period)
    selectedPeriod = period
    isLoading = true
    errorMessage = nil
    render()

    local executable = noctalia.expandPath("~/.local/bin/ttracker")
    local started = noctalia.runAsync({ executable, "stats", period, "--json" }, function(result)
        isLoading = false
        if result.exitCode ~= 0 then
            errorMessage = noctalia.string.trim(result.stderr or "")
            if errorMessage == "" then
                errorMessage = "ttracker could not load statistics."
            end
            entries = {}
            lastActiveSignature = nil
            render()
            return
        end

        local ok, decoded = pcall(function()
            return noctalia.json.decode(result.stdout)
        end)
        if not ok or type(decoded) ~= "table" then
            errorMessage = "Could not read the statistics response."
            entries = {}
            lastActiveSignature = nil
            render()
            return
        end

        entries = decoded
        iconPaths = {}
        for _, item in ipairs(entries) do
            iconPaths[item.class] = noctalia.appIconPath(item.class, 24)
        end
        lastActiveSignature = signatureFromEntries(entries)
        render()
    end)

    if not started then
        isLoading = false
        errorMessage = "Could not start ttracker."
        render()
    end
end

function onOpen(_context)
    panel.setWantsSecondTicks(true)
    loadStats(selectedPeriod)
end

function update()
    if isLoading then
        return
    end
    local signature = readActiveSignature()
    if signature ~= lastActiveSignature then
        loadStats(selectedPeriod)
        return
    end
    render()
end
