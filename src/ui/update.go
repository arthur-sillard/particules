package ui

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Update s'applique au type Button.
//
// Cette fonction inverse la valeurs ciblée par le lorsqu'il est cliqué.
func (b *Button) Update() {
	// Detecte le clique gauche de la souris.
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		// Compare la position du curseur de la souris par rapport au bouton.
		if image.Pt(ebiten.CursorPosition()).In(b.Rect) {
			*b.Target = !*b.Target
		}
	}
}

// Update s'applique au type Action.
//
// Cette fonction effectue l'action du bouton lorsqu'il est cliqué.
func (a *Action) Update() {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if image.Pt(ebiten.CursorPosition()).In(a.Rect) {
			a.Clicked = 15 // Permet d'indiquer que le bouton a été cliqué, utilisé pour mettre une couleur lors du clique.
			a.Action()     // Execute la fonction contenue dans le bouton.
		}
	} else if a.Clicked > 0 { // Permet de faire disparaitre la couleur apres quelque frame.
		a.Clicked -= 1
	}

}

// Update s'applique au type Input.
//
// Cette fonction gère la saisie du texte et modifie la valeur ciblée lors de la validation.
func (i *Input) Update() {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		i.Selected = image.Pt(ebiten.CursorPosition()).In(i.Rect)
	}

	if i.Selected { // Permet la prise en compte de la saisi uniquement lors de la selection du champ.
		var chars []rune
		chars = ebiten.AppendInputChars(chars)
		for _, r := range chars {
			if (r >= '0' && r <= '9') || r == '.' || r == '-' { // Trie les différents carractères autorisés.
				if r == '-' && len(i.Text) > 0 { // Ne permet que le "-" au début.
					continue
				}
				i.Text += string(r) // Ajoute les caractère un à un.
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(i.Text) > 0 { // Permet la supression du dernier caractère.
			i.Text = i.Text[:len(i.Text)-1]
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) { // Valide l'information entrée et lance le remplacement de valeurs et la fin de saisie.
			if val, err := strconv.ParseFloat(i.Text, 64); err == nil {
				*i.Target = val
			}
			i.Selected = false
		}
	}
}

// UpdateStatement s'applique au type Input.
//
// Cette fonction mets à jours le texte affiché par l'Input en fonction de la valeur pointée par Target.
func (i *Input) UpdateStatement() {
	i.Text = fmt.Sprint(*i.Target)
}

// Update s'applique au type Information.
//
// Cette fonction permet de respecter le contrat de l'interface de stockage uiElement.
// Elle n'a, pour l'instant, pas d'utilité.
func (info *Information) Update() {
	// Rien à faire ici.
}
