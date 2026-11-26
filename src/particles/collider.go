package particles

import (
	"image"
	"image/color"
	"math"
	"project-particles/config"
	"project-particles/particle"
	"unsafe"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// CheckForCollisions permet d'initialiser et remplir le quadtree du systeme.
// Il lance ensuite la detection des collisions.
func (s *System) CheckForCollisions() {
	if config.General.Collider {
		// Création d'un rectangle de la taille de la fenêtre d'affichage.
		initRect := image.Rect(0, 0, config.General.WindowSizeX, config.General.WindowSizeY)

		// Initialisation du premier noeud du quadtree.
		s.Quadtree = &Quadtree{
			Rect:       initRect,
			Capacity:   int(config.General.QuadtreeCapacity),
			DepthIndex: 0,
			MaxDepth:   int(config.General.MaxTreeDepth),
		}

		// Répartition des particules dans le quadtree.
		for e := s.Content.Front(); e != nil; e = e.Next() {
			p := e.Value.(*particle.Particle)
			if p.IsAlive {
				s.Quadtree.Insert(p)
			}
		}

		// Lancement de la detection de colisions.
		s.DetectCollisions()
	}
}

// Insert gere la repartition des particules dans les différents noeud du quadtree et provoque une division si besoin.
func (q *Quadtree) Insert(p *particle.Particle) bool {
	baseSize := 10.0
	// On verifie que la particule est dans le rectangle du noeud selectionné.
	if int(p.PositionX+(p.ScaleX*baseSize)) < q.Rect.Min.X ||
		int(p.PositionX) > q.Rect.Max.X ||
		int(p.PositionY+(p.ScaleY*baseSize)) < q.Rect.Min.Y ||
		int(p.PositionY) > q.Rect.Max.Y {
		return false
	}

	// Si le noeud est divisé il ne contient pas de particule, elles sont stockées dans les enfants,
	// on poursuit donc la recherche dans les enfants.
	if q.Divided {
		return q.InsertToChildren(p)
	}

	// On regarde si une des conditions d'ajout est respecté, le cas échéant on ajoute la particules au noeud.
	if len(q.Particles) < q.Capacity || q.DepthIndex >= q.MaxDepth {
		q.Particles = append(q.Particles, p)
		return true
	}

	// Le cas inverse, on divise le noeud.
	q.Subdivide()

	// On repartie donc à nouveau les particules du parents dans les enfants.
	oldParticles := q.Particles
	q.Particles = nil
	for _, oldP := range oldParticles {
		q.InsertToChildren(oldP)
	}

	// On envoie donc la particule traité s'insérer dans les enfants du noeud.
	return q.InsertToChildren(p)
}

// InsertToChildren tente d'insérer la particule dans l'un des quatre enfants du nœud.
// Elle retourne true dès que la particule a été placée avec succès dans un enfant.
func (q *Quadtree) InsertToChildren(p *particle.Particle) bool {
	return q.TopLeft.Insert(p) || q.TopRight.Insert(p) ||
		q.BottomLeft.Insert(p) || q.BottomRight.Insert(p)
}

// Subdivide divise le rectangle du noeud parents en 4 par le milieu pour créer les 4 noeud enfants.
func (q *Quadtree) Subdivide() {
	xMid := q.Rect.Min.X + q.Rect.Bounds().Dx()/2
	yMid := q.Rect.Min.Y + q.Rect.Bounds().Dy()/2

	// Création des rectangles
	topLeftRect := image.Rect(q.Rect.Min.X, q.Rect.Min.Y, xMid, yMid)
	topRightRect := image.Rect(xMid, q.Rect.Min.Y, q.Rect.Max.X, yMid)
	bottomLeftRect := image.Rect(q.Rect.Min.X, yMid, xMid, q.Rect.Max.Y)
	bottomRightRect := image.Rect(xMid, yMid, q.Rect.Max.X, q.Rect.Max.Y)

	// Création et assignation des noeuds.
	q.TopLeft = &Quadtree{Rect: topLeftRect, Capacity: q.Capacity, DepthIndex: q.DepthIndex + 1, MaxDepth: q.MaxDepth}
	q.TopRight = &Quadtree{Rect: topRightRect, Capacity: q.Capacity, DepthIndex: q.DepthIndex + 1, MaxDepth: q.MaxDepth}
	q.BottomLeft = &Quadtree{Rect: bottomLeftRect, Capacity: q.Capacity, DepthIndex: q.DepthIndex + 1, MaxDepth: q.MaxDepth}
	q.BottomRight = &Quadtree{Rect: bottomRightRect, Capacity: q.Capacity, DepthIndex: q.DepthIndex + 1, MaxDepth: q.MaxDepth}

	// On indique que le noeud actuel est divisé, il faudra donc dessendre vers les enfants.
	q.Divided = true
}

// DetectCollisions parcourt les particules pour identifier et appliquer les collisions.
func (s *System) DetectCollisions() {
	for e := s.Content.Front(); e != nil; e = e.Next() {
		p := e.Value.(*particle.Particle)
		if !p.IsAlive {
			continue
		}

		// Création d'une zone restreinte de recherche en fonction de la taille de la particule avec une marge.
		margin := 5.0
		sizeX := p.ScaleX * 10.0
		sizeY := p.ScaleY * 10.0

		area := image.Rect(
			int(p.PositionX-margin),
			int(p.PositionY-margin),
			int(p.PositionX+sizeX+margin),
			int(p.PositionY+sizeY+margin),
		)

		// Recuperation de la liste des particules proches.
		neighbors := s.Quadtree.FindNeighbors(area, nil)

		for _, neighbor := range neighbors {
			// On verifie que la particules n'est pas elle-meme et qu'elle est plus loin dans la liste des pointeur,
			// cela permet de ne pas appliquer deux fois le rebond sur les memes particules et annuler l'effet.
			if p == neighbor || uintptr(unsafe.Pointer(p)) >= uintptr(unsafe.Pointer(neighbor)) {
				continue
			}

			// On regarde si les particules se touche.
			if p.PositionX < neighbor.PositionX+(neighbor.ScaleX*10) &&
				p.PositionX+(p.ScaleX*10) > neighbor.PositionX &&
				p.PositionY < neighbor.PositionY+(neighbor.ScaleY*10) &&
				p.PositionY+(p.ScaleY*10) > neighbor.PositionY {
				s.ApplyBounce(p, neighbor) // Applique le rebond de la colision.
			}

		}
	}
}

// FindNeighbors parcourt récursivement l'arbre pour récupérer toutes les particules situées dans la zone spécifiée.
func (q *Quadtree) FindNeighbors(selectedArea image.Rectangle, found []*particle.Particle) []*particle.Particle {
	// Si le noeud ne touche pas la zone de recherche on l'ignore.
	if !selectedArea.Overlaps(q.Rect) {
		return found
	}

	// Si le quadtree est diviser on delegue la recherche a ses enfant.
	if q.Divided {
		found = q.TopLeft.FindNeighbors(selectedArea, found)
		found = q.TopRight.FindNeighbors(selectedArea, found)
		found = q.BottomLeft.FindNeighbors(selectedArea, found)
		found = q.BottomRight.FindNeighbors(selectedArea, found)
	}

	found = append(found, q.Particles...)

	return found
}

// ApplyBounce gere la modification de vitesse de la particule en cas de rebond.
// Applique un decalage de securiter pour eviter les bugs de collisions infini.
func (s *System) ApplyBounce(p1, p2 *particle.Particle) {

	mid1X := p1.PositionX + (p1.ScaleX * 5)
	mid2X := p2.PositionX + (p2.ScaleX * 5)

	distX := math.Abs(p1.PositionX - p2.PositionX)
	distY := math.Abs(p1.PositionY - p2.PositionY)

	if distX > distY {
		p1.SpeedX, p2.SpeedX = p2.SpeedX, p1.SpeedX
	} else if distX < distY {
		p1.SpeedY, p2.SpeedY = p2.SpeedY, p1.SpeedY
	}

	// Si p1 est à gauche, on le pousse à gauche, p2 à droite
	if mid1X < mid2X {
		p1.PositionX -= 1.0
		p2.PositionX += 1.0
	} else {
		p1.PositionX += 1.0
		p2.PositionX -= 1.0
	}

	// Pareil pour l'axe Y
	mid1Y := p1.PositionY + (p1.ScaleY * 5)
	mid2Y := p2.PositionY + (p2.ScaleY * 5)
	if mid1Y < mid2Y {
		p1.PositionY -= 1.0
		p2.PositionY += 1.0
	} else {
		p1.PositionY += 1.0
		p2.PositionY -= 1.0
	}

}

// Draw d'applique au type Quadtree.
//
// Cette fonction permet de dessiner les bords des rectangles a l'ecran.
func (q *Quadtree) Draw(screen *ebiten.Image) {
	c := color.RGBA{0, 255, 0, 100} // Met la couleur à vert.

	// On prend les coordonnées x et y des deux angles opposés.
	x1, y1 := float64(q.Rect.Min.X), float64(q.Rect.Min.Y)
	x2, y2 := float64(q.Rect.Max.X), float64(q.Rect.Max.Y)

	// On dessine les 4 cotés du rectangles.
	ebitenutil.DrawLine(screen, x1, y1, x2, y1, c)
	ebitenutil.DrawLine(screen, x1, y2, x2, y2, c)
	ebitenutil.DrawLine(screen, x1, y1, x1, y2, c)
	ebitenutil.DrawLine(screen, x2, y1, x2, y2, c)

	// Si le Quadtree est divisé, on dessine ceux des enfants.
	if q.Divided {
		q.TopLeft.Draw(screen)
		q.TopRight.Draw(screen)
		q.BottomLeft.Draw(screen)
		q.BottomRight.Draw(screen)
	}
}
