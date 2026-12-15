#!/usr/bin/env bash
set -euo pipefail

requested_count=1
count_provided=false
auto_connect=false
gui_mode=false
debug_mode=false
for argument in "$@"; do
    case "$argument" in
        --connect)
            auto_connect=true
            ;;
        --gui)
            gui_mode=true
            ;;
        --debug)
            debug_mode=true
            ;;
        *)
            if [[ "$count_provided" == true ]] || [[ ! "$argument" =~ ^[+-]?[0-9]+$ ]]; then
                printf 'Usage : %s [nombre de terminaux (entier)] [--connect] [--gui] [--debug]\n' "$0" >&2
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

# --gui est prioritaire sur --debug, quel que soit l'ordre des options.
gui_package=
gui_label=
if [[ "$gui_mode" == true ]]; then
    gui_package=./src/client
    gui_label=GUI
elif [[ "$debug_mode" == true ]]; then
    gui_package=./src/debugclient
    gui_label="GUI de debug"
fi

if [[ -n "$gui_package" ]]; then
    # Un terminal connecté en tant qu'alice et un client graphique séparé.
    terminal_count=1
    auto_connect=true
fi

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

# Détecte la distribution pour afficher les dépendances adaptées à CachyOS.
os_name=$(uname -s)
os_id=$os_name
if [[ "$os_name" == Linux && -r /etc/os-release ]]; then
    . /etc/os-release
    os_name=${PRETTY_NAME:-Linux}
    os_id=${ID:-linux}
fi

for command in go nc; do
    if ! command -v "$command" >/dev/null 2>&1; then
        printf 'Commande manquante : %s\n' "$command" >&2
        if [[ "$os_id" == cachyos || " ${ID_LIKE:-} " == *" arch "* ]]; then
            printf 'Sur %s : sudo pacman -S go openbsd-netcat kitty\n' "$os_name" >&2
        fi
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
    if [[ "$os_id" == cachyos || " ${ID_LIKE:-} " == *" arch "* ]]; then
        printf 'Sur %s : sudo pacman -S kitty (ou xterm)\n' "$os_name" >&2
    fi
    exit 1
fi
printf 'Système détecté : %s — terminal : %s\n' "$os_name" "$terminal_bin"

hyprland=false
hyprland_lua=false
if [[ -n "${HYPRLAND_INSTANCE_SIGNATURE:-}" ]] && command -v hyprctl >/dev/null 2>&1; then
    hyprland=true
    # Sonde sans effet sur le bureau, compatible avec les anciennes versions.
    if [[ "$(hyprctl eval 'assert(type(hl.dsp.exec_cmd) == "function")' 2>/dev/null || true)" == ok ]]; then
        hyprland_lua=true
    fi
fi

launch_on_workspace() {
    local argument quoted command_text=''
    for argument in "$@"; do
        quoted=${argument//\'/\'\\\'\'}
        command_text+=" '$quoted'"
    done
    if [[ "$hyprland_lua" == true ]]; then
        # Après le shell, protège également les caractères spéciaux de Lua.
        command_text=${command_text//\\/\\\\}
        command_text=${command_text//\"/\\\"}
        command_text=${command_text//$'\n'/\\n}
        command_text=${command_text//$'\r'/\\r}
        hyprctl dispatch "hl.dsp.exec_cmd(\"$command_text\", { workspace = \"4 silent\" })"
    else
        hyprctl dispatch exec "[workspace 4 silent] $command_text"
    fi
}

# Le GUI reste un enfant du script pour préserver son nettoyage à l'arrêt.
# Attends sa fenêtre avant de la déplacer, car sa création est asynchrone.
move_gui_to_workspace() {
    local gui_process=$1 attempt result
    for ((attempt = 0; attempt < 50; attempt++)); do
        if ! kill -0 "$gui_process" 2>/dev/null; then
            return
        fi
        if [[ "$hyprland_lua" == true ]]; then
            result=$(hyprctl eval "assert(hl.get_window('pid:$gui_process')); hl.dispatch(hl.dsp.window.move({ window = 'pid:$gui_process', workspace = '4', follow = false }))" 2>/dev/null || true)
        else
            result=$(hyprctl dispatch movetoworkspacesilent "4,pid:$gui_process" 2>/dev/null || true)
        fi
        if [[ "$result" == ok ]]; then
            return
        fi
        sleep 0.2
    done
    printf 'Impossible de déplacer le client graphique sur le bureau 4.\n' >&2
}

# Grille 2 × 2 optionnelle sous X11 natif avec xterm + xrandr (taille par défaut sinon).
use_x11_grid=false
screen_x=0
screen_y=0
cell_width=0
cell_height=0
columns=80
rows=24

if [[ "$is_wayland" == false && ( "$terminal_bin" == "xterm" || "$terminal_bin" == "kitty" ) ]] && command -v xrandr >/dev/null 2>&1; then
    monitor_geometry=$(xrandr --listmonitors 2>/dev/null | awk '
        NR > 1 { if (!first) first = $3; if ($2 ~ /\*/) primary = $3 }
        END { print primary ? primary : first }
    ' || true)
    if [[ "$monitor_geometry" =~ ^([0-9]+)/[0-9]+x([0-9]+)/[0-9]+([+-][0-9]+)([+-][0-9]+)$ ]]; then
        screen_width=${BASH_REMATCH[1]}
        screen_height=${BASH_REMATCH[2]}
        screen_x=${BASH_REMATCH[3]}
        screen_y=${BASH_REMATCH[4]}

        cell_width=$(( (screen_width - 36) / 2 ))
        cell_height=$(( (screen_height - 96) / 2 ))
        if (( cell_width >= 196 && cell_height >= 115 )); then
            columns=$(( (cell_width - 16) / 9 ))
            rows=$(( (cell_height - 40) / 15 ))
            if [[ "$terminal_bin" == "xterm" ]]; then
                use_x11_grid=true
            fi
        fi
    fi
fi

if [[ "$is_wayland" == false && "$terminal_bin" == "xterm" && "$use_x11_grid" != true ]]; then
    printf 'Disposition automatique indisponible : vérifie que xrandr peut lire les écrans.\n' >&2
    if [[ "$os_id" == debian || " ${ID_LIKE:-} " == *" debian "* ]]; then
        printf 'Dépendance Debian : sudo apt install x11-xserver-utils\n' >&2
    fi
fi

if nc -z -w 1 localhost 8080 2>/dev/null; then
    printf 'Le port 8080 est déjà utilisé. Arrête le serveur existant avant de relancer.\n' >&2
    exit 1
fi

# Relance le script dans une fenêtre serveur dédiée sous Hyprland + kitty.
if [[ "$hyprland" == true && "$terminal_bin" == "kitty" && "${TAP_SERVER_WINDOW:-}" != 1 ]]; then
    printf 'Ouverture du serveur et des clients sur le bureau 4…\n'
    launch_on_workspace kitty --title 'TAP — Serveur' --hold \
        env TAP_SERVER_WINDOW=1 bash "$PWD/$(basename -- "${BASH_SOURCE[0]}")" "$@"
    if [[ "$hyprland_lua" == true ]]; then
        hyprctl dispatch 'hl.dsp.focus({ workspace = "4" })'
    else
        hyprctl dispatch workspace 4
    fi
    exit 0
fi

launch_terminal() {
    local client_index=$1
    local title=$2
    shift 2
    local cmd=("$@")
    local terminal_command=()

    case "$terminal_bin" in
        alacritty)
            terminal_command=(alacritty -T "$title" -e)
            ;;
        kitty)
            terminal_command=(kitty --title "$title"
                -o remember_window_size=no
                -o initial_window_width="${columns}c"
                -o initial_window_height="${rows}c")
            ;;
        foot)
            terminal_command=(foot --title "$title")
            ;;
        ghostty)
            terminal_command=(ghostty --title="$title" -e)
            ;;
        wezterm)
            terminal_command=(wezterm start --)
            ;;
        konsole)
            terminal_command=(konsole -p "tabtitle=$title" -e)
            ;;
        gnome-terminal)
            terminal_command=(gnome-terminal --title="$title" --)
            ;;
        xfce4-terminal)
            terminal_command=(xfce4-terminal --title="$title" -x)
            ;;
        mate-terminal)
            terminal_command=(mate-terminal --title="$title" -x)
            ;;
        tilix)
            terminal_command=(tilix -t "$title" -e)
            ;;
        terminator)
            terminal_command=(terminator -T "$title" -x)
            ;;
        x-terminal-emulator)
            terminal_command=(x-terminal-emulator -T "$title" -e)
            ;;
        xterm)
            local xterm_args=(-T "$title" -bg '#1e1e2e' -fg '#cdd6f4')
            if [[ "$use_x11_grid" == true ]]; then
                local x=$(( screen_x + 12 + ((client_index - 1) % 2) * (cell_width + 12) ))
                local y=$(( screen_y + 48 + ((client_index - 1) / 2) * (cell_height + 12) ))
                xterm_args+=(-geometry "${columns}x${rows}+${x}+${y}")
            fi
            terminal_command=(xterm "${xterm_args[@]}" -e)
            ;;
    esac

    if [[ "$hyprland" == true ]]; then
        launch_on_workspace "${terminal_command[@]}" "${cmd[@]}"
    else
        "${terminal_command[@]}" "${cmd[@]}" &
    fi
}

open_clients() {
    for ((attempt = 0; attempt < 150; attempt++)); do
        if [[ -n "${server_pid:-}" ]] && ! kill -0 "$server_pid" 2>/dev/null; then
            printf 'Le serveur s’est arrêté avant l’ouverture des clients.\n' >&2
            return 1
        fi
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

if [[ -n "$gui_package" ]]; then
    # Compiler avant de lancer les processus permet de signaler les erreurs du GUI
    # immédiatement et d'arrêter directement les exécutables avec le script.
    launch_directory=$(mktemp -d)
    server_pid=
    gui_pid=
    gui_mover_pid=
    cleanup_gui() {
        if [[ -n "$gui_mover_pid" ]]; then
            kill "$gui_mover_pid" 2>/dev/null || true
            wait "$gui_mover_pid" 2>/dev/null || true
        fi
        if [[ -n "$gui_pid" ]]; then
            kill "$gui_pid" 2>/dev/null || true
            wait "$gui_pid" 2>/dev/null || true
        fi
        if [[ -n "$server_pid" ]]; then
            kill "$server_pid" 2>/dev/null || true
            wait "$server_pid" 2>/dev/null || true
        fi
        rm -f -- "$launch_directory/server" "$launch_directory/gui"
        rmdir -- "$launch_directory"
    }
    trap cleanup_gui EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM

    printf 'Compilation du serveur et du %s…\n' "$gui_label"
    go build -o "$launch_directory/server" ./src
    go build -o "$launch_directory/gui" "$gui_package"

    printf 'Démarrage du serveur (Ctrl+C pour arrêter)…\n'
    "$launch_directory/server" &
    server_pid=$!
    open_clients

    printf 'Client terminal : alice — %s lancé séparément\n' "$gui_label"
    "$launch_directory/gui" &
    gui_pid=$!
    if [[ "$hyprland" == true ]]; then
        move_gui_to_workspace "$gui_pid" &
        gui_mover_pid=$!
    fi
    wait "$server_pid"
    exit 0
fi

open_clients &
launcher_pid=$!
trap 'kill "$launcher_pid" 2>/dev/null || true' EXIT

printf 'Démarrage du serveur (Ctrl+C pour arrêter)…\n'
go run ./src
