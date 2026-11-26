package particle

import (
	"math"
	"project-particles/config"
	"reflect"
	"testing"
)

func TestColorGradient(t *testing.T) {

	config.General.LifeSpan = 100.0
	config.General.ColorGradient = true
	config.General.WindowSizeX, config.General.WindowSizeY = 100, 100

	particle := NewParticle()
	particle.SpeedX, particle.SpeedX = 0, 0
	particle.PositionX, particle.PositionY = 20, 50

	expectedRed, expectedGreen, expectedBlue := 0.5, 1-(math.Sqrt(2900)/math.Sqrt(20000)), 0.2

	particle.ColorGradient()

	resultRed, resultGreen, resultBlue := particle.ColorRed, particle.ColorGreen, particle.ColorBlue

	if !reflect.DeepEqual(resultRed, expectedRed) ||
		!reflect.DeepEqual(resultGreen, expectedGreen) ||
		!reflect.DeepEqual(resultBlue, expectedBlue) {
		t.Fatal("Attendu Red :", expectedRed, " fourni :", resultRed,
			"\n Attendu Green :", expectedGreen, " fourni :", resultGreen,
			"\n Attendu Blue :", expectedBlue, " fourni :", resultBlue)
	}
}
