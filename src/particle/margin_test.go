package particle

import (
	"project-particles/config"
	"reflect"
	"testing"
)

// TestMarginDead teste si CheckMargin() tue bien les particules qui sortent du cadre défini par margin si margin est activé.
func TestMarginDead(t *testing.T) {

	config.General.IsLifeSpanEnabled = false
	config.General.IsMarginEnabled = true
	config.General.Margin = 100

	particle := NewParticle()
	particle.PositionX, particle.PositionY = float64(config.General.WindowSizeX)+150, float64(config.General.WindowSizeY)+150

	expected := false

	particle.CheckMargin()

	result := particle.IsAlive

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

// TestMarginAlive teste si CheckMargin() laisse bien en vie les particules qui ne sortent pas du cadre défini par margin si margin est activé.
func TestMarginAlive(t *testing.T) {

	config.General.IsLifeSpanEnabled = false
	config.General.IsMarginEnabled = true
	config.General.Margin = 100

	particle := NewParticle()
	particle.PositionX = config.General.SpawnX
	particle.PositionY = config.General.SpawnY

	expected := true

	particle.CheckMargin()

	result := particle.IsAlive

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}
