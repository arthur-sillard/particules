package particle

import "project-particles/config"

/*
Renvoie une particule définie par
	IsAlive							bool obligatoirement true à la création par choix, car une particule est uniquement créé si il n'y a pas assez de mortes disponible
	LifeTime 						float64 valeur par défaut 0
	PositionX, PositionY            float64 valeur par défaut WindowSizeX, WindowSizeY
	Rotation                        float64 valeur par défaut 0
	ScaleX, ScaleY                  float64 valeur par défaut 1,1
	ColorRed, ColorGreen, ColorBlue float64 valeur par défaut 1,1,1
	Opacity 						float64 valeur par défaut 1
	SpeedX, SpeedY                  float64 valeur par défaut 0,0

La particule peut ne pas être à l'écran
*/

// NewParticle créée une nouvelle particule et lui assigne des paramètres.
func NewParticle(optionals ...float64) Particle {
	// Définit les valeurs par défaut des paramètres
	params := []float64{0, float64(config.General.WindowSizeX) / 2, float64(config.General.WindowSizeY) / 2, 0, 1, 1, 1, 1, 1, 1, 0, 0}

	lp := len(params)
	lo := len(optionals)

	for i := 0; i < lo; i++ {
		params[i+lp-lo] = optionals[i]
	}

	return Particle{
		IsAlive:    true,
		LifeSpan:   params[0],
		PositionX:  params[1],
		PositionY:  params[2],
		Rotation:   params[3],
		ScaleX:     params[4],
		ScaleY:     params[5],
		ColorRed:   params[6],
		ColorGreen: params[7],
		ColorBlue:  params[8],
		Opacity:    params[9],
		SpeedX:     params[10],
		SpeedY:     params[11],
	}
}
