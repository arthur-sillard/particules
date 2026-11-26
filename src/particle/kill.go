package particle

// kill tue la particule et la rend invisible (noire).
func (particle *Particle) kill() {
	particle.IsAlive = false
	particle.ColorBlue = 0
	particle.ColorRed = 0
	particle.ColorGreen = 0
	particle.Opacity = 0
}
