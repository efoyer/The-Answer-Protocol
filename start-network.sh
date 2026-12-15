#!/usr/bin/env bash
set -euo pipefail

requested_count=1
count_provided=false
auto_connect=false
for argument in "$@"; do
    case "$argument" in
        --connect)
            auto_connect=true
            ;;
        *)
            if [[ "$count_provided" == true ]] || [[ ! "$argument" =~ ^[+-]?[0-9]+$ ]]; then
                printf 'Usage : %s [nombre de terminaux (entier)] [--connect]\n' "$0" >&2
                exit 1
            fi
            requested_count=$argument
            count_provided=true
            ;;
    esac
done

player_names=(alice bob joseph tommy)

# Borne le nombre entre 1 et 4, même pour les entiers très longs.
if [[ "$requested_count" == -* || "$requested_count" =~ ^\+?0+$ ]]; then
    terminal_count=1
elif [[ "$requested_count" =~ ^\+?0*([1-4])$ ]]; then
    terminal_count=${BASH_REMATCH[1]}
else
    terminal_count=4
fi

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

for command in go nc; do
    if ! command -v "$command" >/dev/null 2>&1; then
        printf 'Commande manquante : %s\n' "$command" >&2
        exit 1
    fi
done

is_wayland=false
if [[ -n "${WAYLAND_DISPLAY:-}" || "${XDG_SESSION_TYPE:-}" == "wayland" ]]; then
    is_wayland=true
fi

if [[ "$is_wayland" == false && -z "${DISPLAY:-}" ]]; then
    printf 'Aucun serveur d’affichage détecté (ni Wayland ni X11).\n' >&2
    exit 1
fi

is_supported_terminal() {
    case "$1" in
        alacritty|kitty|foot|wezterm|ghostty|konsole|gnome-terminal|xfce4-terminal|mate-terminal|tilix|terminator|x-terminal-emulator)
            return 0
            ;;
        xterm)
            # xterm nécessite X11 (ou Xwayland avec DISPLAY défini).
            [[ -n "${DISPLAY:-}" ]]
            return
            ;;
        *)
            return 1
            ;;
    esac
}

detect_terminal() {
    local candidates=()
    if [[ -n "${TERMINAL:-}" ]]; then
        local env_term=${TERMINAL##*/}
        if is_supported_terminal "$env_term" && command -v "$TERMINAL" >/dev/null 2>&1; then
            printf '%s\n' "$env_term"
            return 0
        fi
    fi

    if [[ "$is_wayland" == true ]]; then
        # Préfère les terminaux Wayland natifs avant les solutions X11/Xwayland.
        candidates=(kitty alacritty foot ghostty wezterm konsole gnome-terminal xfce4-terminal mate-terminal tilix terminator xterm x-terminal-emulator)
    else
        # Sous X11, xterm permet en plus le placement en grille 2 × 2 via xrandr.
        candidates=(xterm x-terminal-emulator alacritty kitty konsole gnome-terminal xfce4-terminal mate-terminal tilix terminator wezterm ghostty)
    fi

    local term
    for term in "${candidates[@]}"; do
        if is_supported_terminal "$term" && command -v "$term" >/dev/null 2>&1; then
            printf '%s\n' "$term"
            return 0
        fi
    done
    return 1
}

if ! terminal_bin=$(detect_terminal); then
    printf 'Aucun émulateur de terminal compatible trouvé (ex. kitty, alacritty, foot, konsole, gnome-terminal, xterm).\n' >&2
    exit 1
fi

# Grille 2 × 2 optionnelle uniquement sous X11 natif avec xterm + xrandr.
use_x11_grid=false
screen_x=0
screen_y=0
cell_width=0
cell_height=0
columns=0
rows=0

if [[ "$is_wayland" == false && "$terminal_bin" == "xterm" ]] && command -v xrandr >/dev/null 2>&1; then
    monitor_geometry=$(xrandr --listmonitors 2>/dev/null | awk '
        NR > 1 { if (!first) first = $3; if ($2 ~ /\*/) primary = $3 }
        END { print primary ? primary : first }
    ' || true)
    if [[ "$monitor_geometry" =~ ^([0-9]+)/[0-9]+x([0-9]+)/[0-9]+\+([0-9]+)\+([0-9]+)$ ]]; then
        screen_width=${BASH_REMATCH[1]}
        screen_height=${BASH_REMATCH[2]}
        screen_x=${BASH_REMATCH[3]}
        screen_y=${BASH_REMATCH[4]}

        cell_width=$(( (screen_width - 36) / 2 ))
        cell_height=$(( (screen_height - 96) / 2 ))
        columns=$(( (cell_width - 16) / 9 ))
        rows=$(( (cell_height - 40) / 15 ))
        if (( columns >= 20 && rows >= 5 )); then
            use_x11_grid=true
        fi
    fi
fi

if nc -z -w 1 localhost 8080 2>/dev/null; then
    printf 'Le port 8080 est déjà utilisé. Arrête le serveur existant avant de relancer.\n' >&2
    exit 1
fi

launch_terminal() {
    local client_index=$1
    local title=$2
    shift 2
    local cmd=("$@")

    case "$terminal_bin" in
        alacritty)
            alacritty -T "$title" -e "${cmd[@]}" &
            ;;
        kitty)
            kitty --title "$title" "${cmd[@]}" &
            ;;
        foot)
            foot --title "$title" "${cmd[@]}" &
            ;;
        ghostty)
            ghostty --title="$title" -e "${cmd[@]}" &
            ;;
        wezterm)
            wezterm start -- "${cmd[@]}" &
            ;;
        konsole)
            konsole -p "tabtitle=$title" -e "${cmd[@]}" &
            ;;
        gnome-terminal)
            gnome-terminal --title="$title" -- "${cmd[@]}" &
            ;;
        xfce4-terminal)
            xfce4-terminal --title="$title" -x "${cmd[@]}" &
            ;;
        mate-terminal)
            mate-terminal --title="$title" -x "${cmd[@]}" &
            ;;
        tilix)
            tilix -t "$title" -e "${cmd[@]}" &
            ;;
        terminator)
            terminator -T "$title" -x "${cmd[@]}" &
            ;;
        x-terminal-emulator)
            x-terminal-emulator -T "$title" -e "${cmd[@]}" &
            ;;
        xterm)
            local xterm_args=(-T "$title" -bg '#1e1e2e' -fg '#cdd6f4')
            if [[ "$use_x11_grid" == true ]]; then
                local x=$(( screen_x + 12 + ((client_index - 1) % 2) * (cell_width + 12) ))
                local y=$(( screen_y + 48 + ((client_index - 1) / 2) * (cell_height + 12) ))
                xterm_args+=(-geometry "${columns}x${rows}+${x}+${y}")
            fi
            xterm "${xterm_args[@]}" -e "${cmd[@]}" &
            ;;
    esac
}

open_clients() {
    for ((attempt = 0; attempt < 150; attempt++)); do
        if nc -z -w 1 localhost 8080 2>/dev/null; then
            for ((client = 1; client <= terminal_count; client++)); do
                client_title="Client $client"
                client_command=(nc localhost 8080)
                if [[ "$auto_connect" == true ]]; then
                    player_name=${player_names[client - 1]}
                    client_title+=" - $player_name"
                    # Envoyer CONNECT, puis conserver la saisie interactive du terminal.
                    client_command=(bash -c '{ printf "CONNECT %s\n" "$1"; cat; } | nc localhost 8080' tap-client "$player_name")
                fi
                launch_terminal "$client" "$client_title" "${client_command[@]}"
            done
            return
        fi
        sleep 0.2
    done

    printf 'Le serveur tarde à démarrer : aucun terminal client ouvert.\n' >&2
    return 1
}

open_clients &
launcher_pid=$!
trap 'kill "$launcher_pid" 2>/dev/null || true' EXIT

printf 'Démarrage du serveur (Ctrl+C pour arrêter)…\n'
go run ./src
