package main

import (
	"log"
	"project-particles/assets"
	"project-particles/config"
	"project-particles/particles"
	"project-particles/ui"

	"github.com/hajimehoshi/ebiten/v2"
)

// main est la fonction principale du projet. Elle commence par lire le fichier
// de configuration, puis elle charge en mémoire l'image d'une particule. Elle
// initialise ensuite la fenêtre d'affichage, puis elle crée un système de
// particules encapsulé dans un "game" et appelle la fonction RunGame qui se
// charge de faire les mise-à-jour (Update) et affichages (Draw) de manière
// régulière.
func main() {
	cg := &config.General

	config.Get("config.json")
	assets.Get()

	ebiten.SetWindowTitle(config.General.WindowTitle)
	ebiten.SetWindowSize(config.General.WindowSizeX, config.General.WindowSizeY)

	g := game{system: particles.NewSystem()}

	// Créer une variable qui va permettre l'agencement des boutons du menu.
	layout := ui.NewLayout(0, 3, 3)

	// Créer un bouton de menu pour gérer l'affichage.
	g.menuButton = layout.AddButton("Menu ", &cg.Menu)

	// Mise en place d'une liste d'items avec les informations des futurs boutons.
	items := []ui.Item{
		{Name: "FPS", Type: "information", Ref: nil},
		{Name: "Total", Type: "information", Ref: &g.system.NumberTotal},
		{Name: "Alive", Type: "information", Ref: &g.system.NumberAlive},
		{Name: "Dead", Type: "information", Ref: &g.system.NumberDead},
		{Name: "Collider", Type: "button", Ref: &cg.Collider},
		{Name: "Quadtree Capacity", Type: "input", Ref: &cg.QuadtreeCapacity},
		{Name: "Max Tree Depth", Type: "input", Ref: &cg.MaxTreeDepth},
		{Name: "DisplayGrid", Type: "button", Ref: &cg.DisplayGrid},
		{Name: "Random Spawn", Type: "button", Ref: &cg.RandomSpawn},
		{Name: "Spawn X", Type: "input", Ref: &cg.SpawnX},
		{Name: "Spawn Y", Type: "input", Ref: &cg.SpawnY},
		{Name: "Circle Spawn", Type: "button", Ref: &cg.CircleSpawn},
		{Name: "Radius", Type: "input", Ref: &cg.Radius},
		{Name: "Spawn Rate", Type: "input", Ref: &cg.SpawnRate},
		{Name: "Random Speed", Type: "button", Ref: &cg.RandomSpeed},
		{Name: "Speed X", Type: "input", Ref: &cg.SpeedX},
		{Name: "Speed Y", Type: "input", Ref: &cg.SpeedY},
		{Name: "Is Gravity Enabled", Type: "button", Ref: &cg.IsGravityEnabled},
		{Name: "Gravity", Type: "input", Ref: &cg.GravityValue},
		{Name: "Is Margin Enabled", Type: "button", Ref: &cg.IsMarginEnabled},
		{Name: "Margin", Type: "input", Ref: &cg.Margin},
		{Name: "Is Life Span Enabled", Type: "button", Ref: &cg.IsLifeSpanEnabled},
		{Name: "Life Span", Type: "input", Ref: &cg.LifeSpan},
		{Name: "Is Mobility Enabled", Type: "button", Ref: &cg.Mobility},
		{Name: "ColorRed", Type: "input", Ref: &cg.ColorRed},
		{Name: "ColorGreen", Type: "input", Ref: &cg.ColorGreen},
		{Name: "ColorBlue", Type: "input", Ref: &cg.ColorBlue},
		{Name: "ColorGradient", Type: "button", Ref: &cg.ColorGradient},
		{Name: "Opacity", Type: "input", Ref: &cg.Opacity},
		{Name: "ScaleX", Type: "input", Ref: &cg.ScaleX},
		{Name: "ScaleY", Type: "input", Ref: &cg.ScaleY},
		{Name: "Scale to speed", Type: "button", Ref: &cg.ScaleToSpeed},
		{Name: "Rotation", Type: "input", Ref: &cg.Rotation},
		{Name: "Rotation Speed", Type: "input", Ref: &cg.RotationSpeed},
		{Name: "Rotate Towards Center", Type: "button", Ref: &cg.RotateTowardsCenter},
		{Name: "RotateTowardsMouse", Type: "button", Ref: &cg.RotateTowardsMouse},
		{Name: "Enable Orbit", Type: "button", Ref: &cg.IsOrbitEnabled},
		{Name: "Preset 1", Type: "button", Ref: &cg.Preset1},
		{Name: "Preset 2", Type: "button", Ref: &cg.Preset2},
		{Name: "Reset", Type: "action", Ref: func() {
			config.Get("config.json") // Re-assigne les valeurs stockées dans le config.json dans config.General.
			for _, el := range g.uiElements {
				input, ok := el.(*ui.Input) // Tente de convertir l'élément en type Input pour accéder à ses réglages, met ok a false si c'est pas possible.
				if ok {                     // Si l'élément est du bon type on le déselectionne et on le mets à jour.
					input.Selected = false
					input.UpdateStatement()
				}
			}
		}},
		{Name: "Save", Type: "action", Ref: func() {
			config.Write("config.json") // Enregistre les valeurs actuelles de la simulation dans config.json au moment du clic.
		}},
	}

	// Ajout de chaque bouton à la liste des elements de l'interface.
	// Chaque bouton a des particularitées differentes,
	// ils sont donc ajoutées chacun d'une façon différente.
	for _, item := range items {
		var element ui.Element

		switch item.Type {
		case "button":
			element = layout.AddButton(item.Name, item.Ref.(*bool))
		case "input":
			element = layout.AddInput(item.Name, item.Ref.(*float64))
		case "information":
			var ref *int
			if item.Ref != nil {
				ref = item.Ref.(*int)
			}
			element = layout.AddInformation(item.Name, ref)
		case "action":
			element = layout.AddAction(item.Name, item.Ref.(func()))
		}

		if element != nil {
			g.uiElements = append(g.uiElements, element)
		}
	}

	err := ebiten.RunGame(&g)
	if err != nil {
		log.Print(err)
	}
}
