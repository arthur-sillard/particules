package particle

import (
	"project-particles/config"
)

// CheckMargin vérifie si la position de la particule visée est en dehors d'un cadre défini par une marge.
func (particle *Particle) CheckMargin() {
	cg := &config.General

	if cg.IsMarginEnabled &&
		particle.IsAlive &&
		((particle.PositionX < -cg.Margin || particle.PositionX > float64(cg.WindowSizeX)+cg.Margin) ||
			(particle.PositionY < -cg.Margin || particle.PositionY > float64(cg.WindowSizeY)+cg.Margin)) {
		particle.kill()
	}
}
