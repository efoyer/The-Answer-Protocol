// Petit client autonome pour observer une connexion TAP.
// Lancement depuis la racine : go run ./src/debugclient
package main

import (
	"fmt"
	"net"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	application := app.New()
	window := application.NewWindow("TAP — Debug connexion")
	window.Resize(fyne.NewSize(680, 520))

	addressInput := widget.NewEntry()
	addressInput.SetText("localhost:8080")
	nameInput := widget.NewEntry()
	nameInput.SetPlaceHolder("Nom du joueur")
	status := widget.NewLabel("Déconnecté")
	errorLabel := widget.NewLabel("")
	errorLabel.Importance = widget.DangerImportance
	errorLabel.Wrapping = fyne.TextWrapWord

	terminal := widget.NewMultiLineEntry()
	terminal.SetText("Prêt. Saisis un nom et clique sur Connexion.\n")
	terminal.Disable()
	appendLine := func(line string) {
		terminal.SetText(terminal.Text + line + "\n")
	}

	connectButton := widget.NewButton("Connexion", nil)
	disconnectButton := widget.NewButton("Déconnexion", nil)
	disconnectButton.Disable()

	// Ces variables sont lues et modifiées uniquement par les callbacks Fyne.
	var currentConn net.Conn
	disconnectRequested := false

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
		errorLabel.SetText("")
		status.SetText("Connexion en cours…")
		connectButton.Disable()
		addressInput.Disable()
		nameInput.Disable()
		disconnectRequested = false
		appendLine("--- Connexion à " + address + " ---")

		// Le réseau peut attendre : sa goroutine laisse la fenêtre réactive.
		go func() {
			conn, err := net.DialTimeout("tcp", address, 5*time.Second)
			if err == nil {
				defer conn.Close()
				fyne.Do(func() {
					currentConn = conn
					disconnectButton.Enable()
				})

				// Chaque ligne du protocole est affichée dans le terminal du GUI.
				err = observeConnection(conn, name, func(line string) {
					fmt.Println(line)
					fyne.Do(func() { appendLine(line) })
				}, func() {
					fyne.Do(func() { status.SetText("Identifié : " + name) })
				})
			}

			// La goroutine demande à Fyne de mettre à jour les widgets.
			fyne.Do(func() {
				currentConn = nil
				status.SetText("Déconnecté")
				disconnectButton.Disable()
				connectButton.Enable()
				addressInput.Enable()
				nameInput.Enable()
				if err != nil && !disconnectRequested {
					errorLabel.SetText(err.Error())
					appendLine("Erreur : " + err.Error())
				} else {
					appendLine("--- Connexion fermée ---")
				}
			})
		}()
	}

	disconnectButton.OnTapped = func() {
		disconnectRequested = true
		if currentConn != nil {
			// Fermer le socket débloque la lecture dans la goroutine.
			currentConn.Close()
		}
	}
	window.SetOnClosed(func() {
		if currentConn != nil {
			currentConn.Close()
		}
	})

	form := container.NewVBox(
		widget.NewLabel("Serveur"), addressInput,
		widget.NewLabel("Joueur"), nameInput,
		container.NewHBox(connectButton, disconnectButton),
		status, errorLabel,
	)
	logs := container.NewBorder(widget.NewLabel("Échanges TCP : > envoyé, < reçu"), nil, nil, nil, terminal)
	window.SetContent(container.NewBorder(form, nil, nil, nil, logs))
	window.ShowAndRun()
}
