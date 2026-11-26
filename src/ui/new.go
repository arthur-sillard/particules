package ui

import (
	"fmt"
	"image"
)

// NewButton permet de créer un bouton de type on/off.
func NewButton(name string, ref *bool, x, y, w, h int) *Button {
	return &Button{Name: name, Target: ref, Rect: image.Rect(x, y, x+w, y+h)}
}

// NewInput permet de créer un emplacement de saisie, il est initialisé avec la valeur de sa référence.
func NewInput(name string, ref *float64, x, y, w, h int) *Input {
	initText := fmt.Sprint(*ref)
	return &Input{Name: name, Target: ref, Text: initText, Rect: image.Rect(x, y, x+w, y+h), Selected: false}
}

// NewInformation permet de créer un affichage d'information.
func NewInformation(name string, ref *int, x, y, w, h int) *Information {
	return &Information{Name: name, Target: ref, Rect: image.Rect(x, y, x+w, y+h)}
}

// NewAction permet de créer un bouton qui déclenche une fonction au clic.
func NewAction(name string, action func(), x, y, w, h int) *Action {
	return &Action{Name: name, Action: action, Rect: image.Rect(x, y, x+w, y+h)}
}

// NewLayout initialise un gestionnaire de placement pour les éléments de l'ui.
func NewLayout(x, y, spacing int) *Layout {
	return &Layout{StartX: x, CurrentY: y, Spacing: spacing}
}

// AddButton ajoute un bouton on/off au layout.
func (l *Layout) AddButton(name string, ref *bool) *Button {
	width, height, offset := 60, 15, 150
	b := NewButton(name, ref, l.StartX+offset, l.CurrentY, width, height)
	l.CurrentY += height + l.Spacing
	return b
}

// AddInput ajoute un emplacement de saisie au layout.
func (l *Layout) AddInput(name string, ref *float64) *Input {
	width, height, offset := 60, 15, 150
	i := NewInput(name, ref, l.StartX+offset, l.CurrentY, width, height)
	l.CurrentY += height + l.Spacing
	return i
}

// AddInformation ajoute un affichage d'information au layout.
func (l *Layout) AddInformation(name string, ref *int) *Information {
	width, height, offset := 60, 15, 150
	i := NewInformation(name, ref, l.StartX+offset, l.CurrentY, width, height)
	l.CurrentY += height + l.Spacing
	return i
}

// AddAction ajoute un bouton qui déclenche une fonction au clic dans le layout.
func (l *Layout) AddAction(name string, action func()) *Action {
	width, height, offset := 60, 15, 150
	a := NewAction(name, action, l.StartX+offset, l.CurrentY, width, height)
	l.CurrentY += height + l.Spacing
	return a
}
