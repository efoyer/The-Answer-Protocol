// Petit client autonome pour observer une connexion TAP.
// Lancement depuis la racine : go run ./src/debugclient
package main

import (
	"fmt"
	"image/color"
	"net"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	application := app.New()
	window := application.NewWindow("TAP — Debug connexion")
	window.Resize(fyne.NewSize(760, 760))

	addressInput := widget.NewEntry()
	addressInput.SetText("localhost:8080")
	nameInput := widget.NewEntry()
	nameInput.SetPlaceHolder("Nom du joueur")
	status := widget.NewLabel("Déconnecté")
	errorLabel := widget.NewLabel("")
	errorLabel.Importance = widget.DangerImportance
	errorLabel.Wrapping = fyne.TextWrapWord

	// Un label reste en lecture seule sans prendre la couleur grise de Disable.
	terminal := widget.NewLabelWithStyle("Prêt. Saisis un nom et clique sur Connexion.\n",
		fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	terminalScroll := container.NewScroll(terminal)
	terminalArea := container.NewThemeOverride(container.NewStack(
		canvas.NewRectangle(color.NRGBA{R: 24, G: 24, B: 24, A: 255}), terminalScroll,
	), theme.DarkTheme())
	appendLine := func(line string) {
		terminal.SetText(terminal.Text + line + "\n")
		terminalScroll.ScrollToBottom()
	}

	connectButton := widget.NewButton("Connexion", nil)
	logoutButton := widget.NewButton("Déconnecter le joueur (LOGOUT)", nil)
	quitButton := widget.NewButton("Fermer TCP (QUIT)", nil)

	// Ces variables sont lues et modifiées uniquement par les callbacks Fyne.
	var currentConn net.Conn
	playerName := ""
	pendingName := ""
	disconnectRequested := false

	// Bloquer les boutons pendant une commande évite de mélanger les réponses.
	updateControls := func(busy bool) {
		connectButton.Disable()
		logoutButton.Disable()
		quitButton.Disable()
		addressInput.Disable()
		nameInput.Disable()
		if !busy {
			if playerName == "" {
				connectButton.Enable()
				nameInput.Enable()
			}
			if currentConn == nil {
				addressInput.Enable()
			} else {
				quitButton.Enable()
				if playerName != "" {
					logoutButton.Enable()
				}
			}
		}
	}
	updateControls(false)

	logLine := func(line string) {
		fmt.Println(line)
		fyne.Do(func() { appendLine(line) })
	}
	// La lecture continue dans observeConnection pendant cet envoi.
	sendCommand := func(command string) {
		conn := currentConn
		updateControls(true)
		errorLabel.SetText("")
		go func() {
			if err := writeCommand(conn, command, logLine); err != nil {
				fyne.Do(func() {
					if currentConn != conn {
						return
					}
					errorLabel.SetText(err.Error())
					appendLine("Erreur d'envoi : " + err.Error())
					disconnectRequested = true
					conn.Close()
				})
			}
		}()
	}
	callbacks := connectionCallbacks{
		logLine: logLine,
		identified: func() {
			fyne.Do(func() {
				playerName = pendingName
				status.SetText("Identifié : " + playerName)
				updateControls(false)
			})
		},
		loggedOut: func() {
			fyne.Do(func() {
				playerName = ""
				status.SetText("TCP ouverte — aucun joueur identifié")
				updateControls(false)
			})
		},
		rejected: func(err error) {
			fyne.Do(func() {
				errorLabel.SetText(err.Error())
				if playerName == "" {
					status.SetText("TCP ouverte — aucun joueur identifié")
				} else {
					status.SetText("Identifié : " + playerName)
				}
				updateControls(false)
			})
		},
	}

	connectButton.OnTapped = func() {
		// Lire les widgets avant de lancer la goroutine réseau.
		address := strings.TrimSpace(addressInput.Text)
		names := strings.Fields(nameInput.Text)
		if address == "" {
			errorLabel.SetText("Saisis une adresse serveur.")
			return
		}
		if len(names) != 1 || strings.IndexFunc(names[0], unicode.IsControl) >= 0 {
			errorLabel.SetText("Saisis un nom non vide, sans espaces ni caractères de contrôle.")
			return
		}
		name := names[0]
		pendingName = name
		if currentConn != nil {
			// Après LOGOUT, identifier un autre joueur sur la même connexion TCP.
			status.SetText("Identification en cours…")
			sendCommand("CONNECT " + name)
			return
		}
		errorLabel.SetText("")
		status.SetText("Connexion en cours…")
		updateControls(true)
		disconnectRequested = false
		appendLine("--- Connexion à " + address + " ---")

		// Le réseau peut attendre : sa goroutine laisse la fenêtre réactive.
		go func() {
			conn, err := net.DialTimeout("tcp", address, 5*time.Second)
			if err == nil {
				defer conn.Close()
				fyne.Do(func() {
					currentConn = conn
				})

				// Chaque ligne du protocole est affichée dans le terminal du GUI.
				err = observeConnection(conn, name, callbacks)
			}

			// La goroutine demande à Fyne de mettre à jour les widgets.
			fyne.Do(func() {
				currentConn = nil
				playerName = ""
				status.SetText("Déconnecté")
				updateControls(false)
				if err != nil && !disconnectRequested {
					errorLabel.SetText(err.Error())
					appendLine("Erreur : " + err.Error())
				} else {
					appendLine("--- Connexion fermée ---")
				}
			})
		}()
	}

	logoutButton.OnTapped = func() {
		status.SetText("Déconnexion du joueur en cours…")
		sendCommand("LOGOUT")
	}
	quitButton.OnTapped = func() {
		status.SetText("Fermeture TCP en cours…")
		sendCommand("QUIT")
	}
	window.SetOnClosed(func() {
		if currentConn != nil {
			currentConn.Close()
		}
	})

	form := container.NewVBox(
		widget.NewLabel("Serveur"), addressInput,
		widget.NewLabel("Joueur"), nameInput,
		container.NewHBox(connectButton, logoutButton, quitButton),
		status, errorLabel,
	)
	logs := container.NewBorder(widget.NewLabel("Échanges TCP : > envoyé, < reçu"), nil, nil, nil, terminalArea)
	// La séparation peut être déplacée pour agrandir les logs ou le chat.
	panels := container.NewVSplit(logs, chatPanel())
	panels.SetOffset(0.6)
	window.SetContent(container.NewBorder(form, nil, nil, nil, panels))
	window.ShowAndRun()
}
