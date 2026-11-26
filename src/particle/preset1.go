package particle

import (
	"project-particles/config"
)

func (p *Particle) Preset1() {
	//Preset config
	config.General.CircleSpawn = true
	config.General.IsMarginEnabled = true
	config.General.Margin = 150
	config.General.IsLifeSpanEnabled = true
	config.General.ColorRed, config.General.ColorGreen, config.General.ColorBlue = 200, 25, 300
	config.General.Mobility = true
	config.General.RotationSpeed = 0.01
	config.General.IsOrbitEnabled = true
	/*
		if p.IsAlive {
			centerX, centerY := config.General.WindowSizeX/2, config.General.WindowSizeY/2

			distance := math.Sqrt(math.Pow((p.PositionX-float64(centerX)), 2.0) + math.Pow((p.PositionY-float64(centerY)), 2.0))

			p.ScaleX = distance/float64(centerX) + 1
			p.ScaleY = distance/float64(centerX) + 1
		}
	*/
}
