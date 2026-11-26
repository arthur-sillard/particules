package particle

import (
	"math"
	"project-particles/config"
	"reflect"
	"testing"
)

func TestRotateTowardsCenter(t *testing.T) {

	config.General.WindowSizeX, config.General.WindowSizeY = 100, 100
	config.General.RotateTowardsCenter = true

	particle := NewParticle()
	particle.PositionX, particle.PositionY = 15.0, 23.0
	particle.Rotation = 0

	expected := math.Atan(27.0 / 35.0) //~0.6570749357

	particle.RotateTowardsCenter()

	result := particle.Rotation

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

//A voir
/*
func TestRotateTowardsMouse(t *testing.T) {

	config.General.WindowSizeX, config.General.WindowSizeY = 100, 100
	config.General.RotateTowardsMouse = true

	particle := NewParticle()
	particle.PositionX, particle.PositionY = 15.0, 23.0
	particle.Rotation = 0

	expected := math.Atan(27.0 / 35.0) //~0.6570749357

	particle.RotateTowardsCenter()

	result := particle.Rotation

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}
*/
