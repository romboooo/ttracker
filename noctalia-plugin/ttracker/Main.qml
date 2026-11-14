import QtQuick
import Quickshell
import Quickshell.Io
import qs.Commons

Item {
  id: root

  property var pluginApi: null
  property var stats: []
  property string topClass: "ttracker"
  property string topDuration: "0s"
  property string totalDuration: "0s"
  property int entriesCount: 0
  property bool loading: false
  property bool hasError: false
  property string errorText: ""

  readonly property string homeDir: Quickshell.env("HOME") || ""
  readonly property string commandPath: pluginApi?.pluginSettings?.command
    || pluginApi?.manifest?.metadata?.defaultSettings?.command
    || (root.homeDir ? `${root.homeDir}/.local/bin/ttracker` : "ttracker")
  readonly property string period: pluginApi?.pluginSettings?.period
    || pluginApi?.manifest?.metadata?.defaultSettings?.period
    || "today"

  Process {
    id: statsProcess
    stdout: StdioCollector {
      onStreamFinished: root.parseStats(String(text || ""))
    }
    stderr: StdioCollector {
      onStreamFinished: root.errorText = String(text || "").trim()
    }

    onExited: code => {
      root.loading = false
      if (code !== 0)
        root.hasError = true
    }
  }

  function refreshStats() {
    if (statsProcess.running)
      return

    root.loading = true
    root.hasError = false
    root.errorText = ""
    statsProcess.command = [
      root.commandPath,
      "stats",
      root.period,
      "--json"
    ]
    statsProcess.running = true
  }

  function formatDuration(seconds) {
    seconds = Math.round(seconds)

    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    const secs = seconds % 60

    if (hours > 0)
      return `${hours}h ${minutes}m`
    if (minutes > 0)
      return `${minutes}m ${secs}s`
    return `${secs}s`
  }

  function parseStats(text) {
    try {
      const parsed = JSON.parse(text)
      if (!Array.isArray(parsed))
        throw new Error("Expected a JSON array")

      root.stats = parsed
      root.entriesCount = parsed.length
      if (parsed.length === 0) {
        root.topClass = "no data"
        root.topDuration = "0s"
        root.totalDuration = "0s"
        return
      }

      root.topClass = parsed[0].class || "unknown"
      root.topDuration = parsed[0].duration || formatDuration(parsed[0].duration_seconds || 0)

      let totalSeconds = 0
      for (const item of parsed) {
        const duration = Number(item.duration_seconds)
        if (Number.isFinite(duration) && duration > 0)
          totalSeconds += duration
      }
      root.totalDuration = formatDuration(totalSeconds)
      root.hasError = false
    } catch (error) {
      root.stats = []
      root.entriesCount = 0
      root.topClass = "unavailable"
      root.topDuration = "0s"
      root.totalDuration = "0s"
      root.hasError = true
      root.errorText = String(error)
    }
  }

  IpcHandler {
    target: "plugin:ttracker"

    function refresh() {
      root.refreshStats()
    }
  }
}
