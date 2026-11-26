package particle

import (
	"project-particles/config"
)

// UpdateLifeSpan calcule le temps que la particule a passé en vie.
// Si ce temps éxcède le temps maximal défini, alors la particule meurt.
func (particle *Particle) UpdateLifeSpan() {
	if particle.IsAlive && config.General.IsLifeSpanEnabled {
		if particle.LifeSpan == config.General.LifeSpan {
			particle.kill()
		} else {
			particle.LifeSpan++
			//La particule progresse vers le noir
			particle.ColorRed -= (1 / config.General.LifeSpan)
			particle.ColorGreen -= (1 / config.General.LifeSpan)
			particle.ColorBlue -= (1 / config.General.LifeSpan)
		}
	}
}
