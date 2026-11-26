package particle

import (
	"reflect"
	"testing"
)

func TestKill(t *testing.T) {

	particle := NewParticle()

	expected := false

	particle.kill()

	result := particle.IsAlive

	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}
