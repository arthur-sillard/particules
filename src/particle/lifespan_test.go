package particle

import (
	"project-particles/config"
	"reflect"
	"testing"
)

// TestIncrement teste si UpdateLifeSpan() incrémente bien particle.LifeSpan lors de son appel.
func TestIncrement(t *testing.T) {

	config.General.IsLifeSpanEnabled = true
	config.General.LifeSpan = 100

	particle := NewParticle()
	particle.IsAlive = true
	particle.LifeSpan = 0

	expected := 1.0

	particle.UpdateLifeSpan()

	result := particle.LifeSpan

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

// TestParticleDeath teste si UpdateLifeSpan() tue bien les particules qui ont atteint la limite d'âge.
func TestParticleDeath(t *testing.T) {

	config.General.IsLifeSpanEnabled = true
	config.General.LifeSpan = 100

	particle := NewParticle()
	particle.LifeSpan = config.General.LifeSpan

	expected := false

	particle.UpdateLifeSpan()

	result := particle.IsAlive

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}
