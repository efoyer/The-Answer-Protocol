#!/usr/bin/env bash
set -euo pipefail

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

# Grille 2 × 2, avec une place libre pour le terminal du serveur.
# La police 9x15 permet de convertir les dimensions en colonnes et lignes.
cell_width=$(( (screen_width - 36) / 2 ))
cell_height=$(( (screen_height - 96) / 2 ))
columns=$(( (cell_width - 16) / 9 ))
rows=$(( (cell_height - 40) / 15 ))
if (( columns < 20 || rows < 5 )); then
    printf 'L’écran est trop petit pour disposer les trois terminaux.\n' >&2
    exit 1
fi

if nc -z -w 1 localhost 8080 2>/dev/null; then
    printf 'Le port 8080 est déjà utilisé. Arrête le serveur existant avant de relancer.\n' >&2
    exit 1
fi

open_clients() {
    for ((attempt = 0; attempt < 150; attempt++)); do
        if nc -z -w 1 localhost 8080 2>/dev/null; then
            for client in 1 2 3; do
                x=$(( screen_x + 12 + ((client - 1) % 2) * (cell_width + 12) ))
                y=$(( screen_y + 48 + ((client - 1) / 2) * (cell_height + 12) ))
                xterm -T "Client $client" \
                    -geometry "${columns}x${rows}+${x}+${y}" \
                    -fn 9x15 -bg '#1e1e2e' -fg '#cdd6f4' \
                    -e nc localhost 8080 &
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
go run ./network
