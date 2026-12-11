package main

import (
	"tap/src/protocol"
	"strings"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

//LOGIQUE

type Event struct {
	scope string
	action string
	content string
}

func (e *Event) ParseChat() (*ChatMessage, error){
	if e.action != "CHAT" {return nil, protocol.ErrInvalidCommand}
	parts := strings.SplitN(e.content, " ", 2)
	if len(parts) != 2 {return nil, protocol.ErrInvalidArguments}
	senderName, message := parts[0], parts[1]
	if strings.TrimSpace(senderName) == "" || strings.TrimSpace(message) == "" {
		return nil, protocol.ErrEmptyValue
	}
	return &ChatMessage{scope: e.scope, senderName: senderName, message: message}, nil
}

func ParseEvent(event string) (*Event, error){
	parts := strings.SplitN(event, " ", 4)
	if len(parts) != 4 {return nil, protocol.ErrInvalidArguments}
	prefix, scope, action, content := parts[0], parts[1], parts[2], parts[3]
	if prefix != "EVT" {return nil, protocol.ErrInvalidArguments}
	if scope != "ROOM" && scope != "GLOBAL" && scope != "GROUP" {return nil, protocol.ErrInvalidScope}
	if strings.TrimSpace(action) == "" || strings.TrimSpace(content) == "" {return nil, protocol.ErrInvalidArguments}
	return &Event{
		scope: scope,
		action: action,
		content: content,
	}, nil
}

func GetStyleText(message string) *widget.TextSegment{
	color := theme.ColorNameForeground
	if strings.HasPrefix(message, "EVT "){color = theme.ColorNamePrimary}
	if strings.HasPrefix(message, "ERR "){color = theme.ColorNameError}
	styleText := widget.RichTextStyleParagraph
	styleText.ColorName = color
	return &widget.TextSegment{
		Text: message,
		Style: styleText,
	}
}

// GUI
func event() (fyne.CanvasObject, *widget.RichText, *container.Scroll) {
	eventHeader := TextAlign("Event Log")

	eventLog := widget.NewRichTextWithText("EVENT LOG\nNo events yet.")
	eventLog.Wrapping = fyne.TextWrapBreak
	scrollPanel := container.NewVScroll(eventLog)
	return container.NewBorder(
		eventHeader,
		nil,
		nil,
		nil,
		scrollPanel,
	), eventLog, scrollPanel
}