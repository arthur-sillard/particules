package main

import "project-particles/config"

// Update se charge d'appeler la fonction Update du système de particules
// g.system. Elle est appelée automatiquement exactement 60 fois par seconde par
// la bibliothèque Ebiten. Cette fonction ne devrait pas être modifiée sauf
// pour les deux dernières extensions.
func (g *game) Update() error {
	// Mets à jour le systeme de particule du jeu.
	g.system.Update()

	// Mets à jour le bouton d'activation du menu.
	if g.menuButton != nil {
		g.menuButton.Update()
	}

	// Mets à jour les différents boutons du menu si il est activé.
	if config.General.Menu {
		for _, el := range g.uiElements {
			el.Update()
		}
	}

	return nil

}
