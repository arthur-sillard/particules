package ui

import (
	"image"
	"reflect"
	"testing"
)

func TestNewButton(t *testing.T) {
	target := false

	expected := Button{
		Name:   "TestButton",
		Target: &target,
		Rect:   image.Rect(10, 20, 210, 70),
	}

	result := NewButton("TestButton", &target, 10, 20, 200, 50)

	if !reflect.DeepEqual(*result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}

}

func TestNewInput(t *testing.T) {
	target := 12.5

	expected := Input{
		Name:     "TestInput",
		Target:   &target,
		Text:     "12.5",
		Rect:     image.Rect(30, 20, 130, 40),
		Selected: false,
	}

	result := NewInput("TestInput", &target, 30, 20, 100, 20)

	if !reflect.DeepEqual(*result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestNewInformation(t *testing.T) {
	target := 42

	expected := Information{
		Name:   "TestInfo",
		Target: &target,
		Rect:   image.Rect(10, 10, 60, 30),
	}

	result := NewInformation("TestInfo", &target, 10, 10, 50, 20)

	if !reflect.DeepEqual(*result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}
}

func TestNewAction(t *testing.T) {
	expected := Action{
		Name: "TestAction",
		Rect: image.Rect(10, 10, 60, 30),
	}

	result := NewAction("TestAction", func() {}, 10, 10, 50, 20)

	if result.Name != expected.Name {
		t.Fatal("Attendu :", expected.Name, " fourni :", result.Name)
	}

	if result.Rect != expected.Rect {
		t.Fatal("Attendu :", expected.Rect, " fourni :", result.Rect)
	}

	if result.Action == nil {
		t.Fatal("La fonction devrait être nil, elle n'a pas été assigné.")
	}
}

func TestNewLayout(t *testing.T) {
	expected := Layout{
		StartX:   10,
		CurrentY: 20,
		Spacing:  5,
	}

	result := NewLayout(10, 20, 5)

	if !reflect.DeepEqual(*result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}

}

func TestAddButton(t *testing.T) {
	l := NewLayout(0, 0, 10)
	target := false

	expected := Button{
		Name:   "TestAddButton",
		Target: &target,
		Rect:   image.Rect(150, 0, 210, 15),
	}

	result := l.AddButton("TestAddButton", &target)

	if !reflect.DeepEqual(*result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}

	expectedY := 25
	if l.CurrentY != expectedY {
		t.Fatal("Attendu:", l.CurrentY, " fourni :", expectedY)
	}
}

func TestAddInput(t *testing.T) {
	l := NewLayout(0, 0, 10)
	target := 145.59

	expected := Input{
		Name:     "TestAddInput",
		Target:   &target,
		Text:     "145.59",
		Rect:     image.Rect(150, 0, 210, 15),
		Selected: false,
	}

	result := l.AddInput("TestAddInput", &target)

	if !reflect.DeepEqual(*result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}

	expectedY := 25
	if l.CurrentY != expectedY {
		t.Fatal("Attendu:", expectedY, " fourni :", l.CurrentY)
	}
}

func TestAddInformation(t *testing.T) {
	l := NewLayout(0, 0, 10)
	target := 100

	expected := Information{
		Name:   "TestAddInfo",
		Target: &target,
		Rect:   image.Rect(150, 0, 210, 15),
	}

	result := l.AddInformation("TestAddInfo", &target)

	if !reflect.DeepEqual(*result, expected) {
		t.Fatal("Attendu :", expected, " fourni :", result)
	}

	expectedY := 25
	if l.CurrentY != expectedY {
		t.Fatal("Attendu:", expectedY, " fourni :", l.CurrentY)
	}
}

func TestAddAction(t *testing.T) {
	l := NewLayout(0, 0, 10)

	expected := Action{
		Name: "TestAddAction",
		Rect: image.Rect(150, 0, 210, 15),
	}

	result := l.AddAction("TestAddAction", func() {})

	if result.Name != expected.Name {
		t.Fatal("Attendu :", expected.Name, " fourni :", result.Name)
	}

	if result.Rect != expected.Rect {
		t.Fatal("Attendu :", expected.Rect, " fourni :", result.Rect)
	}

	if result.Action == nil {
		t.Fatal("La fonction ne devrait pas être nil, elle n'a pas été assignée.")
	}

	expectedY := 25
	if l.CurrentY != expectedY {
		t.Fatal("Attendu :", expectedY, " fourni :", l.CurrentY)
	}
}
