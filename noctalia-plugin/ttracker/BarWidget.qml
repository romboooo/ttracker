import QtQuick
import Quickshell
import qs.Commons
import qs.Widgets
import qs.Services.UI

NIconButton {
  id: root

  property var pluginApi: null
  property ShellScreen screen
  property string widgetId: ""
  property string section: ""
  property int sectionWidgetIndex: -1
  property int sectionWidgetsCount: 0

  readonly property var mainInstance: pluginApi?.mainInstance

  icon: mainInstance?.hasError ? "alert-circle" : "activity"
  tooltipText: "ttracker"
  tooltipDirection: BarService.getTooltipDirection()
  baseSize: Style.capsuleHeight
  applyUiScale: false
  customRadius: Style.radiusL
  colorBg: Style.capsuleColor
  colorFg: mainInstance?.hasError ? Color.mError : Color.mOnSurface
  colorBgHover: Color.mHover
  colorFgHover: Color.mOnHover
  colorBorder: Style.capsuleBorderColor
  colorBorderHover: Style.capsuleBorderColor

  NPopupContextMenu {
    id: contextMenu

    model: [
      {
        "label": mainInstance?.entriesCount > 0
          ? `${mainInstance.topClass}: ${mainInstance.topDuration}`
          : "No data",
        "action": "noop",
        "icon": "clock"
      },
      {
        "label": "Refresh",
        "action": "refresh",
        "icon": "refresh"
      }
    ]

    onTriggered: action => {
      contextMenu.close()
      PanelService.closeContextMenu(screen)

      if (action === "refresh" && mainInstance)
        mainInstance.refreshStats()
    }
  }

  onClicked: {
    if (mainInstance)
      mainInstance.refreshStats()
    pluginApi?.openPanel(screen, root)
  }

  onRightClicked: {
    PanelService.showContextMenu(contextMenu, root, screen)
  }
}
