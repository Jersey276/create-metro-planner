package model

// CarriageRole is the role of one carriage, deduced then correctable by hand.
type CarriageRole string

const (
	RoleLocomotive     CarriageRole = "locomotive"
	RoleDrivingTrailer CarriageRole = "driving_trailer"
	RolePassenger      CarriageRole = "passenger"
	RoleBaggage        CarriageRole = "baggage"
	RoleFreight        CarriageRole = "freight"
	RoleTechnical      CarriageRole = "technical"
)

// PickupType is how an electric train draws power.
type PickupType string

const (
	PickupPantograph PickupType = "pantograph"
	PickupShoe       PickupType = "shoe"
)

// Train is a Create train.
//
// Electric se déduit du CONTENU des champs CEE* et jamais de leur présence :
// Electro Energetics les écrit dans les trains de Create même sur une map où il
// n'est pas utilisé.
type Train struct {
	UUID      string
	Name      string
	GraphUUID string
	// Une par section de l'horaire, qui peut en desservir plusieurs.
	LineUUIDs       []string
	Schedule        *Schedule // nil pour un train sans horaire
	Length          float64
	CarriageSpacing float64
	MaxSpeed        float64
	Backwards       bool
	DoubleEnded     bool
	IsHandcar       bool
	AutoDriven      bool // par blaze burner conducteur
	Electric        bool
	PickupType      PickupType
	Carriages       []Carriage
}

// Carriage is one carriage of a train.
type Carriage struct {
	Position int
	// Vide quand rien ne permet de le déduire : « technique » ne se pose qu'à la
	// main.
	Role        CarriageRole
	HasControls bool
	// Blocs-sièges posés, siège du conducteur compris.
	Seats int
	// Seats moins le siège du conducteur, posé par analysis.DeduceRoles.
	PassengerSeats   int
	StorageSlots     int
	HasElectricMotor bool
	// Empattement, soit la distance entre les deux bogies, et NON la longueur
	// hors tout du wagon, qui exigerait de parcourir sa contraption.
	Wheelbase float64
}

// Composition groups trains sharing the same structure. Elle n'existe pas dans
// la sauvegarde : elle est déduite, et son identifiant est réattribué à chaque
// import. Signature est donc la clé de rattachement des données saisies.
type Composition struct {
	Signature string
	Carriages int
	Seats     int
	Freight   int
}
