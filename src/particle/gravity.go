package particle

import (
	"project-particles/config"
)

// Gravity incrémente la vitesse de particle selon config.General.GravityValue
func (particle *Particle) Gravity() {
	if config.General.IsGravityEnabled && particle.IsAlive {
		particle.SpeedY += config.General.GravityValue
	}
}
