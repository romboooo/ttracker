#!/usr/bin/env bash
set -euo pipefail

repo_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
data_home="${XDG_DATA_HOME:-$HOME/.local/share}"
config_home="${XDG_CONFIG_HOME:-$HOME/.config}"
bin_dir="${HOME}/.local/bin"
systemd_dir="${config_home}/systemd/user"
plugin_dir="${data_home}/noctalia/plugins/ttracker"

for dependency in go systemctl noctalia python3; do
  command -v "$dependency" >/dev/null || {
    printf 'Missing required command: %s\n' "$dependency" >&2
    exit 1
  }
done

if ! noctalia msg status >/dev/null 2>&1; then
  printf 'Noctalia is not running. Start it, then run this installer again.\n' >&2
  exit 1
fi

temp_binary="$(mktemp)"
trap 'rm -f "$temp_binary"' EXIT
(
  cd "$repo_dir"
  go build -o "$temp_binary" .
)

install -Dm755 "$temp_binary" "${bin_dir}/ttracker"
install -Dm644 "${repo_dir}/systemd/ttracker.service" "${systemd_dir}/ttracker.service"
install -Dm644 "${repo_dir}/noctalia-plugin/ttracker/plugin.toml" "${plugin_dir}/plugin.toml"
install -Dm644 "${repo_dir}/noctalia-plugin/ttracker/widget.luau" "${plugin_dir}/widget.luau"
install -Dm644 "${repo_dir}/noctalia-plugin/ttracker/panel.luau" "${plugin_dir}/panel.luau"

systemctl --user daemon-reload
systemctl --user enable ttracker.service
systemctl --user restart ttracker.service

noctalia msg plugins enable romboooo/ttracker
noctalia msg config-set widget.ttracker.type '"romboooo/ttracker:widget"'

mapfile -t bar_widgets < <(python3 -c '
import json
import subprocess
import tomllib

result = subprocess.run(["noctalia", "config", "export"], check=True, capture_output=True, text=True)
config = tomllib.loads(result.stdout)
bar = config.get("bar", {}).get("default", {})
start = [widget for widget in bar.get("start", []) if widget != "ttracker"]
end = [widget for widget in bar.get("end", []) if widget != "ttracker"]
if "pomodoro" in end:
    end.insert(end.index("pomodoro"), "ttracker")
else:
    end.insert(0, "ttracker")
print(json.dumps(start))
print(json.dumps(end))
')
noctalia msg config-set bar.default.start "${bar_widgets[0]}"
noctalia msg config-set bar.default.end "${bar_widgets[1]}"
noctalia msg config-reload

printf 'Installed ttracker, enabled its service, and added its icon to the Noctalia bar.\n'
