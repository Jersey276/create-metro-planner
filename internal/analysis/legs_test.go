package analysis

import (
	"math"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

func pos(x, z int) model.Position { return model.Position{X: x, Z: z} }

func edge(a, b model.Position) model.TrackEdge {
	return model.TrackEdge{From: a, To: b, Length: math.Hypot(float64(b.X-a.X), float64(b.Z-a.Z))}
}

// Une voie droite d'ouest en est, et un aiguillage en (10, 0) dont la branche
// part vers le nord-est.
func switchNetwork() *network {
	return newNetwork([]model.TrackEdge{
		edge(pos(0, 0), pos(10, 0)),
		edge(pos(10, 0), pos(20, 0)),
		edge(pos(20, 0), pos(30, 0)),
		edge(pos(10, 0), pos(20, 10)),
	})
}

func at(from, to model.Position, offset float64) model.TrackLocation {
	return model.TrackLocation{From: from, To: to, Offset: offset}
}

func TestDistanceFollowsTheTrack(t *testing.T) {
	n := switchNetwork()
	a := at(pos(0, 0), pos(10, 0), 5)
	b := at(pos(30, 0), pos(20, 0), 5) // décompté depuis l'autre extrémité
	c := at(pos(10, 0), pos(20, 10), 2)

	for _, tc := range []struct {
		name     string
		src, dst model.TrackLocation
		want     float64
	}{
		{"le long de la voie droite", a, b, 20},
		{"dans l'autre sens", b, a, 20},
		{"par l'aiguillage, en prenant la branche", a, c, 7},
		{"sur un même tronçon", a, at(pos(10, 0), pos(0, 0), 1), 4},
	} {
		got, ok := n.distance(tc.src, tc.dst)
		if !ok || math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s : %v (%v), attendu %v", tc.name, got, ok, tc.want)
		}
	}
}

// Venir de l'est et repartir sur la branche demanderait de rebrousser à
// l'aiguillage, ce qu'un train Create ne fait pas.
func TestDistanceNeverReversesThroughASwitch(t *testing.T) {
	n := switchNetwork()
	b := at(pos(20, 0), pos(30, 0), 5)
	c := at(pos(10, 0), pos(20, 10), 2)
	if got, ok := n.distance(b, c); ok {
		t.Errorf("parcours trouvé, de longueur %v, en rebroussant à l'aiguillage", got)
	}
}

func TestDistanceNeedsAKnownEdge(t *testing.T) {
	n := switchNetwork()
	off := at(pos(100, 0), pos(110, 0), 1)
	if _, ok := n.distance(off, at(pos(0, 0), pos(10, 0), 1)); ok {
		t.Error("parcours trouvé depuis un tronçon absent du graphe")
	}
}

// Chaque arrêt reçoit la longueur du trajet qui y mène ; l'horaire étant
// cyclique, le premier vient du dernier. Une gare introuvable laisse le trajet
// qui y mène et celui qui en part sans longueur.
func TestLegLengthsFollowTheSchedule(t *testing.T) {
	w := &model.World{
		Edges: []model.TrackEdge{
			edge(pos(0, 0), pos(10, 0)), edge(pos(10, 0), pos(20, 0)), edge(pos(20, 0), pos(30, 0)),
		},
		Stations: []model.Station{
			{UUID: "a", Name: "A", Track: &model.TrackLocation{From: pos(0, 0), To: pos(10, 0), Offset: 5}},
			{UUID: "b", Name: "B", Track: &model.TrackLocation{From: pos(20, 0), To: pos(30, 0), Offset: 5}},
		},
		Trains: []model.Train{{UUID: "t1", Schedule: cyclic(stop(0, "A"), rename(1), stop(2, "B"), stop(3, "Nulle part"))}},
	}
	DeriveLines(w)
	LegLengths(w)

	got := map[string]*float64{}
	for _, s := range w.Lines[0].Stops {
		got[s.Destination] = s.LegLength
	}
	if got["B"] == nil || *got["B"] != 20 {
		t.Errorf("A → B : %v, attendu 20", got["B"])
	}
	if got["Nulle part"] != nil || got["A"] != nil {
		t.Errorf("trajets vers et depuis une gare introuvable : %v et %v, attendu nil",
			got["Nulle part"], got["A"])
	}
}

// Deux quais homonymes sur le graphe du train : la gare reste ouverte, mais le
// trajet prend le plus proche, et non la moyenne qui compterait le lointain.
func TestAHomonymLegTakesTheNearestPlatform(t *testing.T) {
	w := &model.World{
		Edges: []model.TrackEdge{
			edge(pos(0, 0), pos(10, 0)), edge(pos(10, 0), pos(20, 0)), edge(pos(20, 0), pos(1000, 0)),
		},
		Stations: []model.Station{
			{UUID: "a", Name: "A", GraphUUID: "g", Track: &model.TrackLocation{From: pos(0, 0), To: pos(10, 0), Offset: 5}},
			{UUID: "b-near", Name: "B", GraphUUID: "g", Track: &model.TrackLocation{From: pos(10, 0), To: pos(20, 0), Offset: 5}},
			{UUID: "b-far", Name: "B", GraphUUID: "g", Track: &model.TrackLocation{From: pos(20, 0), To: pos(1000, 0), Offset: 970}},
		},
		Trains: []model.Train{{UUID: "t1", GraphUUID: "g", Schedule: cyclic(stop(0, "A"), stop(1, "B"))}},
	}
	DeriveLines(w)
	LegLengths(w)

	b := w.Lines[0].Stops[1]
	if b.StationUUID != "" {
		t.Errorf("gare de B = %q, attendu aucune : deux quais y répondent", b.StationUUID)
	}
	if b.LegLength == nil || *b.LegLength != 10 {
		t.Errorf("A → B : %v, attendu 10, vers le quai le plus proche", b.LegLength)
	}
}

func TestAWildcardLegHasALength(t *testing.T) {
	w := &model.World{
		Edges: []model.TrackEdge{edge(pos(0, 0), pos(10, 0)), edge(pos(10, 0), pos(20, 0))},
		Stations: []model.Station{
			{UUID: "a", Name: "Gare A", Track: &model.TrackLocation{From: pos(0, 0), To: pos(10, 0), Offset: 5}},
			{UUID: "b", Name: "Port B", Track: &model.TrackLocation{From: pos(10, 0), To: pos(20, 0), Offset: 5}},
		},
		Trains: []model.Train{{UUID: "t1", Schedule: cyclic(stop(0, "Gare*"), stop(1, "Port*"))}},
	}
	DeriveLines(w)
	LegLengths(w)

	if l := w.Lines[0].Stops[1].LegLength; l == nil || *l != 10 {
		t.Errorf("Gare* → Port* : %v, attendu 10", l)
	}
}

// Deux nœuds distants d'un demi-bloc tombent sur la même position en blocs :
// le graphe doit les distinguer, faute de quoi deux voies sans lien se
// rejoindraient.
func TestHalfBlockApartNodesStayApart(t *testing.T) {
	n := newNetwork([]model.TrackEdge{
		{From: pos(-1, 0), To: pos(-21, 0), Length: 10},
		{From: pos(1, 0), To: pos(21, 0), Length: 10},
	})
	if d, ok := n.distance(at(pos(-1, 0), pos(-21, 0), 5), at(pos(1, 0), pos(21, 0), 5)); ok {
		t.Errorf("distance entre deux voies sans lien = %v, attendu aucune", d)
	}
}
