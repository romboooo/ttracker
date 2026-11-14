# ttracker

Tracks how long each active Hyprland window is focused. Sessions are stored in
SQLite under `${XDG_DATA_HOME:-~/.local/share}/ttracker/ttracker.db`.

![ttracker Noctalia panel with application time statistics](image.png)

## Install

On a Linux user session with Go, systemd user services, Hyprland, and Noctalia
5 installed and running:

```sh
./scripts/install-user.sh
```

The installer builds `~/.local/bin/ttracker`, installs and starts the
`ttracker.service` user unit, installs and enables the Noctalia Luau plugin,
and adds its icon to the right side of the bar, just before Pomodoro. The panel
loads statistics on open, on Refresh, and after an active-window change. It
updates the current session each second from a runtime status file, without
writing to SQLite every second.

The service can be controlled with:

```sh
systemctl --user status ttracker.service
systemctl --user stop ttracker.service
systemctl --user start ttracker.service
```

## CLI

```sh
ttracker run
ttracker stats
ttracker stats week
ttracker stats month --json
```

Available periods are `today`, `week`, `month`, and `year`. JSON output includes
class, duration, duration in seconds, and an icon name when one can be found in
installed desktop-entry files.

The Noctalia bar item is only an icon. Click it to open the panel, choose a
period, and view tracked applications with their icons and durations.
