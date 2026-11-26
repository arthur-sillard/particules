package particle

import (
	"math"
	"project-particles/config"
	"testing"
)

func TestSetValuesPositions(t *testing.T) {

	config.General.RandomSpawn = false
	config.General.SpawnX, config.General.SpawnY = 200.0, 300.0

	expectedX, expectedY := 200.0, 300.0

	resultX, resultY := DefinePosition()

	if !(resultX == expectedX && resultY == expectedY) {

		t.Fatal("\nAttendu : posX : ", expectedX, "posY : ", expectedY, "\nfourni : posX : ", resultX, " posY : ", resultY)
	}
}

func TestRandomPositions(t *testing.T) {

	config.General.RandomSpawn = true
	config.General.WindowSizeX, config.General.WindowSizeY = 500, 700

	expectedX, expectedY := 500.0, 700.0

	resultX, resultY := DefinePosition()

	if !(resultX >= 0.0 && resultX <= expectedX) || !(resultY >= 0.0 && resultY <= expectedY) {

		t.Fatal("\nAttendu : posX : ", expectedX, "posY : ", expectedY, "\nfourni : posX : ", resultX, " posY : ", resultY)
	}
}

func TestCirclePositions(t *testing.T) {
	config.General.RandomSpawn = false
	config.General.Mobility = false
	config.General.CircleSpawn = true
	config.General.Radius = 100.0
	config.General.WindowSizeX, config.General.WindowSizeY = 1000, 800
	config.General.SpawnX, config.General.SpawnY = 500.0, 400.0

	expected := config.General.Radius

	particle := NewParticle()
	particle.PositionX, particle.PositionY = DefinePosition()

	resultX, resultY := particle.PositionX-config.General.SpawnX, particle.PositionY-config.General.SpawnY

	distance := math.Sqrt(math.Pow(resultX, 2) + math.Pow(resultY, 2))

	if expected-distance > 0.00001 { // Marge d'erreur pour les floats

		t.Fatal("Attendu : ", expected, "fourni : ", distance)
	}
}
