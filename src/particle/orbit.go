package particle

import (
	"project-particles/config"
)

// Orbit attire les particules vers le centre de la fenêtre.
func (p *Particle) Orbit() {
	cg := &config.General

	if cg.IsOrbitEnabled && p.IsAlive {
		centerX, centerY := float64(cg.WindowSizeX/2), float64(cg.WindowSizeY/2)

		//On enlève à la vitesse de la particule sa distance au centre de la fenêtre divisée par la position du centre de la fenêtre.
		p.SpeedX = p.SpeedX - ((p.PositionX - centerX) / centerX)
		p.SpeedY = p.SpeedY - ((p.PositionY - centerY) / centerX)
	}
}
