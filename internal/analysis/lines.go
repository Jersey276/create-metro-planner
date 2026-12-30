package analysis

import (
	"crypto/sha1"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// DeriveLines builds the lines' desserte from the trains' schedules, and attaches
// every train to the lines its schedule serves.
//
// Les lignes déjà présentes dans w (celles de Navigator) reçoivent leurs arrêts
// et leur catégorie ; une ligne citée par un horaire et inconnue de Navigator
// est ajoutée sans nom. Un horaire sans aucune section devient une ligne
// d'origine « schedule », identifiée par l'empreinte de sa desserte.
//
// Une ligne Navigator qu'aucun horaire n'emploie garde son statut : déclarée
// mais sans train, elle n'est pas supprimée pour autant.
func DeriveLines(w *model.World) {
	d := deriver{
		stations:   indexStations(w.Stations),
		categories: map[string]string{},
		lines:      map[string]int{},
		built:      map[string]bool{},
		w:          w,
	}
	for _, c := range w.Categories {
		d.categories[c.UUID] = c.Name
	}
	for i, l := range w.Lines {
		d.lines[l.UUID] = i
	}

	// Les trains d'une ligne partagent le même horaire : la
	// desserte est prise sur le premier dans l'ordre des UUID, pour qu'elle ne
	// dépende pas de l'ordre du fichier.
	for _, i := range byUUID(w.Trains) {
		d.attach(&w.Trains[i])
	}
}

// byUUID returns the trains' indexes in UUID order.
func byUUID(trains []model.Train) []int {
	order := make([]int, len(trains))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		return strings.Compare(trains[a].UUID, trains[b].UUID)
	})
	return order
}

// referenceTrains maps each line to the train its desserte was read on.
func referenceTrains(trains []model.Train) map[string]*model.Train {
	out := map[string]*model.Train{}
	for _, i := range byUUID(trains) {
		for _, l := range trains[i].LineUUIDs {
			if _, ok := out[l]; !ok {
				out[l] = &trains[i]
			}
		}
	}
	return out
}

type deriver struct {
	stations   *stationIndex
	categories map[string]string
	lines      map[string]int // UUID → index dans w.Lines
	built      map[string]bool
	w          *model.World
}

// section is the run of a schedule between two travel_section instructions.
type section struct {
	line     string
	category string
	// Arrêt précédant l'instruction, quand la section le revendique comme gare
	// de départ.
	previous *model.ScheduleEntry
	stops    []model.ScheduleEntry
}

func (d *deriver) attach(t *model.Train) {
	if t.Schedule == nil {
		return
	}
	secs, origin := splitSections(t.Schedule)
	if len(secs) == 0 {
		return
	}

	var served []string
	for _, s := range secs {
		if s.line != "" && !slices.Contains(served, s.line) {
			served = append(served, s.line)
		}
	}
	t.LineUUIDs = served

	for _, uuid := range served {
		if d.built[uuid] {
			continue
		}
		d.built[uuid] = true
		l := d.line(uuid, origin)
		l.Status = model.StatusActive
		l.Stops = d.stopsOf(uuid, secs, t.GraphUUID)
		if l.Category == "" {
			l.Category = d.categoryOf(uuid, secs)
		}
	}
}

// line returns the line with this UUID, creating it if Navigator did not declare it.
func (d *deriver) line(uuid string, origin model.LineOrigin) *model.Line {
	if i, ok := d.lines[uuid]; ok {
		return &d.w.Lines[i]
	}
	d.w.Lines = append(d.w.Lines, model.Line{UUID: uuid, Origin: origin})
	d.lines[uuid] = len(d.w.Lines) - 1
	return &d.w.Lines[len(d.w.Lines)-1]
}

// stopsOf lists, in schedule order, the stops of the sections serving a line.
//
// La gare de départ revendiquée par IncludePreviousStation n'est ajoutée que si
// la ligne ne la dessert pas déjà par une autre de ses sections : la compter
// deux fois doublerait un arrêt.
func (d *deriver) stopsOf(uuid string, secs []section, graph string) []model.LineStop {
	served := map[int]bool{}
	for _, s := range secs {
		if s.line == uuid {
			for _, e := range s.stops {
				served[e.Index] = true
			}
		}
	}
	var out []model.LineStop
	add := func(e model.ScheduleEntry) {
		out = append(out, model.LineStop{
			Seq:           len(out),
			StationUUID:   d.resolve(e.Destination, graph),
			Destination:   e.Destination,
			IsWaypoint:    e.Kind == model.EntryWaypoint,
			DwellTicks:    e.DwellTicks,
			ScheduleIndex: e.Index,
		})
	}
	for _, s := range secs {
		if s.line != uuid {
			continue
		}
		if s.previous != nil && !served[s.previous.Index] {
			served[s.previous.Index] = true
			add(*s.previous)
		}
		for _, e := range s.stops {
			add(e)
		}
	}
	return out
}

func (d *deriver) categoryOf(uuid string, secs []section) string {
	for _, s := range secs {
		if s.line == uuid && s.category != "" {
			return d.categories[s.category]
		}
	}
	return ""
}

// resolve finds the station a destination names, or "" when it is not unique.
//
// Un nom peut désigner plusieurs quais : Create envoie alors le train vers celui
// qu'il peut atteindre. Le graphe du train départage ; s'il ne suffit pas, la
// gare reste non résolue plutôt que choisie au hasard.
func (d *deriver) resolve(name, graph string) string {
	if s := resolveStation(d.stations, name, graph); s != nil {
		return s.UUID
	}
	return ""
}

func resolveStation(stations *stationIndex, name, graph string) *model.Station {
	if p := platforms(stations, name, graph); len(p) == 1 {
		return &p[0]
	}
	return nil
}

// platforms lists the platforms a train may be sent to for a destination: the
// only one of that name, or else those on the train's graph.
func platforms(stations *stationIndex, name, graph string) []model.Station {
	candidates := stations.candidates(name)
	if len(candidates) == 1 {
		return candidates
	}
	var out []model.Station
	for _, s := range candidates {
		if s.GraphUUID == graph {
			out = append(out, s)
		}
	}
	return out
}

type stationIndex struct {
	byName  map[string][]model.Station
	all     []model.Station
	matches map[string][]model.Station
}

func indexStations(stations []model.Station) *stationIndex {
	idx := &stationIndex{
		byName:  make(map[string][]model.Station, len(stations)),
		all:     stations,
		matches: map[string][]model.Station{},
	}
	for _, s := range stations {
		idx.byName[s.Name] = append(idx.byName[s.Name], s)
	}
	return idx
}

// candidates lists the platforms a destination reaches, read as Create does:
// « * » stands for any run of characters, the rest must match exactly, case
// included.
func (idx *stationIndex) candidates(destination string) []model.Station {
	if !strings.Contains(destination, "*") {
		return idx.byName[destination]
	}
	if m, ok := idx.matches[destination]; ok {
		return m
	}
	parts := strings.Split(destination, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	re := regexp.MustCompile("^" + strings.Join(parts, ".*") + "$")
	var m []model.Station
	for _, s := range idx.all {
		if re.MatchString(s.Name) {
			m = append(m, s)
		}
	}
	idx.matches[destination] = m
	return m
}

// splitSections cuts a schedule into sections, one per travel_section.
//
// Un horaire cyclique reprend au début une fois terminé : les arrêts qui
// précèdent la première section appartiennent donc à la dernière. Un horaire
// sans aucune section forme une seule section, dont la ligne est l'empreinte de
// sa desserte.
func splitSections(s *model.Schedule) ([]section, model.LineOrigin) {
	var starts []int
	for i, e := range s.Entries {
		if e.Kind == model.EntrySection {
			starts = append(starts, i)
		}
	}
	if len(starts) == 0 {
		stops := stopEntries(s.Entries)
		if len(stops) == 0 {
			return nil, ""
		}
		return []section{{line: fingerprint(stops), stops: stops}}, model.OriginSchedule
	}

	secs := make([]section, len(starts))
	for k, p := range starts {
		end := len(s.Entries)
		if k+1 < len(starts) {
			end = starts[k+1]
		}
		head := s.Entries[p]
		secs[k] = section{
			line:     head.LineUUID,
			category: head.CategoryUUID,
			stops:    stopEntries(s.Entries[p+1 : end]),
		}
		if head.IncludePrevious {
			secs[k].previous = previousStop(s, p)
		}
	}
	if s.Cyclic {
		last := &secs[len(secs)-1]
		last.stops = append(last.stops, stopEntries(s.Entries[:starts[0]])...)
	}
	return secs, model.OriginNavigator
}

// previousStop returns the last stop before index p, wrapping if the schedule is cyclic.
func previousStop(s *model.Schedule, p int) *model.ScheduleEntry {
	n := len(s.Entries)
	for k := 1; k < n; k++ {
		i := p - k
		if i < 0 {
			if !s.Cyclic {
				return nil
			}
			i += n
		}
		if e := s.Entries[i]; isStop(e) {
			return &e
		}
	}
	return nil
}

func stopEntries(entries []model.ScheduleEntry) []model.ScheduleEntry {
	var out []model.ScheduleEntry
	for _, e := range entries {
		if isStop(e) {
			out = append(out, e)
		}
	}
	return out
}

func isStop(e model.ScheduleEntry) bool {
	return e.Kind == model.EntryStop || e.Kind == model.EntryWaypoint
}

// fingerprint derives a stable UUID from the desserte of a schedule.
//
// Deux trains au même horaire donnent la même ligne ; modifier l'horaire en jeu
// en crée une nouvelle, et la saisie de l'ancienne devient un conflit à
// rattacher. Forme d'un UUID version 5 pour se ranger avec ceux de la
// sauvegarde.
func fingerprint(stops []model.ScheduleEntry) string {
	h := sha1.New()
	h.Write([]byte("create-metro-planner/schedule\n"))
	for _, e := range stops {
		_, _ = fmt.Fprintf(h, "%s\x00%s\n", e.Kind, e.Destination)
	}
	b := h.Sum(nil)[:16]
	b[6] = b[6]&0x0f | 0x50
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
