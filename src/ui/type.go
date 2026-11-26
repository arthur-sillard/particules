package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// Button définit un bouton on/off.
type Button struct {
	Name   string
	Rect   image.Rectangle
	Target *bool
}

// Input définit un emplacement de saisie de texte pour des nombres décimaux.
type Input struct {
	Name     string
	Rect     image.Rectangle
	Text     string
	Target   *float64
	Selected bool
}

// Information définit un affichage de texte d'information.
type Information struct {
	Name   string
	Rect   image.Rectangle
	Target *int
}

// Action définit un bouton qui déclenche une fonction au clic.
type Action struct {
	Name    string
	Rect    image.Rectangle
	Clicked int
	Action  func()
}

// Element est une interface commune à tous les éléments de l'ui.
// Cela permet de stocker tous les types en une seule liste.
type Element interface {
	Draw(screen *ebiten.Image)
	Update()
}

// Item sert de structure commune pour construire les differents element de l'ui.
type Item struct {
	Name string
	Type string
	Ref  interface{}
}

// Layout gère le placement des éléments de l'ui.
type Layout struct {
	CurrentY int
	StartX   int
	Spacing  int
}
