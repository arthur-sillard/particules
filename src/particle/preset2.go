package particle

import (
	"project-particles/config"
)

func (p *Particle) Preset2() {
	config.General.Collider = false
	config.General.RandomSpawn = false
	config.General.CircleSpawn = false
	config.General.SpawnRate = 100
	config.General.RandomSpeed = true
	config.General.IsGravityEnabled = false
	config.General.IsMarginEnabled = true
	config.General.Margin = 100
	config.General.IsLifeSpanEnabled = true
	config.General.LifeSpan = 150
	config.General.Mobility = true
	config.General.ColorRed = 600
	config.General.ColorGreen = 200
	config.General.ColorBlue = 100
	config.General.ColorGradient = false
	config.General.ScaleX, config.General.ScaleY = 1, 1
	config.General.ScaleToSpeed = false
	config.General.IsOrbitEnabled = true
}
