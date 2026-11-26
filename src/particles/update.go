package particles

import (
	"project-particles/config"
	"project-particles/particle"
	p "project-particles/particle"
)

// Update mets à jour l'état du système de particules (c'est-à-dire l'état de
// chacune des particules) à chaque pas de temps. Elle est appellée exactement
// 60 fois par seconde (de manière régulière) par la fonction principale du
// projet.
func (s *System) Update() {
	cg := &config.General
	s.NumberAlive, s.NumberDead = 0, 0

	// On parcours des élements du système.
	for e := s.Content.Front(); e != nil; e = e.Next() {
		particle := e.Value.(*p.Particle) // Récupère la particule à partir de l'élément de liste.

		// On applique les différents type de modification à la particule.
		particle.Gravity()
		particle.Movements()
		particle.UpdateLifeSpan()
		particle.CheckMargin()
		particle.RotateTowardsCenter()
		particle.RotateTowardsMouse()
		particle.Rotate()
		particle.Orbit()
		particle.ColorGradient()
		particle.ScaleToSpeed()
		particle.Presets()
	}

	// Lance la détection des colisions.
	s.CheckForCollisions()

	// Ajoute le taux d'apparition (SpawnRate) à l'accumulateur.
	if cg.SpawnRate > 0 {
		s.Accumulator += cg.SpawnRate
	}

	for s.Accumulator >= 1 {

		s.Accumulator -= 1 // Décrémente l'accumulateur pour chaque particule créée.

		if !s.Content.Front().Value.(*p.Particle).IsAlive {
			//J'ai laissé les lignes qui concernent le système parce que sinon je devais importer project-particles/particles et ça bouclait sur les imports.
			particle := s.Content.Front().Value.(*p.Particle)

			particle.Recycle()

			s.Content.MoveToBack(s.Content.Front())

		} else {
			dpX, dpY := p.DefinePosition()
			dsX, dsY := p.DefineSpeed()
			particle := p.NewParticle(dpX, dpY, cg.Rotation, cg.ScaleX, cg.ScaleY, cg.ColorRed/255, cg.ColorGreen/255, cg.ColorBlue/255, cg.Opacity, dsX, dsY) // Créer une particule.

			s.Content.PushBack(&particle) // Ajoute la nouvelle particule au début du système.
		}

	}

	for e := s.Content.Front(); e != nil && e.Next() != nil; {
		next := e.Next()
		particle := e.Value.(*particle.Particle)
		if !particle.IsAlive {
			s.Content.MoveToFront(e)
		}
		e = next
	}

	for e := s.Content.Front(); e != nil; e = e.Next() {
		particle := e.Value.(*particle.Particle)
		if !particle.IsAlive {
			s.NumberDead++
		} else {
			s.NumberAlive++
		}
	}
	s.NumberTotal = s.Content.Len()

}
