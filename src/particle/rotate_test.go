package particle

import (
	"project-particles/config"
	"reflect"
	"testing"
)

func TestRotate(t *testing.T) {

	config.General.RotationSpeed = 0.5

	particle := NewParticle()
	particle.Rotation = 1.0

	expected := 1.5

	particle.Rotate()

	result := particle.Rotation

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu pour X:", expected, " fourni :", result)
	}
}

func TestNegativeRotate(t *testing.T) {

	config.General.RotationSpeed = -0.5

	particle := NewParticle()
	particle.Rotation = 1.0

	expected := 0.5

	particle.Rotate()

	result := particle.Rotation

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu pour X:", expected, " fourni :", result)
	}
}
