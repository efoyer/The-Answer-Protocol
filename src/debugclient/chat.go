package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type chatView struct {
	content fyne.CanvasObject
	history *textLog
	message *widget.Entry
}

func newChatView(send func(string)) *chatView {
	history := newTextLog()
	scope := widget.NewSelect([]string{"GLOBAL", "GROUP"}, nil)
	scope.SetSelected("GLOBAL")

	message := widget.NewEntry()
	message.SetPlaceHolder("Message")
	sendMessage := func() {
		text := strings.TrimSpace(message.Text)
		if text == "" {
			return
		}
		send("CHAT " + scope.Selected + " " + text)
	}
	message.OnSubmitted = func(string) { sendMessage() }
	input := container.NewBorder(nil, nil, scope, widget.NewButton("Envoyer", sendMessage), message)
	return &chatView{
		content: container.NewBorder(nil, input, nil, nil, history.content),
		history: history,
		message: message,
	}
}

func (chat *chatView) messageSent(args string) {
	_, sent, _ := strings.Cut(args, " ")
	if strings.TrimSpace(chat.message.Text) == sent {
		chat.message.SetText("")
	}
}

func (chat *chatView) addEvent(line string) {
	parts := strings.SplitN(line, " ", 5)
	if len(parts) == 5 && parts[0] == "EVT" && parts[2] == "CHAT" {
		chat.history.append(fmt.Sprintf("[%s] %s · %s", parts[1], parts[3], parts[4]))
	}
}
