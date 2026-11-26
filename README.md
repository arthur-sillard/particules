# SAE Particules - Info1 G3-2 - Équipe 1 - [Léo Guillez](https://github.com/leo-gllz), [Arthur Sillard](https://github.com/arthur-sillard)

Ce projet développé dans le cadre de l'initiation au développement, a pour objectif d'implémenter un simulateur de particules.

Par défaut, chaque particule possède une position (initialisée à la moitié de la taille de la fenêtre, verticalement et horizontalement), une rotation (initialisée à 0), une taille x,y (initialisée à x = 1, y = 1), une couleur rgb (initialisée à r = 1, g = 1, b = 1), une opacité (initialisée à 0), et une vitesse x,y (initialisée à x = 0, y = 0).

## Lancer le projet :

```bash
git clone git@github.com:arthur-sillard/particules.git
cd particules/src
go run .
```

# Partie 1 :

### Fichier de configuration (config.json):

Il permet de modifier les paramètres de la simulation.

### Fonction NewParticle() :

Elle permet de créer une particule avec des paramètres par défaut ou choisis par l'utilisateur.

### 4.1 - Fonction NewSystem()

Permet de créer un système avec un cerrtain nombre de nouvelles particules selon la valeur de InitNumParticles (présent dans config.json). Lorsque l'on créée une nouvelle particule, on lui assigne une vitesse et une position par défaut en fonction du résultat des fonctions DefineSpeed() et DefinePosition() 

### 4.2 - Fonction Update()

Cette fonction permet d'actualiser la simulation de manière régulière. Elle créée d'abord un paquet de particules en fonction du paramètre SpawnRate (défini dans config.json). Afin d'afficher le bon nombre de particules, même avec un SpawnRate inférieur à 1, nous avons implémenté un accumulateur qui se remplit à l'appel d'update et se vide au fil de la création de particules.

À chaque appel d'Update(), les particules voient également leur vitesse être ajoutée à leur position, permettant le déplacement de celles-ci.

### Fonction DefinePosition()

Utilisé dans NewSystem() et Update() cette fonction permet de définir aléatoirement ou non la position des particules au début de la simulation, en fonction d'un paramètre booléen, RandomSpawn (défini dans config.json). Si RandomSpawn est activé (défini à true), la position sera entre 0 et la taille de la fenêtre en x ou y en fonction de l'axe de position modifié. Sinon (lorsque RandomSpawn est défini à false), la position est fixe aux coordonnées définies SpawnX, SpawnY (définies dans config.json).

### Fonction DefineSpeed()

Utilisée elle aussi dans NewSystem() et Update() cette fonction permet de définir aléatoirement ou non la vitesse des particules au début de la simulation, en fonction d'un paramètre booléen, RandomSpeed (défini dans config.json). Dans le cas où RandomSpeed est activé (défini à true), les vitesses x et y sont définies respectivement en fonction d'un calcul : 

- On prend un chiffre flottant aléatoire entre 0 et 1;
- On le multiplie par la vitesse, on obtient donc un nombre entre 0 et la vitesse;
- On soustrait la moitié de la vitesse à notre chiffre précédent afin d'obtenir une vitesse dont la plage de valeurs est centrée sur 0.

Dans le cas contraire (RandomSpeed défini à false), la vitesse est fixe, définie par les valeurs SpeedX et SpeedY (définies dans config.json).

### Fichiers tests

Des fichiers tests sont présents et ont pour but de vérifier le bon fonctionnement des fonctions implémentées (notamment speed, position et new dans le package particle).

# Partie 2 :

## 5.1 - Gravité
La méthode **Gravity()** vérifie si la gravité est activée (**IsGravityEnabled** vaut true) et si la particule visée est vivante (**IsAlive** vaut true). Si ces deux conditions sont réunies, alors on ajoute la valeur de **GravityValue** à **SpeedY**. La particule se déplace ainsi vers le bas de la fenêtre (ou le haut si la valeur de **GravityValue** est négative.

## 5.2 - Extérieur de l'écran
La méthode **CheckMargin()** vérifie si Margin est activé (**IsMarginEnabled** vaut true) et si la particule visée est vivante (**IsAlive** vaut true). On vérifie également si la position de la particule est en dehors des limites dictées par la valeur de la variable **Margin**. Si toutes ces conditions sont réunies, alors nous appliquons la méthode **Kill()** à la particule (méthode vue en **5.8**)

## 5.3 - Durée de vie
La méthode **UpdateLifeSpan()** vérifie si LifeSpan est activé (**IsLifeSpanEnabled** vaut true) et si la particule visée est vivante (**IsAlive** vaut true). Si ces conditions sont réunies, alors on vérifie si la durée de vie de la particule (*particle.LifeSpan*) est égale à la durée de vie maximale d'une particule, définie dans **config.json**. Si oui alors on applique la méthode **Kill()** à la particule (méthode vue en **5.8**). Dans le cas contraire, *particle.LifeSpan* augmente de 1 et la couleur de la particule vire vers le noir. Cela est rendu possible en décrémentant de 1 / config.General.LifeSpan les valeurs de rouge, de vert et de bleu à chaque incrémentation de *particle.LifeSpan*.

## 5.4 - Variations de couleur, d'échelle, de rotation, de transparence

### ColorGradient
La méthode **ColorGradient()** modifie la couleur de la particule visée en foncion de sa position sur la fenêtre. La valeur de *p.ColorRed* varie selon l'axe Y, la valeur de *p.ColorBlue* selon l'axe X et la valeur de *p.ColorGreen* selon sa distance au point (0, 0). Pour calculer la valeur de *p.ColorGreen*, on utilise le théorême de Pythagore étant donné que les particules se trouvent dans un repère orthonormé. 

### Orbit
La méthode **Orbit()** vérifie si l'orbite est activée (si **IsOrbitEnabled** vaut true). Si oui, alors on calcule le centre de la fenêtre en divisant ses dimensions X et Y par 2. Ensuite, on assigne à *p.SpeedX* la valeur suivante :
	
	VitesseX = VitesseX - ((PositionX - CentreX) / CentreX)

Avec :

- VitesseX : la vitesse de la particule sur l'axe X;
- PositionX : la position de la particule sur l'axe X;
- CentreX : la moitié de la dimension X de la fenêtre.

On effectue ensuite la même opération pour SpeedY sur l'axe Y.

### Rotate
La méthode **Rotate()** ajoute la valeur de *config.General.RotationSpeed* à la rotation de la particule (*p.Rotation*). Nous avons réussi à faire en sorte que la particule tourne sur son centre au lieu que sur son coin en utilisant dans **draw.go** *options.GeoM.Translate(-5, -5)* (puisque l'on sait que les dimensions d'une particule sont de 10px X 10px).

### Rotation

#### RotateTowardsCenter() :
La méthode **RotateTowardsCenter()** vérifie si RotateTowardsCenter est activé (si **RotateTowardsCenter** vaut true). Le cas échéant, on calcule la distance de la particule au centre de la fenêtre. On calcule ensuite un angle de rotation de telle sorte : Arctan( DistanceY / DistanceX ). En GoLang, cette fonction de la bibliothèque math renvoie une valeur en radians, ce qui nous arrange puisque lorsque la valeur de rotation de la particule est entre 0 et 1 l'angle de la particule se situe entre 0° et 90° respectivement. Or, avoir un angle supéreur à 90° est inutile puisque l'on obtiendrai un résultat visuel identique à une particule ayant un certain angle entre 0° et 90°.

#### RotateTowardsMouse() :
La méthode **RotateTowardsMouse()** vérifie si RotateTowardsMouse est activé (si **RotateTowardsMouse** vaut true). Si oui, elle a le même effet que la méthode **RotateTowardsCenter()** à un détail près. Elle n'oriente pas les particules vers le centre mais plutôt vers le curseur de la souris. C'est rendu possible grâce à la méthode **CursorPosition()** de la biliothèque **ebiten** qui renvoie les coordonnées x et y du curseur. On calcule alors l'angle de rotation des particules non pas en fonction du centre de la fenêtre mais en fonction de la position du curseur.

### Scale
La méthode **ScaleToSpeed()** vérifie si ScaleToSpeed est activé (si **ScaleToSpeed** vaut true). Si oui, elle modifie l'échelle de la particule selon sa vitesse. Pour conserver la forme en carré de la particule, nous devons calculer la vitesse du vecteur de déplacement de la particule. Nous employons pour cela le théorème de Pythagore (encore une fois) et obtenons le résultat désiré en fonction de la vitesse de la particule sur les axes X et Y.

### Variation / preset
**Variation1()** contient des préréglages, il modifie config.json lors de la simulation. Cette méthode a une vocation purement esthétique. Cette méthode est régie par la méthode **Variations()** qui a été rédigée avec l'intention de créer plusieurs autres presets. Elle permet la non-superposition des presets, ce qui aurait pu causer des dysfonctionnements (notamment à cause de margin et lifespan).

## 5.5 - Forme du générateur
Forme du générateur est modifiée directement dans **position.go** qui, jusque là, servait uniquement à définir la position de spawn d'une particule selon *config.General.RandomSpawn*. Désormais, si *config.General.CircleSpawn* vaut true, alors la position de spawn de la particule est décalée selon *config.General.Radius* et en fonction d'un angle généré aléatoirement. Cela nous permet de faire apparaître les particules en cercle autour du point de spawn de base (*config.General.SpawnX* & *config.General.SpawnY*). Cette partie de **DefinePosition()** contient également une vérification pour le générateur mobile, expliqué ci-après.


## 5.6 - Générateur mobile
Dans la fonction **DefinePosition()** du fichier **position.go**, si le point d'apparition aléatoire n'est pas activé (*config.General.RandomSpawn* vaut false), on vérifie si l'apparition en cercle est activée (*config.General.CircleSpawn* vaut true).

Si le point d'apparition n'est pas défini aléatoirement et que l'apparition en cercle est désactivée, alors on vérifie si le point d'apparition mobile est activé (*config.General.Mobility* vaut true). Le cas échéant, nous récupérons via la méthode **CursorPosition()** de la bibliothèque **ebiten** les coordonnées x et y du curseur de la souris. Nous définissons ensuite les coordonnées d'apparition par défaut de la particule sur les coordonnées du curseur de la souris.

Sinon, si le point d'apparition n'est pas défini aléatoirement et que l'apparition en cercle est activée, alors on vérifie si le point d'apparition mobile est activé. Si oui, alors nous effectuons les mêmes opérations que pour faire apparaître les particules sur un cercle. Cependant, au lieu d'utiliser les coordonnées du point d'apparition de base, nous utilisons les coordonnées du curseur en les récupérant grâce à **ebiten.CursorPosition()**.

## 5.7 - Modification dynamique
L'interface utilisateur (UI) permet de modifier les paramètres de la simulation en temps réel sans redémarrer le programme.

Layout : Nous avons implémenté un système de placement automatique (NewLayout) qui organise les éléments verticalement avec un espacement fixe.

Interactions : Plusieurs types d'éléments ont été créés :

Buttons : Pour activer/désactiver des fonctionnalités (booléens comme la gravité ou les collisions).

Inputs : Pour modifier des valeurs numériques (flottants comme la vitesse ou le taux d'apparition).

Actions : Des boutons déclenchant des fonctions spécifiques, comme le reset de la simulation.

Avec plus de temps, nous aurions pu modifier l'implémentation des fonctions **Add** et **New** de chaque élément ci-dessus avec des interfaces et des type assertions. Nous aurions pu alors combiner tous les **Add** et **New** de new.go en une seule fonction générique, car elles ont un code similaire mais pas le même type de retour.

## 5.8 - Optimisation de la mémoire
Afin d'optimiser la mémoire, lorsqu'une particule vient à mourir (Soit à cause du LifeSpan, soit à cause de Margin), nous employons la méthode **kill()** qui change l'état de la particule de vivante à morte (*particle.IsAlive* vaut false). Dès lors qu'une particule entre dans cet état, elle n'est plus affichée puisqu'il faut qu'une particule soit vivante pour que **Draw()** l'affiche.

## 5.9 - Optimisation de la mémoire ++
Afin d'optimiser la mémoire d'une manière encore plus efficace, nous réutilisons les particules grâce à la méthode **Recycle()**. Cette méthode agit seulement sur les particules mortes et lorsque l'accumulateur a atteint le seuil désiré. Elle assigne à une particule les paramètres d'une nouvelle particule. Elle redevient ainsi "vivante" et est à nouveau affichée. Cela permet notamment de libérer le garbage collector qui stoppe le programme à chaque utilisation.

Avec plus de temps, nous aurions pu ajouter un mécanisme de suppression définitive : si une particule reste "morte" dans la réserve pendant une durée trop longue (par exemple plus de 30 secondes sans être réutilisée), elle serait alors réellement supprimée de la liste. Cela permettrait au simulateur de libérer de l'espace et de s'adapter dynamiquement aux besoins réels de la simulation.

## 5.10 - Collisions
Pour gérer les collisions de manière fluide avec des milliers de particules, nous avons implémenté un **Quadtree**. Cette structure de données divise l'espace de jeu en zones pour n'avoir à tester les collisions qu'entre les particules proches.

### CheckForCollisions()
Cette fonction initialise le **Quadtree** à chaque mise à jour. Elle crée le noeud racine de la taille de la fenêtre et y insère toutes les particules vivantes.

### Insert()
La méthode **Insert()** ajoute une particule dans le **Quadtree**. Si un noeud contient plus de particules que sa **Capacity**, il appelle **Subdivide()** pour se diviser en quatre nœuds enfants et y répartir les particules.

### InsertToChildren()
La fonction **InsertToChildren()** tente d'insérer une particule dans l'un des quatre enfants du **Quadtree (TopLeft, TopRight, BottomLeft, BottomRight)**.

### Subdivide()
Cette méthode divise le rectangle d'un noeud en quatre zones égales. Elle crée quatre nouveaux sous-nœuds et transfère les particules du parent vers ces enfants.

### DetectCollisions()
Pour chaque particule, cette fonction définit une zone de recherche (un rectangle englobant la particule avec une marge de sécurité). Elle utilise ensuite **FindNeighbors()** pour récupérer uniquement les particules situées dans cette zone, limitant ainsi drastiquement le nombre de tests de collision.

### FindNeighbors()
Cette fonction parcourt récursivement l'arbre. Elle ignore les noeuds qui ne touchent pas la zone de recherche et renvoie la liste des particules contenues dans les noeuds qui chevauchent la zone demandée.

### ApplyBounce()
Lorsqu'une collision est confirmée, cette méthode calcule la réponse physique. Elle échange les vitesses des deux particules sur l'axe d'impact (X ou Y) et applique un léger décalage de position pour éviter que les particules ne restent "collées" l'une à l'autre au tour suivant.

### Draw()
À des fins de débogage et de visualisation, cette fonction permet de dessiner en vert les limites de chaque zone du **Quadtree** directement sur l'écran de simulation.