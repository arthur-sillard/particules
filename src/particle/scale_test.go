package particle

import (
	"math"
	"project-particles/config"
	"reflect"
	"testing"
)

func TestScale(t *testing.T) {

	config.General.ScaleToSpeed = true

	particle := NewParticle()
	particle.ScaleX, particle.ScaleY = 1.0, 1.0
	particle.SpeedX, particle.SpeedY = 16.0, 5.0

	expected := math.Sqrt(281) //~16.7630546142

	particle.ScaleToSpeed()

	resultX, resultY := particle.ScaleX, particle.ScaleY

	if !reflect.DeepEqual(resultX, expected) || !reflect.DeepEqual(resultY, expected) {
		t.Fatal("Attendu X :", expected, " fourni :", resultX,
			"\n Attendu Y :", expected, " fourni :", resultY)
	}
}

func TestScaleNegativeSpeed(t *testing.T) {

	config.General.ScaleToSpeed = true

	particle := NewParticle()
	particle.ScaleX, particle.ScaleY = 1.0, 1.0
	particle.SpeedX, particle.SpeedY = -3.0, -0.5

	expected := math.Sqrt(9.25)

	particle.ScaleToSpeed()

	resultX, resultY := particle.ScaleX, particle.ScaleY

	if !reflect.DeepEqual(resultX, expected) || !reflect.DeepEqual(resultY, expected) {
		t.Fatal("Attendu X :", expected, " fourni :", resultX,
			"\n Attendu Y :", expected, " fourni :", resultY)
	}
}
