package particle

import (
	"project-particles/config"
	"reflect"
	"testing"
)

func TestMovements(t *testing.T) {

	config.General.RandomSpeed = false
	config.General.SpawnX = 0
	config.General.SpawnY = 0
	config.General.RandomSpawn = false
	config.General.IsMarginEnabled = false

	particle := NewParticle()
	particle.PositionX, particle.PositionY = 0, 0
	particle.SpeedX, particle.SpeedY = 1.2, 1.2

	expectedX, expectedY := 1.2, 1.2

	particle.Movements()

	resultX := particle.PositionX
	resultY := particle.PositionY

	if !reflect.DeepEqual(resultX, expectedX) ||
		!reflect.DeepEqual(resultY, expectedY) {
		t.Fatal("Attendu pour X:", expectedX, " fourni :", resultX,
			"\n Attendu pour Y:", expectedY, " fourni :", resultY)
	}
}

func TestNegativeMovements(t *testing.T) {

	config.General.RandomSpeed = false
	config.General.SpawnX = 0
	config.General.SpawnY = 0
	config.General.RandomSpawn = false
	config.General.IsMarginEnabled = false

	particle := NewParticle()
	particle.PositionX, particle.PositionY = 0, 0
	particle.SpeedX, particle.SpeedY = -1.2, -1.2

	expectedX, expectedY := -1.2, -1.2

	particle.Movements()

	resultX := particle.PositionX
	resultY := particle.PositionY

	if !reflect.DeepEqual(resultX, expectedX) ||
		!reflect.DeepEqual(resultY, expectedY) {
		t.Fatal("Attendu pour X:", expectedX, " fourni :", resultX,
			"\n Attendu pour Y:", expectedY, " fourni :", resultY)
	}
}
