package model

// RuleFamily is one of the three rule families of a network (plan, lot 3).
type RuleFamily string

const (
	FamilyStation  RuleFamily = "station"
	FamilyTrack    RuleFamily = "track"
	FamilyTransfer RuleFamily = "transfer"
)

// Severity is how a broken rule is reported. Une règle non respectée n'est
// jamais bloquante : la décision reste au joueur (plan, lot 3).
type Severity string

const (
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

// Network is a player-defined grouping of lines (Métro, Intercité, Fret).
type Network struct {
	ID    int64
	Name  string
	Color string
	Rules []Rule
}

// Rule is one rule of a network. La liste définitive étant fixée au démarrage du
// lot 3, Key et Param restent libres : on n'anticipe pas une liste qu'il faudrait
// migrer.
type Rule struct {
	ID       int64
	Family   RuleFamily
	Key      string
	Param    string
	Severity Severity
	Enabled  bool
}
