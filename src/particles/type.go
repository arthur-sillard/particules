package particles

import (
	"container/list"
	"image"
	"project-particles/particle"
)

// System définit un système de particules.
type System struct {
	Content     *list.List
	Quadtree    *Quadtree
	Accumulator float64
	NumberTotal int
	NumberAlive int
	NumberDead  int
}

// Quadtree définit un arbre à quatres subdivisions.
// Cette structure permet de diviser l'espace récursivement pour optimiser les collisions.
type Quadtree struct {
	Rect       image.Rectangle      // Rect définit la zone couverte par le noeud.
	Capacity   int                  // Capacity définit le nombre maximum de particules contenue dans le noeud.
	Particles  []*particle.Particle // Particles contient les pointeurs vers les particules du noeud.
	DepthIndex int                  // DepthIndex indique le niveau de profondeur actuel dans l'arbre.
	MaxDepth   int                  // MaxDepth limite la profondeur maximum du quadtree pour éviter les divisions à l'infini.
	Divided    bool                 // Divided indique si le noeud a des enfants.

	// TopLeft, TopRight, BottomLeft et BottomRight sont les 4 enfants du noeud.
	TopLeft     *Quadtree
	TopRight    *Quadtree
	BottomLeft  *Quadtree
	BottomRight *Quadtree
}
