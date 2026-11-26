package ui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// DrawBase dessine le nom de l'élément à gauche et le rectangle avec le couleurs choisies ainsi que la valeur à droite selon ses coordonnées.
func DrawBase(screen *ebiten.Image, name string, r image.Rectangle, col color.Color, val string) {
	ebitenutil.DebugPrintAt(screen, name, r.Min.X-145, r.Min.Y+2)
	ebitenutil.DrawRect(screen, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), col)
	if val != "" {
		ebitenutil.DebugPrintAt(screen, val, r.Min.X+5, r.Min.Y+1)
	}
}

// Draw s'applique au type Button.
//
// Cette fonction permet d'afficher le bouton avec une couleur dépendant de son état.
func (b *Button) Draw(screen *ebiten.Image) {
	col := color.RGBA{200, 50, 50, 255} // Rouge de base.
	if *b.Target {
		col = color.RGBA{50, 200, 50, 255} // Vert si sélectionné.
	}

	DrawBase(screen, b.Name, b.Rect, col, "")
}

// Draw s'applique au type Input.
//
// Cette fonction affiche le champ de saisie et la valeur.
// Un curseur "|" est ajouté lors de la sélection.
func (i *Input) Draw(screen *ebiten.Image) {
	col := color.RGBA{40, 40, 40, 255} // Gris foncé de base.
	display := i.Text
	if i.Selected {
		col = color.RGBA{100, 100, 100, 255} // Gris clair si sélectionné.
		display += "|"
	}

	DrawBase(screen, i.Name, i.Rect, col, display)
}

// Draw s'applique au type Action.
//
// Cette fonction affiche le bouton d'action avec un flash vert lors du clic.
func (a *Action) Draw(screen *ebiten.Image) {
	col := color.RGBA{255, 255, 255, 255} // Blanc de base.
	if a.Clicked > 0 {
		col = color.RGBA{50, 200, 50, 255} // Vert pendant un court instant apres le clic.
	}

	DrawBase(screen, a.Name, a.Rect, col, "")
}

// Draw s'applique au type Information.
//
// Cette fonction affiche les informations textuelles.
func (info *Information) Draw(screen *ebiten.Image) {
	val := "0"
	if info.Name == "FPS" {
		val = fmt.Sprintf("%.4f", ebiten.ActualTPS()) // "%.4f" permet l'affichage de 4 décimales pour ne pas sortir de la case attribuée.
	} else if info.Target != nil {
		val = fmt.Sprint(*info.Target)
	}

	DrawBase(screen, info.Name, info.Rect, color.RGBA{30, 30, 30, 255}, val)
}
