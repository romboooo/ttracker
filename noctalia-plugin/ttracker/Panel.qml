import QtQuick
import QtQuick.Layouts
import Quickshell
import qs.Commons
import qs.Widgets

Item {
  id: root

  property var pluginApi: null
  readonly property var mainInstance: pluginApi?.mainInstance

  property real contentPreferredWidth: 360 * Style.uiScaleRatio
  property real contentPreferredHeight: 280 * Style.uiScaleRatio

  function parseRows(text) {
    if (!text)
      return []

    return text.split("\n").map(line => {
      const trimmed = line.trim()
      const index = trimmed.lastIndexOf(":")
      if (index < 0)
        return null

      return {
        "className": trimmed.substring(0, index).trim(),
        "duration": trimmed.substring(index + 1).trim()
      }
    }).filter(row => row !== null && row.className.length > 0)
  }

  Rectangle {
    anchors.fill: parent
    color: Color.mSurface
    radius: Style.radiusL
    border.color: Color.mOutline
    border.width: 1

    ColumnLayout {
      anchors.fill: parent
      anchors.margins: Style.marginL
      spacing: Style.marginM

      RowLayout {
        Layout.fillWidth: true
        spacing: Style.marginM

        Rectangle {
          width: 34
          height: 34
          radius: Style.radiusM
          color: Color.mSurfaceVariant

          NIcon {
            anchors.centerIn: parent
            icon: "activity"
            color: Color.mPrimary
            pointSize: Style.fontSizeL
          }
        }

        ColumnLayout {
          Layout.fillWidth: true
          spacing: 0

          NText {
            text: "TTracker"
            pointSize: Style.fontSizeL
            font.weight: Style.fontWeightBold
            color: Color.mOnSurface
          }

          NText {
            text: mainInstance ? `Today total: ${mainInstance.totalDuration}` : "Today total: 0s"
            family: Settings.data.ui.fontFixed
            pointSize: Style.fontSizeS
            color: Color.mOnSurfaceVariant
          }
        }

        NIconButton {
          icon: "refresh"
          tooltipText: "Refresh"
          baseSize: 32
          customRadius: Style.radiusM
          colorBg: Color.mSurfaceVariant
          colorFg: Color.mOnSurface
          onClicked: {
            if (mainInstance)
              mainInstance.refreshStats()
          }
        }
      }

      Rectangle {
        Layout.fillWidth: true
        height: 1
        color: Color.mOutline
      }

      ListView {
        id: list
        Layout.fillWidth: true
        Layout.fillHeight: true
        clip: true
        spacing: Style.marginS
        model: parseRows(mainInstance?.rawStats || "")

        delegate: Rectangle {
          width: ListView.view.width
          height: 34
          radius: Style.radiusM
          color: index === 0 ? Color.mHover : Color.mSurfaceVariant

          RowLayout {
            anchors.fill: parent
            anchors.leftMargin: Style.marginM
            anchors.rightMargin: Style.marginM
            spacing: Style.marginM

            NText {
              text: modelData.className
              Layout.fillWidth: true
              pointSize: Style.fontSizeS
              color: index === 0 ? Color.mPrimary : Color.mOnSurface
              elide: Text.ElideRight
            }

            NText {
              text: modelData.duration
              family: Settings.data.ui.fontFixed
              pointSize: Style.fontSizeS
              color: Color.mOnSurfaceVariant
            }
          }
        }
      }

      NText {
        visible: list.count === 0
        Layout.alignment: Qt.AlignHCenter
        text: mainInstance?.hasError ? "Could not read ttracker stats" : "No tracked time yet"
        pointSize: Style.fontSizeS
        color: Color.mOnSurfaceVariant
      }
    }
  }
}
