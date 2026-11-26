package particle

// Movements déplace la particule en fonction de sa vitesse.
func (particle *Particle) Movements() {
	if particle.IsAlive {
		particle.PositionX += particle.SpeedX
		particle.PositionY += particle.SpeedY
	}
}
