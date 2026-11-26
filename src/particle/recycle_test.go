package particle

import (
	"project-particles/config"
	"reflect"
	"testing"
)

func TestRecycle(t *testing.T) {

	config.General.ColorRed = 255
	config.General.ColorGreen = 255
	config.General.ColorBlue = 255

	particle := NewParticle()
	particle.IsAlive = false

	expected := true
	expectedRed := 1.0
	expectedGreen := 1.0
	expectedBlue := 1.0

	particle.Recycle()

	result := particle.IsAlive
	resultRed := particle.ColorRed
	resultGreen := particle.ColorGreen
	resultBlue := particle.ColorBlue

	if !reflect.DeepEqual(result, expected) ||
		!reflect.DeepEqual(resultRed, expectedRed) ||
		!reflect.DeepEqual(resultGreen, expectedGreen) ||
		!reflect.DeepEqual(resultBlue, expectedBlue) {
		t.Fatal("Attendu pour X:", expected, " fourni :", result,
			"\n Attendu pour Rouge :", expectedRed, " fourni :", resultRed,
			"\n Attendu pour Green :", expectedGreen, " fourni :", resultGreen,
			"\n Attendu pour Blue :", expectedBlue, " fourni :", resultBlue)
	}
}
