package particle

import "project-particles/config"

// Presets gère l'affichage des différents préréglages.
func (p *Particle) Presets() {
	if config.General.Preset1 && p.IsAlive {
		p.Preset1()
	} else if config.General.Preset2 && p.IsAlive {
		p.Preset2()
	}
}
