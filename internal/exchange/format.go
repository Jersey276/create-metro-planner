package exchange

// FormatVersion is the exchange file's own version, written to sync_export.
//
// Distincte de celle du schéma : un fichier peut rester lisible alors que la base
// a migré, et inversement. Elle change quand la FORME du fichier change d'une
// manière qu'une version antérieure ne saurait relire.
const FormatVersion = 2

// OldestFormatVersion is the oldest version this tool still reads.
//
// La version 2 n'a fait qu'ajouter un champ facultatif : un fichier de version 1
// en est un de version 2 sans ce champ, et reste donc relisible tel quel.
const OldestFormatVersion = 1

// File is a whole exchange file.
//
// L'ordre des champs est celui du fichier écrit : la version d'abord, pour qu'un
// lecteur humain sache tout de suite à quoi il a affaire.
type File struct {
	FormatVersion int `yaml:"version_format"`
	// Horodatage de l'export, informatif. Ignoré au réimport : c'est le fichier
	// qui compte, pas la date qu'il s'attribue.
	ExportedAt string    `yaml:"exporte_le,omitempty"`
	Networks   []Network `yaml:"reseaux,omitempty"`
	Lines      []Line    `yaml:"lignes,omitempty"`
	Stations   []Station `yaml:"gares,omitempty"`
	Prefixes   []Prefix  `yaml:"prefixes,omitempty"`
	Groups     []Group   `yaml:"groupes_de_quais,omitempty"`
	Trains     []Train   `yaml:"rames,omitempty"`
	Compos     []Compo   `yaml:"compositions,omitempty"`
}

// Network gathers what hangs off one network: its rules and its stations.
//
// Les règles et les gares sont imbriquées plutôt que listées à part avec un
// network_id : c'est ce qui permet de déplacer un réseau entier d'un fichier à
// l'autre sans renuméroter quoi que ce soit.
type Network struct {
	Name     string   `yaml:"nom"`
	Color    string   `yaml:"couleur,omitempty"`
	Notes    string   `yaml:"notes,omitempty"`
	Rules    []Rule   `yaml:"regles,omitempty"`
	Stations []string `yaml:"gares,omitempty"` // UUID
}

// Rule is one check applied to a network.
type Rule struct {
	Family   string `yaml:"famille"` // station, track, transfer
	Key      string `yaml:"cle"`
	Param    string `yaml:"parametre,omitempty"`
	Severity string `yaml:"severite"` // info, warning, error
	// Pointeur : une règle absente du fichier et une règle explicitement
	// désactivée ne disent pas la même chose, et le défaut du schéma est « activée ».
	Enabled *bool `yaml:"activee,omitempty"`
}

// Line carries a line's displayed name and colour.
type Line struct {
	UUID    string `yaml:"uuid"`
	Name    string `yaml:"nom,omitempty"`
	Color   string `yaml:"couleur,omitempty"`
	Network string `yaml:"reseau,omitempty"` // nom, non identifiant
	Notes   string `yaml:"notes,omitempty"`
}

// Station is a station whose type the player forced.
type Station struct {
	UUID  string `yaml:"uuid"`
	Type  string `yaml:"type_force"`
	Notes string `yaml:"notes,omitempty"`
}

// Prefix is the naming convention of one station type.
type Prefix struct {
	Type   string `yaml:"type"`
	Prefix string `yaml:"prefixe"`
}

// Group is a hand-made grouping of platforms.
type Group struct {
	Name    string   `yaml:"nom"`
	Members []Member `yaml:"quais,omitempty"`
}

// Member is one platform of a group.
type Member struct {
	UUID  string `yaml:"uuid"`
	Label string `yaml:"etiquette,omitempty"`
}

// Train carries what the player entered on one train: its maximum speed and
// the carriage roles they corrected.
type Train struct {
	UUID string `yaml:"uuid"`
	// En blocs par seconde. Pointeur : une vitesse absente n'est pas une
	// vitesse nulle, que le schéma refuse.
	MaxSpeed  *float64   `yaml:"vitesse_max,omitempty"`
	Carriages []Carriage `yaml:"voitures,omitempty"`
}

// Carriage is one corrected carriage role.
type Carriage struct {
	Position int    `yaml:"position"`
	Role     string `yaml:"role"`
}

// Compo names a composition and its liveries.
type Compo struct {
	Signature string   `yaml:"signature"`
	Name      string   `yaml:"nom,omitempty"`
	Notes     string   `yaml:"notes,omitempty"`
	Liveries  []Livery `yaml:"livrees,omitempty"`
}

// Livery is one livery of a composition.
type Livery struct {
	Name  string `yaml:"nom"`
	Color string `yaml:"couleur,omitempty"`
}
