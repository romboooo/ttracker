import QtQuick
import Quickshell
import Quickshell.Io
import qs.Commons

Item {
  id: root

  property var pluginApi: null
  property string rawStats: ""
  property string topClass: "ttracker"
  property string topDuration: "0s"
  property string totalDuration: "0s"
  property int entriesCount: 0
  property bool loading: false
  property bool hasError: false

  readonly property string commandPath: pluginApi?.pluginSettings?.command
    || pluginApi?.manifest?.metadata?.defaultSettings?.command
    || "ttracker"
  readonly property string period: pluginApi?.pluginSettings?.period
    || pluginApi?.manifest?.metadata?.defaultSettings?.period
    || "today"
  readonly property int refreshIntervalSeconds: pluginApi?.pluginSettings?.refreshIntervalSeconds
    || pluginApi?.manifest?.metadata?.defaultSettings?.refreshIntervalSeconds
    || 30

  Component.onCompleted: refreshStats()

  Timer {
    interval: Math.max(5, root.refreshIntervalSeconds) * 1000
    repeat: true
    running: true
    triggeredOnStart: false
    onTriggered: root.refreshStats()
  }

  Process {
    id: statsProcess
    stdout: StdioCollector {
      onStreamFinished: {
        root.rawStats = String(text || "")
        root.parseStats(root.rawStats)
      }
    }
    stderr: StdioCollector {}

    onExited: code => {
      root.loading = false
      root.hasError = code !== 0
    }
  }

  function refreshStats() {
    if (statsProcess.running)
      return

    root.loading = true
    root.hasError = false
    statsProcess.command = [
      root.commandPath,
      "stats",
      root.period
    ]
    statsProcess.running = true
  }

  function parseDuration(text) {
    const value = Number.parseFloat(text)
    if (Number.isNaN(value))
      return 0

    if (text.endsWith("ms"))
      return value / 1000
    if (text.endsWith("m"))
      return value * 60
    if (text.endsWith("h"))
      return value * 3600
    return value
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
    const lines = text.split("\n").map(line => line.trim()).filter(line => line.length > 0)

    root.entriesCount = lines.length
    if (lines.length === 0) {
      root.topClass = "no data"
      root.topDuration = "0s"
      root.totalDuration = "0s"
      return
    }

    const first = lines[0].split(":")
    root.topClass = first[0] || "unknown"
    root.topDuration = (first.slice(1).join(":") || "0s").trim()

    let totalSeconds = 0
    for (const line of lines) {
      const parts = line.split(":")
      if (parts.length < 2)
        continue
      totalSeconds += parseDuration(parts.slice(1).join(":").trim())
    }

    root.totalDuration = formatDuration(totalSeconds)
  }

  IpcHandler {
    target: "plugin:ttracker"

    function refresh() {
      root.refreshStats()
    }
  }
}
