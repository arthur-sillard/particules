package config

// Config définit les champs qu'on peut trouver dans un fichier de config.
// Dans le fichier les champs doivent porter le même nom que dans le type si
// dessous, y compris les majuscules. Tous les champs doivent obligatoirement
// commencer par des majuscules, sinon il ne sera pas possible de récupérer
// leurs valeurs depuis le fichier de config.
// Vous pouvez ajouter des champs et ils seront automatiquement lus dans le
// fichier de config. Vous devrez le faire plusieurs fois durant le projet.
type Config struct {
	WindowTitle                     string
	WindowSizeX, WindowSizeY        int
	ParticleImage                   string
	Debug                           bool
	Menu                            bool
	Collider                        bool
	QuadtreeCapacity                float64
	MaxTreeDepth                    float64
	DisplayGrid                     bool
	InitNumParticles                int
	RandomSpawn                     bool
	SpawnX, SpawnY                  float64
	CircleSpawn                     bool
	Radius                          float64
	SpawnRate                       float64
	RandomSpeed                     bool
	SpeedX, SpeedY                  float64
	IsGravityEnabled                bool
	GravityValue                    float64
	IsMarginEnabled                 bool
	Margin                          float64
	IsLifeSpanEnabled               bool
	LifeSpan                        float64
	Mobility                        bool
	ColorRed, ColorGreen, ColorBlue float64
	ColorGradient                   bool
	Opacity                         float64
	ScaleX, ScaleY                  float64
	ScaleToSpeed                    bool
	Rotation                        float64
	RotationSpeed                   float64
	RotateTowardsCenter             bool
	RotateTowardsMouse              bool
	IsOrbitEnabled                  bool
	Preset1                         bool
	Preset2                         bool
}

var General Config
