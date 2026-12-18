package model

// CarriageRole is the role of one carriage, deduced then correctable by hand
// (plan, lot 2).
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
type Train struct {
	UUID            string
	Name            string
	GraphUUID       string
	LineUUID        string
	Length          float64
	CarriageSpacing float64
	MaxSpeed        float64
	Backwards       bool
	DoubleEnded     bool
	IsHandcar       bool
	// AutoDriven : conduite automatique, par blaze burner conducteur.
	AutoDriven bool
	// Electric se déduit du CONTENU des champs CEE* et jamais de leur présence :
	// Electro Energetics les écrit dans les trains de Create même sur une map où
	// il n'est pas utilisé (F1 §7, décision D-03).
	Electric   bool
	PickupType PickupType
	Carriages  []Carriage
}

// Carriage is one carriage of a train.
type Carriage struct {
	Position    int
	Role        CarriageRole
	HasControls bool
	// Seats et StorageSlots ne sont pas des champs de la sauvegarde : ils
	// exigent de parcourir Entity/Contraption bloc par bloc. C'est le travail le
	// plus lourd du lot 2 sur le volet capacité (F1 §7).
	Seats            int
	StorageSlots     int
	HasElectricMotor bool
	// Wheelbase est l'empattement : la distance entre les deux bogies du wagon,
	// portée par Carriages[]/Spacing. Ce n'est PAS la longueur hors tout du
	// wagon, qui exigerait de parcourir sa contraption (lot 2) — le nommer
	// Length laissait croire le contraire.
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
