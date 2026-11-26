package particle

import (
	"math"
	"project-particles/config"
)

// ColorGradient change la couleur de la particule visée en fonction de sa position sur la fenêtre.
//
// Elle agit sur les valeurs RGB de la particule dans cet ordre :
//   - Axe Y : Rouge (R)
//   - Diagonale (inversée) : Vert (G)
//   - Axe X : Bleu (B)
func (p *Particle) ColorGradient() {
	if config.General.ColorGradient && p.IsAlive {
		lifeRatio := 1 - p.LifeSpan/config.General.LifeSpan

		WSizeX, WSizeY := float64(config.General.WindowSizeX), float64(config.General.WindowSizeY)

		NewRed := p.PositionY / WSizeY
		NewBlue := p.PositionX / WSizeX
		// La distance de la particule au point 0, 0 divisée par la taille de la diagonale de la fenêtre (afin d'obtenir une valeur entre 0 et 1)
		NewGreen := 1 - Pythagore(p.PositionX, p.PositionY)/Pythagore(WSizeX, WSizeY)

		p.ColorRed = NewRed * lifeRatio
		p.ColorGreen = NewGreen * lifeRatio
		p.ColorBlue = NewBlue * lifeRatio
	}
}

func Pythagore(x, y float64) float64 {
	return math.Sqrt(math.Pow(x, 2) + math.Pow(y, 2))
}
