package particle

import (
	"project-particles/config"
	"reflect"
	"testing"
)

func TestOrbit(t *testing.T) {

	config.General.IsOrbitEnabled = true
	config.General.WindowSizeX = 100
	config.General.WindowSizeY = 100
	config.General.IsMarginEnabled = false

	particle := NewParticle()
	particle.PositionX = 0
	particle.PositionY = 0
	particle.SpeedX = 0
	particle.SpeedY = 0

	expectedX := 1.0
	expectedY := 1.0

	particle.Orbit()

	resultX := particle.SpeedX
	resultY := particle.SpeedY

	if !reflect.DeepEqual(resultX, expectedX) || !reflect.DeepEqual(resultY, expectedY) {
		t.Fatal("Attendu pour X:", expectedX, " fourni :", resultX, "\n Attendu pour Y:", expectedY, " fourni :", resultY)
	}
}

func TestOrbit2(t *testing.T) {

	config.General.IsOrbitEnabled = true
	config.General.WindowSizeX = 100
	config.General.WindowSizeY = 100
	config.General.IsMarginEnabled = false

	particle := NewParticle()
	particle.PositionX = 100
	particle.PositionY = 100
	particle.SpeedX = 0
	particle.SpeedY = 0

	expectedX := -1.0
	expectedY := -1.0

	particle.Orbit()

	resultX := particle.SpeedX
	resultY := particle.SpeedY

	if !reflect.DeepEqual(resultX, expectedX) || !reflect.DeepEqual(resultY, expectedY) {
		t.Fatal("Attendu pour X:", expectedX, " fourni :", resultX, "\n Attendu pour Y:", expectedY, " fourni :", resultY)
	}
}

func TestOrbitWithInitialSpeed(t *testing.T) {

	config.General.IsOrbitEnabled = true
	config.General.WindowSizeX = 100
	config.General.WindowSizeY = 100
	config.General.IsMarginEnabled = false

	particle := NewParticle()
	particle.PositionX = 0
	particle.PositionY = 0
	particle.SpeedX = 2
	particle.SpeedY = 1

	expectedX := 3.0
	expectedY := 2.0

	particle.Orbit()

	resultX := particle.SpeedX
	resultY := particle.SpeedY

	if !reflect.DeepEqual(resultX, expectedX) || !reflect.DeepEqual(resultY, expectedY) {
		t.Fatal("Attendu pour X:", expectedX, " fourni :", resultX, "\n Attendu pour Y:", expectedY, " fourni :", resultY)
	}
}

func TestOrbitWithInitialSpeedAndPosition(t *testing.T) {

	config.General.IsOrbitEnabled = true
	config.General.WindowSizeX = 100
	config.General.WindowSizeY = 100
	config.General.IsMarginEnabled = false

	particle := NewParticle()
	particle.PositionX = 10
	particle.PositionY = 10
	particle.SpeedX = 5
	particle.SpeedY = 1

	expectedX := 29.0 / 5.0
	expectedY := 9.0 / 5.0

	particle.Orbit()

	resultX := particle.SpeedX
	resultY := particle.SpeedY

	if !reflect.DeepEqual(resultX, expectedX) || !reflect.DeepEqual(resultY, expectedY) {
		t.Fatal("Attendu pour X:", expectedX, " fourni :", resultX, "\n Attendu pour Y:", expectedY, " fourni :", resultY)
	}
}
