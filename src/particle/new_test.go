package particle

import (
	"math"
	"project-particles/config"
	"reflect"
	"testing"
)

func TestNoArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1,
		1,
		1,
		1,
		1,
		0,
		0}
	result := NewParticle()
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestOneArg(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1,
		1,
		1,
		1,
		1,
		0,
		10}
	result := NewParticle(10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestTwoArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1,
		1,
		1,
		1,
		1,
		15,
		10}
	result := NewParticle(15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestThreeArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1,
		1,
		1,
		1,
		2,
		15,
		10}
	result := NewParticle(2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestFourArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1,
		1,
		1,
		0.5,
		2,
		15,
		10}
	result := NewParticle(0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestFiveArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1,
		1,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestSixArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(0.3, 0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestSevenArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1,
		1.1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(1.1, 0.3, 0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestEightArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		0,
		1.2,
		1.1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(1.2, 1.1, 0.3, 0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestNineArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeX) / 2,
		float64(config.General.WindowSizeY) / 2,
		math.Pi,
		1.2,
		1.1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(math.Pi, 1.2, 1.1, 0.3, 0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestTenArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeY) / 2,
		float64(config.General.WindowSizeY) * 5,
		math.Pi,
		1.2,
		1.1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(float64(config.General.WindowSizeY)*5, math.Pi, 1.2, 1.1, 0.3, 0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}
func TestElevenArgs(t *testing.T) {
	expected := Particle{
		true,
		0,
		float64(config.General.WindowSizeY) / 3,
		float64(config.General.WindowSizeY) * 5,
		math.Pi,
		1.2,
		1.1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(float64(config.General.WindowSizeY)/3, float64(config.General.WindowSizeY)*5, math.Pi, 1.2, 1.1, 0.3, 0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestTwelveArgs(t *testing.T) {
	expected := Particle{
		true,
		1000,
		float64(config.General.WindowSizeY) / 3,
		float64(config.General.WindowSizeY) * 5,
		math.Pi,
		1.2,
		1.1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(1000, float64(config.General.WindowSizeY)/3, float64(config.General.WindowSizeY)*5, math.Pi, 1.2, 1.1, 0.3, 0.4, 0.5, 2, 15, 10)
	if !reflect.DeepEqual(result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestThirteenArgs(t *testing.T) {
	expected := Particle{
		false,
		1000,
		float64(config.General.WindowSizeY) / 3,
		float64(config.General.WindowSizeY) * 5,
		math.Pi,
		1.2,
		1.1,
		0.3,
		0.4,
		0.5,
		2,
		15,
		10}
	result := NewParticle(1000, float64(config.General.WindowSizeY)/3, float64(config.General.WindowSizeY)*5, math.Pi, 1.2, 1.1, 0.3, 0.4, 0.5, 2, 15, 10)
	result.IsAlive = false
	if !reflect.DeepEqual(result, expected) {

		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}
