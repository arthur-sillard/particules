package main

import (
	"project-particles/assets"
	"project-particles/config"
	"project-particles/particle"

	"github.com/hajimehoshi/ebiten/v2"
)

// Draw se charge d'afficher à l'écran l'état actuel du système de particules
// g.system. Elle est appelée automatiquement environ 60 fois par seconde par
// la bibliothèque Ebiten.
func (g *game) Draw(screen *ebiten.Image) {

	for e := g.system.Content.Front(); e != nil; e = e.Next() {
		p, ok := e.Value.(*particle.Particle)
		if ok {
			options := ebiten.DrawImageOptions{}
			options.GeoM.Translate(-5, -5) //Permet d'obtenir une rotation sur le centre de la particule plutôt que sur le coin
			options.GeoM.Rotate(p.Rotation)
			options.GeoM.Scale(p.ScaleX, p.ScaleY)
			options.GeoM.Translate(p.PositionX, p.PositionY)
			options.ColorScale.Scale(float32(p.ColorRed), float32(p.ColorGreen), float32(p.ColorBlue), float32(p.Opacity))
			screen.DrawImage(assets.ParticleImage, &options)
		}

	}

	// Permet l'affichage du menu debug si activé.
	if config.General.Debug {
		g.menuButton.Draw(screen)

		if g.system.Quadtree != nil && config.General.Collider && config.General.DisplayGrid {
			g.system.Quadtree.Draw(screen)
		}

		if config.General.Menu {
			for _, element := range g.uiElements {
				element.Draw(screen)
			}
		}
	}

}
