package analysis

import (
	"slices"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

func ticks(n int64) *int64 { return &n }

func stop(i int, dest string) model.ScheduleEntry {
	return model.ScheduleEntry{Index: i, Kind: model.EntryStop, Destination: dest, DwellTicks: ticks(400)}
}

func waypoint(i int, dest string) model.ScheduleEntry {
	return model.ScheduleEntry{Index: i, Kind: model.EntryWaypoint, Destination: dest}
}

func travel(i int, line string, includePrevious bool) model.ScheduleEntry {
	return model.ScheduleEntry{
		Index: i, Kind: model.EntrySection, LineUUID: line,
		CategoryUUID: "cat-1", IncludePrevious: includePrevious,
	}
}

func rename(i int) model.ScheduleEntry {
	return model.ScheduleEntry{Index: i, Kind: model.EntryOther, Instruction: "create:rename"}
}

func cyclic(entries ...model.ScheduleEntry) *model.Schedule {
	return &model.Schedule{Cyclic: true, Entries: entries}
}

func destinations(l model.Line) []string {
	var out []string
	for _, s := range l.Stops {
		out = append(out, s.Destination)
	}
	return out
}

func lineByUUID(t *testing.T, w *model.World, uuid string) model.Line {
	t.Helper()
	for _, l := range w.Lines {
		if l.UUID == uuid {
			return l
		}
	}
	t.Fatalf("ligne %s absente ; lignes : %v", uuid, w.Lines)
	return model.Line{}
}

// Les arrêts qui précèdent la première section appartiennent à la dernière :
// l'horaire est cyclique, le train y revient après l'avoir parcourue.
func TestStopsBeforeTheFirstSectionBelongToTheLast(t *testing.T) {
	w := &model.World{Trains: []model.Train{{
		UUID: "t1",
		Schedule: cyclic(
			stop(0, "Z"),
			travel(1, "L", false),
			stop(2, "A"),
			stop(3, "B"),
		),
	}}}
	DeriveLines(w)

	got := destinations(lineByUUID(t, w, "L"))
	if want := []string{"A", "B", "Z"}; !slices.Equal(got, want) {
		t.Errorf("desserte = %v, attendu %v", got, want)
	}
}

// Sans cycle, rien ne revient au début : les arrêts d'avant la première
// section ne sont rattachés à aucune ligne.
func TestANonCyclicScheduleDoesNotWrap(t *testing.T) {
	sch := cyclic(stop(0, "Z"), travel(1, "L", true), stop(2, "A"))
	sch.Cyclic = false
	w := &model.World{Trains: []model.Train{{UUID: "t1", Schedule: sch}}}
	DeriveLines(w)

	got := destinations(lineByUUID(t, w, "L"))
	if want := []string{"Z", "A"}; !slices.Equal(got, want) {
		t.Errorf("desserte = %v, attendu %v — seule la gare de départ revendiquée revient", got, want)
	}
}

// La gare de départ revendiquée par IncludePreviousStation rejoint la section,
// sauf si la section précédente sert déjà la même ligne : elle serait comptée
// deux fois.
func TestIncludePreviousAddsTheDepartureOnlyAcrossLines(t *testing.T) {
	w := &model.World{Trains: []model.Train{
		{UUID: "deux-lignes", Schedule: cyclic(
			travel(0, "F1", true), stop(1, "A"), stop(2, "B"),
			travel(3, "F2", true), stop(4, "C"), stop(5, "D"),
		)},
		{UUID: "une-ligne", Schedule: cyclic(
			travel(0, "L", true), stop(1, "A"), stop(2, "B"),
			travel(3, "L", true), stop(4, "C"), stop(5, "D"),
		)},
	}}
	DeriveLines(w)

	if got, want := destinations(lineByUUID(t, w, "F1")), []string{"D", "A", "B"}; !slices.Equal(got, want) {
		t.Errorf("F1 = %v, attendu %v", got, want)
	}
	if got, want := destinations(lineByUUID(t, w, "F2")), []string{"B", "C", "D"}; !slices.Equal(got, want) {
		t.Errorf("F2 = %v, attendu %v", got, want)
	}
	if got, want := destinations(lineByUUID(t, w, "L")), []string{"A", "B", "C", "D"}; !slices.Equal(got, want) {
		t.Errorf("L = %v, attendu %v : un arrêt compté deux fois", got, want)
	}
}

// Un horaire à deux lignes rattache son train aux deux.
func TestATrainServingTwoLinesIsAttachedToBoth(t *testing.T) {
	w := &model.World{Trains: []model.Train{
		{UUID: "t1", Schedule: cyclic(travel(0, "F1", false), stop(1, "A"), travel(2, "F2", false), stop(3, "B"))},
		{UUID: "t2", Schedule: cyclic(travel(0, "L", false), stop(1, "A"))},
	}}
	DeriveLines(w)

	if got := w.Trains[0].LineUUIDs; !slices.Equal(got, []string{"F1", "F2"}) {
		t.Errorf("LineUUIDs = %v, attendu [F1 F2]", got)
	}
	if got := w.Trains[1].LineUUIDs; !slices.Equal(got, []string{"L"}) {
		t.Errorf("LineUUIDs = %v, attendu [L]", got)
	}
}

// Le point de passage se lit sur le genre de l'entrée, et n'a pas de temps
// d'arrêt ; l'index d'horaire est conservé pour la jointure des temps mesurés.
func TestStopFieldsComeFromTheEntry(t *testing.T) {
	w := &model.World{Trains: []model.Train{{UUID: "t1", Schedule: cyclic(
		travel(0, "L", false), rename(1), waypoint(2, "Tunnel"), stop(3, "A"),
	)}}}
	DeriveLines(w)

	stops := lineByUUID(t, w, "L").Stops
	if len(stops) != 2 {
		t.Fatalf("%d arrêts, attendu 2", len(stops))
	}
	if !stops[0].IsWaypoint || stops[0].DwellTicks != nil || stops[0].ScheduleIndex != 2 || stops[0].Seq != 0 {
		t.Errorf("point de passage mal relevé : %+v", stops[0])
	}
	if stops[1].IsWaypoint || stops[1].DwellTicks == nil || *stops[1].DwellTicks != 400 || stops[1].Seq != 1 {
		t.Errorf("arrêt mal relevé : %+v", stops[1])
	}
}

// Une ligne Navigator reçoit sa desserte et sa catégorie sans perdre son nom ;
// une ligne citée par un horaire mais inconnue de Navigator est créée sans nom,
// d'origine Navigator puisque son UUID vient de travel_section.
func TestNavigatorLinesAreCompletedAndMissingOnesCreated(t *testing.T) {
	w := &model.World{
		Lines: []model.Line{
			{UUID: "L", Origin: model.OriginNavigator, Status: model.StatusActive, RawName: "Line A"},
			{UUID: "H", Origin: model.OriginNavigator, Status: model.StatusHistorical},
		},
		Categories: []model.LineCategory{{UUID: "cat-1", Name: "DeltaSub"}},
		Trains: []model.Train{
			{UUID: "t1", Schedule: cyclic(travel(0, "L", false), stop(1, "A"))},
			{UUID: "t2", Schedule: cyclic(travel(0, "X", false), stop(1, "B"))},
		},
	}
	DeriveLines(w)

	l := lineByUUID(t, w, "L")
	if l.RawName != "Line A" || l.Category != "DeltaSub" || len(l.Stops) != 1 {
		t.Errorf("ligne Navigator mal complétée : %+v", l)
	}
	x := lineByUUID(t, w, "X")
	if x.Origin != model.OriginNavigator || x.Status != model.StatusActive || x.RawName != "" {
		t.Errorf("ligne inconnue de Navigator mal créée : %+v", x)
	}
	if h := lineByUUID(t, w, "H"); h.Status != model.StatusHistorical || len(h.Stops) != 0 {
		t.Errorf("ligne historique modifiée : %+v", h)
	}
}

// Les horaires font foi : une ligne que le journal croyait supprimée redevient
// active dès qu'un horaire la cite.
func TestAScheduledLineIsActiveWhateverTheLogSays(t *testing.T) {
	w := &model.World{
		Lines:  []model.Line{{UUID: "L", Origin: model.OriginNavigator, Status: model.StatusHistorical}},
		Trains: []model.Train{{UUID: "t1", Schedule: cyclic(travel(0, "L", false), stop(1, "A"))}},
	}
	DeriveLines(w)

	if got := lineByUUID(t, w, "L").Status; got != model.StatusActive {
		t.Errorf("statut = %s, attendu active", got)
	}
}

// Sans section, l'horaire forme une ligne d'origine « schedule », identifiée
// par l'empreinte de sa desserte : deux trains au même horaire n'en font
// qu'une, un arrêt de plus en fait une autre.
func TestAScheduleWithoutSectionIsFingerprinted(t *testing.T) {
	same := func() *model.Schedule { return cyclic(waypoint(0, "Tunnel"), stop(1, "A"), rename(2), stop(3, "B")) }
	w := &model.World{Trains: []model.Train{
		{UUID: "t1", Schedule: same()},
		{UUID: "t2", Schedule: same()},
		{UUID: "t3", Schedule: cyclic(waypoint(0, "Tunnel"), stop(1, "A"), stop(2, "B"), stop(3, "C"))},
	}}
	DeriveLines(w)

	if len(w.Lines) != 2 {
		t.Fatalf("%d lignes, attendu 2", len(w.Lines))
	}
	if !slices.Equal(w.Trains[0].LineUUIDs, w.Trains[1].LineUUIDs) {
		t.Error("deux trains au même horaire donnent deux lignes")
	}
	if slices.Equal(w.Trains[0].LineUUIDs, w.Trains[2].LineUUIDs) {
		t.Error("un arrêt de plus ne change pas l'identifiant de la ligne")
	}
	l := lineByUUID(t, w, w.Trains[0].LineUUIDs[0])
	if l.Origin != model.OriginSchedule || l.Status != model.StatusActive {
		t.Errorf("origine %s, statut %s : attendu schedule et active", l.Origin, l.Status)
	}
}

// L'empreinte est figée : changer son calcul détacherait de leur ligne toutes
// les saisies faites sur une map sans Navigator, au premier import qui suit la
// mise à jour de l'outil.
func TestTheFingerprintIsStable(t *testing.T) {
	stops := []model.ScheduleEntry{waypoint(0, "Tunnel"), stop(1, "A")}
	if got, want := fingerprint(stops), "937d7201-fdf7-52a2-a3b1-436f9093bcf8"; got != want {
		t.Fatalf("empreinte = %s, attendu %s", got, want)
	}
	got := fingerprint(stops)
	swapped := []model.ScheduleEntry{stop(0, "Tunnel"), stop(1, "A")}
	if fingerprint(swapped) == got {
		t.Error("un point de passage devenu arrêt garde la même empreinte")
	}
}

// Un nom peut désigner plusieurs quais : le graphe du train départage, et à
// défaut — deux quais homonymes sur le graphe même du train — la gare reste non
// résolue plutôt que choisie au hasard.
func TestStationsResolveByNameThenGraph(t *testing.T) {
	w := &model.World{
		Stations: []model.Station{
			{UUID: "s-unique", Name: "Unique", GraphUUID: "g1"},
			{UUID: "s-g1", Name: "Double", GraphUUID: "g1"},
			{UUID: "s-g2", Name: "Double", GraphUUID: "g2"},
			{UUID: "s-a", Name: "Jumeau", GraphUUID: "g2"},
			{UUID: "s-b", Name: "Jumeau", GraphUUID: "g2"},
		},
		Trains: []model.Train{{UUID: "t1", GraphUUID: "g2", Schedule: cyclic(
			travel(0, "L", false), stop(1, "Unique"), stop(2, "Double"),
			stop(3, "Jumeau"), stop(4, "Absente"),
		)}},
	}
	DeriveLines(w)

	var got []string
	for _, s := range lineByUUID(t, w, "L").Stops {
		got = append(got, s.StationUUID)
	}
	if want := []string{"s-unique", "s-g2", "", ""}; !slices.Equal(got, want) {
		t.Errorf("gares résolues = %v, attendu %v", got, want)
	}
}

// Une destination à joker se résout comme un nom : un seul quai qui y répond
// sur le graphe du train la fixe, deux la laissent ouverte.
func TestWildcardDestinationsResolveLikeNames(t *testing.T) {
	w := &model.World{
		Stations: []model.Station{
			{UUID: "s-nord", Name: "Nord Quai A", GraphUUID: "g1"},
			{UUID: "s-nord-g2", Name: "Nord Quai B", GraphUUID: "g2"},
			{UUID: "s-sud-a", Name: "Sud Quai A", GraphUUID: "g1"},
			{UUID: "s-sud-b", Name: "Sud Quai B", GraphUUID: "g1"},
			{UUID: "s-star", Name: "Port*", GraphUUID: "g1"},
		},
		Trains: []model.Train{{UUID: "t1", GraphUUID: "g1", Schedule: cyclic(
			travel(0, "L", false), stop(1, "Nord*"), stop(2, "Sud*"),
			stop(3, "*Quai A"), stop(4, "nord*"), stop(5, "Port*"),
		)}},
	}
	DeriveLines(w)

	var got []string
	for _, s := range lineByUUID(t, w, "L").Stops {
		got = append(got, s.StationUUID)
	}
	if want := []string{"s-nord", "", "", "", "s-star"}; !slices.Equal(got, want) {
		t.Errorf("gares résolues = %v, attendu %v", got, want)
	}
}

// La desserte d'une ligne est prise sur le train de plus petit UUID, pour ne
// pas dépendre de l'ordre du fichier.
func TestTheDesserteDoesNotDependOnFileOrder(t *testing.T) {
	w := &model.World{Trains: []model.Train{
		{UUID: "t2", Schedule: cyclic(travel(0, "L", false), stop(1, "B"))},
		{UUID: "t1", Schedule: cyclic(travel(0, "L", false), stop(1, "A"))},
	}}
	DeriveLines(w)

	if got := destinations(lineByUUID(t, w, "L")); !slices.Equal(got, []string{"A"}) {
		t.Errorf("desserte = %v, attendu celle de t1", got)
	}
}

// Un train sans horaire n'est rattaché à rien, et ne crée aucune ligne.
func TestATrainWithoutScheduleIsLeftAlone(t *testing.T) {
	w := &model.World{Trains: []model.Train{{UUID: "t1"}}}
	DeriveLines(w)

	if len(w.Lines) != 0 || w.Trains[0].LineUUIDs != nil {
		t.Errorf("lignes %v, rattachement %v : attendu rien", w.Lines, w.Trains[0].LineUUIDs)
	}
}

// Une section sans ligne ne verse ses arrêts dans aucune ligne, et n'empêche pas
// le train de se rattacher aux autres sections de son horaire.
func TestASectionWithoutLineAttachesNothing(t *testing.T) {
	w := &model.World{Trains: []model.Train{{UUID: "t1", Schedule: cyclic(
		travel(0, "L", false), stop(1, "A"),
		travel(2, "", false), stop(3, "Dépôt"),
	)}}}
	DeriveLines(w)

	if len(w.Lines) != 1 {
		t.Fatalf("%d lignes, attendu 1 : une section sans ligne en a créé une", len(w.Lines))
	}
	if got := destinations(lineByUUID(t, w, "L")); !slices.Equal(got, []string{"A"}) {
		t.Errorf("desserte de L = %v, attendu [A]", got)
	}
	if got := w.Trains[0].LineUUIDs; !slices.Equal(got, []string{"L"}) {
		t.Errorf("LineUUIDs = %v, attendu [L]", got)
	}
}

// Une ligne que Navigator déclare et qu'aucun horaire n'emploie reste active :
// elle n'est pas supprimée, peut-être en cours de construction. C'est un
// signalement « ligne sans train », pas un passage en historique.
func TestAnUnscheduledNavigatorLineStaysActive(t *testing.T) {
	w := &model.World{
		Lines:  []model.Line{{UUID: "L", Origin: model.OriginNavigator, Status: model.StatusActive}},
		Trains: []model.Train{{UUID: "t1", Schedule: cyclic(travel(0, "X", false), stop(1, "A"))}},
	}
	DeriveLines(w)

	if l := lineByUUID(t, w, "L"); l.Status != model.StatusActive || len(l.Stops) != 0 {
		t.Errorf("ligne sans horaire = %+v, attendu active et sans desserte", l)
	}
}
