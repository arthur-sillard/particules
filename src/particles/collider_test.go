package particles

import (
	"container/list"
	"image"
	"project-particles/config"
	"project-particles/particle"
	"testing"
)

func TestInsert(t *testing.T) {
	q := &Quadtree{
		Rect:       image.Rect(0, 0, 100, 100),
		Capacity:   4,
		DepthIndex: 0,
		MaxDepth:   100,
	}
	p := &particle.Particle{PositionX: 50, PositionY: 50, IsAlive: true}

	if !q.Insert(p) {
		t.Fatal("L'insertion a échoué.")
	}

	if len(q.Particles) != 1 {
		t.Fatal("Attendu : 1 particule, fourni :", len(q.Particles))
	}
}

func TestSubdivision(t *testing.T) {
	q := &Quadtree{
		Rect:       image.Rect(0, 0, 100, 100),
		Capacity:   1,
		DepthIndex: 0,
		MaxDepth:   100,
	}

	p1 := &particle.Particle{PositionX: 10, PositionY: 10, IsAlive: true}
	p2 := &particle.Particle{PositionX: 80, PositionY: 80, IsAlive: true}

	q.Insert(p1)
	q.Insert(p2)

	if !q.Divided {
		t.Fatal("Le Quadtree aurait dû se diviser.")
	}

	if q.TopLeft == nil || q.TopRight == nil || q.BottomLeft == nil || q.BottomRight == nil {
		t.Fatal("Les noeuds enfants n'ont pas été créés après subdivision.")
	}
}

func TestFindNeighbors(t *testing.T) {
	q := &Quadtree{
		Rect:       image.Rect(0, 0, 100, 100),
		Capacity:   1,
		DepthIndex: 0,
		MaxDepth:   100,
	}

	p1 := &particle.Particle{PositionX: 10, PositionY: 10, IsAlive: true}
	p2 := &particle.Particle{PositionX: 90, PositionY: 90, IsAlive: true}
	q.Insert(p1)
	q.Insert(p2)

	searchArea := image.Rect(0, 0, 20, 20)
	neighbors := q.FindNeighbors(searchArea, nil)

	if len(neighbors) != 1 {
		t.Fatal("Attendu : 1 voisin, fourni : ", len(neighbors))
	}

	if neighbors[0] != p1 {
		t.Fatal("Attendu : ", p1, " fourni : ", neighbors[0])
	}
}

func TestApplyBounce(t *testing.T) {
	s := &System{}

	p1 := &particle.Particle{
		PositionX: 10, PositionY: 10,
		SpeedX: 2, SpeedY: 0,
		ScaleX: 1, ScaleY: 1,
	}
	p2 := &particle.Particle{
		PositionX: 15, PositionY: 10,
		SpeedX: -3, SpeedY: 0,
		ScaleX: 1, ScaleY: 1,
	}

	s.ApplyBounce(p1, p2)

	if p1.SpeedX != -3 || p2.SpeedX != 2 {
		t.Fatal("Attendu p1.SpeedX: -3 / p2.SpeedX: 2 fourni : p1.SpeedX:", p1.SpeedX, "/ p2.SpeedX:", p2.SpeedX)
	}

	if p1.PositionX != 9 || p2.PositionX != 16 {
		t.Fatal("Attendu p1.PositionX: 9 / p2.PositionX: 16 fourni : p1.PositionX:", p1.PositionX, "/ p2.PositionX:", p2.PositionX)
	}
}

func TestDetectCollisions(t *testing.T) {
	config.General.WindowSizeX = 100
	config.General.WindowSizeY = 100
	config.General.Collider = true
	config.General.QuadtreeCapacity = 4
	config.General.MaxTreeDepth = 5

	s := &System{}
	s.Content = list.New()

	p1 := &particle.Particle{
		PositionX: 10, PositionY: 10,
		SpeedX: 1, SpeedY: 0,
		ScaleX: 1, ScaleY: 1,
		IsAlive: true,
	}
	p2 := &particle.Particle{
		PositionX: 12, PositionY: 10,
		SpeedX: -1, SpeedY: 0,
		ScaleX: 1, ScaleY: 1,
		IsAlive: true,
	}

	s.Content.PushBack(p1)
	s.Content.PushBack(p2)

	s.CheckForCollisions()

	if p1.SpeedX != -1 {
		t.Fatal("Vitesse attendue pour p1 : -1, fourni : ", p1.SpeedX)
	}
}
