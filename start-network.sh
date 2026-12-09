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

for command in go nc xterm xrandr; do
    if ! command -v "$command" >/dev/null 2>&1; then
        printf 'Commande manquante : %s\n' "$command" >&2
        exit 1
    fi
done

# Utilise l'écran principal (ou le premier écran s'il n'y a pas de principal).
monitor_geometry=$(xrandr --listmonitors | awk '
    NR > 1 { if (!first) first = $3; if ($2 ~ /\*/) primary = $3 }
    END { print primary ? primary : first }
')
if [[ ! "$monitor_geometry" =~ ^([0-9]+)/[0-9]+x([0-9]+)/[0-9]+\+([0-9]+)\+([0-9]+)$ ]]; then
    printf 'Impossible de déterminer la taille et la position de l’écran principal.\n' >&2
    exit 1
fi

screen_width=${BASH_REMATCH[1]}
screen_height=${BASH_REMATCH[2]}
screen_x=${BASH_REMATCH[3]}
screen_y=${BASH_REMATCH[4]}

# Grille 2 × 2 pour accueillir jusqu'à quatre terminaux clients.
# La police 9x15 permet de convertir les dimensions en colonnes et lignes.
cell_width=$(( (screen_width - 36) / 2 ))
cell_height=$(( (screen_height - 96) / 2 ))
columns=$(( (cell_width - 16) / 9 ))
rows=$(( (cell_height - 40) / 15 ))
if (( columns < 20 || rows < 5 )); then
    printf 'L’écran est trop petit pour disposer les terminaux.\n' >&2
    exit 1
fi

if nc -z -w 1 localhost 8080 2>/dev/null; then
    printf 'Le port 8080 est déjà utilisé. Arrête le serveur existant avant de relancer.\n' >&2
    exit 1
fi

open_clients() {
    for ((attempt = 0; attempt < 150; attempt++)); do
        if [[ -n "${server_pid:-}" ]] && ! kill -0 "$server_pid" 2>/dev/null; then
            printf 'Le serveur s’est arrêté avant l’ouverture des clients.\n' >&2
            return 1
        fi
        if nc -z -w 1 localhost 8080 2>/dev/null; then
            for ((client = 1; client <= terminal_count; client++)); do
                x=$(( screen_x + 12 + ((client - 1) % 2) * (cell_width + 12) ))
                y=$(( screen_y + 48 + ((client - 1) / 2) * (cell_height + 12) ))
                client_title="Client $client"
                client_command=(nc localhost 8080)
                if [[ "$auto_connect" == true ]]; then
                    player_name=${player_names[client - 1]}
                    client_title+=" - $player_name"
                    # Envoyer CONNECT, puis conserver la saisie interactive du terminal.
                    client_command=(bash -c '{ printf "CONNECT %s\n" "$1"; cat; } | nc localhost 8080' tap-client "$player_name")
                fi
                xterm -T "$client_title" \
                    -geometry "${columns}x${rows}+${x}+${y}" \
                    -fn 9x15 -bg '#1e1e2e' -fg '#cdd6f4' \
                    -e "${client_command[@]}" &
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
    cleanup_gui() {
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
    wait "$server_pid"
    exit 0
fi

open_clients &
launcher_pid=$!
trap 'kill "$launcher_pid" 2>/dev/null || true' EXIT

printf 'Démarrage du serveur (Ctrl+C pour arrêter)…\n'
go run ./src
