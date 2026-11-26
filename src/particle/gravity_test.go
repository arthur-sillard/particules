package particle

import (
	"project-particles/config"
	"reflect"
	"testing"
)

func TestGravity(t *testing.T) {

	config.General.RandomSpeed = false
	config.General.IsGravityEnabled = true
	config.General.GravityValue = 1.0

	particle := NewParticle()
	particle.SpeedY = 1.0

	expected := 2.0

	particle.Gravity()

	result := particle.SpeedY

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}
