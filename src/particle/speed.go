package particle

import (
	"math/rand"
	"project-particles/config"
)

// DefineDefaultSpeed permet de générer des valeurs X et Y à utiliser pour définir la vitesse d'une particule lors de sa création.
func DefineSpeed() (float64, float64) {

	SpeedX, SpeedY := config.General.SpeedX, config.General.SpeedY

	var DefaultSpeedX, DefaultSpeedY float64

	if config.General.RandomSpeed {
		//rand.Float64 renvoie un flottant aléatoire entre 0.0 et 1.0.
		//On multiplie ensuite ce flottant par SpeedX, on obtient donc un nombre entre 0.0 et SpeedX.
		//On soustrait la moitié de SpeedX pour décaler la plage de valeurs et ainsi obtenir des vitesses négatives.
		DefaultSpeedX = rand.Float64()*SpeedX - SpeedX/2

		//Même raisonnement que pour DefaultSpeedX
		DefaultSpeedY = rand.Float64()*SpeedY - SpeedY/2

	} else {

		DefaultSpeedX = config.General.SpeedX
		DefaultSpeedY = config.General.SpeedY
	}

	return DefaultSpeedX, DefaultSpeedY
}
