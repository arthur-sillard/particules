package particle

import (
	"project-particles/config"
	"testing"
)

func TestSetValuesSpeed(t *testing.T) {

	config.General.RandomSpeed = false
	config.General.SpeedX, config.General.SpeedY = 20.0, 30.0

	expectedX, expectedY := 20.0, 30.0

	resultX, resultY := DefineSpeed()

	if config.General.RandomSpeed || !(resultX == expectedX && resultY == expectedY) {

		t.Fatal("\nAttendu : posX : ", expectedX, "posY : ", expectedY, "\nfourni : posX : ", resultX, " posY : ", resultY)
	}
}

func TestRandomSpeed(t *testing.T) {

	config.General.RandomSpeed = true
	config.General.SpeedX, config.General.SpeedY = 500, 700

	expectedX, expectedY := 500.0, 700.0

	resultX, resultY := DefineSpeed()

	if !config.General.RandomSpeed || !(resultX >= -expectedX && resultX <= expectedX) || !(resultY >= -expectedY && resultY <= expectedY) {

		t.Fatal("\nAttendu : posX : ", expectedX, "posY : ", expectedY, "\nfourni : posX : ", resultX, " posY : ", resultY)
	}
}
