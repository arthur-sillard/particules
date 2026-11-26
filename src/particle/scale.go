package particle

import (
	"project-particles/config"
)

// ScaleToSpeed change l'échelle de la particule en fonction de sa vitesse.
func (p *Particle) ScaleToSpeed() {
	if config.General.ScaleToSpeed && p.IsAlive {
		PartSpeed := Pythagore(p.SpeedX, p.SpeedY)
		p.ScaleX, p.ScaleY = PartSpeed, PartSpeed
	}
}
