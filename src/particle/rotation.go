package particle

import (
	"math"
	"project-particles/config"

	"github.com/hajimehoshi/ebiten/v2"
)

// RotateTowardsCenter oriente la particule visée vers le centre de la fenêtre.
func (p *Particle) RotateTowardsCenter() {
	if config.General.RotateTowardsCenter && p.IsAlive {
		distX := float64(config.General.WindowSizeX/2) - p.PositionX
		distY := float64(config.General.WindowSizeY/2) - p.PositionY
		p.Rotation = math.Atan(distY / distX) // Arctan(Opposé / Hypoténuse)
	}
}

// RotateTowardsMouse oriente la particule visée vers le curseur de la souris.
func (p *Particle) RotateTowardsMouse() {
	if config.General.RotateTowardsMouse && p.IsAlive {
		x, y := ebiten.CursorPosition() // On récupère les coordonnées du curseur.

		distX := float64(x) - p.PositionX
		distY := float64(y) - p.PositionY
		p.Rotation = math.Atan(distY / distX)
	}
}
