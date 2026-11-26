package particle

import (
	"math"
	"math/rand"
	"project-particles/config"

	"github.com/hajimehoshi/ebiten/v2"
)

// DefinePosition() génère deux float64 destinés à être utilisés afin de définir la position d'une nouvelle particule.
// Peut être utilisé comme argument de NewParticle().
func DefinePosition() (float64, float64) {
	// La fonction permet de déterminer la position x et y par défaut des particules
	// en fonction de l'activation ou non de RandomSpawn dans le fichier config.json .
	// Arguments : aucun
	// Sortie : deux flottants

	var DefaultPositionX, DefaultPositionY float64

	if config.General.RandomSpawn {
		// Définit une position aléatoire entre 0 et WindowSize X ou Y
		DefaultPositionX = float64(rand.Intn(config.General.WindowSizeX))
		DefaultPositionY = float64(rand.Intn(config.General.WindowSizeY))

	} else if config.General.CircleSpawn {
		if config.General.Mobility { // Le cercle suit le curseur de la souris
			angle := rand.Float64() * 2 * math.Pi
			x, y := ebiten.CursorPosition() // Coordonnées de la souris

			// On décale le point d'apparition
			DefaultPositionX = float64(x) + config.General.Radius*math.Cos(angle)
			DefaultPositionY = float64(y) + config.General.Radius*math.Sin(angle)
		} else { // Cercle immobile
			angle := rand.Float64() * 2 * math.Pi

			DefaultPositionX = float64(config.General.SpawnX) + config.General.Radius*math.Cos(angle)
			DefaultPositionY = float64(config.General.SpawnY) + config.General.Radius*math.Sin(angle)
		}
	} else if config.General.Mobility {
		x, y := ebiten.CursorPosition()
		DefaultPositionX = float64(x)
		DefaultPositionY = float64(y)
	} else {
		// Définit une position fixe
		DefaultPositionX = config.General.SpawnX
		DefaultPositionY = config.General.SpawnY

	}

	return DefaultPositionX, DefaultPositionY
}
