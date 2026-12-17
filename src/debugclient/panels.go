package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type textLog struct {
	content fyne.CanvasObject
	scroll  *container.Scroll
	label   *widget.Label
	lines   []string
}

func newTextLog() *textLog {
	label := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	label.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(label)
	background := canvas.NewRectangle(color.NRGBA{R: 24, G: 24, B: 24, A: 255})
	content := container.NewThemeOverride(container.NewStack(background, scroll), theme.DarkTheme())
	return &textLog{content: content, scroll: scroll, label: label}
}

func (log *textLog) append(line string) {
	const maxLines = 300
	if len(log.lines) == maxLines {
		copy(log.lines, log.lines[1:])
		log.lines = log.lines[:maxLines-1]
	}
	log.lines = append(log.lines, line)
	log.label.SetText(strings.Join(log.lines, "\n"))
	log.scroll.ScrollToBottom()
}

type itemPanel struct {
	content fyne.CanvasObject
	rows    *fyne.Container
	action  string
	send    func(string)
}

func newItemPanel(action string, send func(string)) *itemPanel {
	rows := container.NewVBox()
	panel := &itemPanel{content: container.NewVScroll(rows), rows: rows, action: action, send: send}
	panel.update(nil)
	return panel
}

func (panel *itemPanel) update(items map[string]uint64) {
	panel.rows.RemoveAll()
	for _, name := range slices.Sorted(maps.Keys(items)) {
		count := items[name]
		if count == 0 {
			continue
		}
		label := widget.NewLabel(fmt.Sprintf("%s × %d", name, count))
		label.Wrapping = fyne.TextWrapWord
		action := widget.NewButton(panel.action, func() { panel.send(panel.action + " " + name) })
		panel.rows.Add(container.NewBorder(nil, nil, nil, action, label))
	}
	if len(panel.rows.Objects) == 0 {
		panel.rows.Add(widget.NewLabel("Aucun objet"))
	}
}

func commandPanel(send func(string)) fyne.CanvasObject {
	group := widget.NewSelect([]string{"CREATE", "CANDIDATES", "INVITE", "INVITATIONS", "JOIN", "SHOW", "LEAVE"}, nil)
	group.SetSelected("CREATE")
	target := widget.NewEntry()
	target.SetPlaceHolder("Joueur(s) pour INVITE · chef pour JOIN")
	groupAction := func() {
		command := "GROUP " + group.Selected
		if group.Selected == "INVITE" || group.Selected == "JOIN" {
			command += " " + strings.TrimSpace(target.Text)
		}
		send(command)
	}
	target.OnSubmitted = func(string) { groupAction() }

	rawInput := widget.NewEntry()
	rawInput.SetPlaceHolder("Ex. TAKE Frothy Ale")
	rawAction := func() { send(rawInput.Text) }
	rawInput.OnSubmitted = func(string) { rawAction() }

	return container.NewVScroll(container.NewVBox(
		container.NewHBox(
			widget.NewButton("LOOK", func() { send("LOOK") }),
			widget.NewButton("WHO", func() { send("WHO") }),
		),
		widget.NewSeparator(),
		widget.NewLabel("GROUP"),
		group,
		target,
		widget.NewButton("Envoyer GROUP", groupAction),
		widget.NewSeparator(),
		widget.NewLabel("Commande TAP"),
		container.NewBorder(nil, nil, nil, widget.NewButton("Envoyer", rawAction), rawInput),
	))
}

func decodeOK(response string, destination any) error {
	payload, ok := strings.CutPrefix(response, "OK ")
	if !ok {
		return fmt.Errorf("réponse JSON inattendue : %s", response)
	}
	return json.Unmarshal([]byte(payload), destination)
}
