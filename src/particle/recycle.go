package particle

import "project-particles/config"

// Recycle sert à réabiliter une particule morte en lui assignant de nouveaux paramètres, et en la déplaçant au point de spawn.
func (particle *Particle) Recycle() {
	cg := &config.General

	dpX, dpY := DefinePosition()
	dsX, dsY := DefineSpeed()
	*particle = NewParticle(dpX, dpY, cg.Rotation, cg.ScaleX, cg.ScaleY, cg.ColorRed/255, cg.ColorGreen/255, cg.ColorBlue/255, cg.Opacity, dsX, dsY)

}
