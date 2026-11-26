package particles

import (
	"container/list"
	"project-particles/config"
	p "project-particles/particle"
)

// NewSystem est une fonction qui initialise un système de particules et le
// retourne à la fonction principale du projet, qui se chargera de l'afficher.
func NewSystem() System {
	cg := &config.General

	l := list.New() // Créer une liste chaînée.

	for i := 0; i < cg.InitNumParticles; i++ {
		dpX, dpY := p.DefinePosition()
		dsX, dsY := p.DefineSpeed()
		particle := p.NewParticle(dpX, dpY, cg.Rotation, cg.ScaleX, cg.ScaleY, cg.ColorRed/255, cg.ColorGreen/255, cg.ColorBlue/255, cg.Opacity, dsX, dsY) // Créer une particule.

		l.PushFront(&particle) // Ajoute la nouvelle particule au début de la liste chaînée.
	}
	return System{Content: l} // Ajoute la liste chaînée au système.
}
