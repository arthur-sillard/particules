package particle

import "project-particles/config"

// Rotate fait tourner une particule progressivement.
func (p *Particle) Rotate() {
	if p.IsAlive {
		p.Rotation += config.General.RotationSpeed
	}
}
