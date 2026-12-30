package analysis

import (
	"container/heap"
	"math"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// LegLengths fills, for every line stop, the track length from the previous
// entry of the schedule it was read on.
//
// La longueur se calcule sur l'horaire entier du train de référence, et non sur
// la seule desserte de la ligne : l'entrée qui précède le premier arrêt d'une
// section appartient souvent à une autre ligne du même horaire. Elle reste nulle
// quand aucun quai ne répond à l'une des deux destinations, ou qu'aucun parcours
// ne les relie.
func LegLengths(w *model.World) {
	net := newNetwork(w.Edges)
	stations := indexStations(w.Stations)
	legs := map[*model.Train]map[int]*float64{}
	ref := referenceTrains(w.Trains)
	for i := range w.Lines {
		l := &w.Lines[i]
		t, ok := ref[l.UUID]
		if !ok || t.Schedule == nil {
			continue
		}
		if legs[t] == nil {
			legs[t] = net.legsOf(t, stations)
		}
		for j := range l.Stops {
			l.Stops[j].LegLength = legs[t][l.Stops[j].ScheduleIndex]
		}
	}
}

// legsOf measures each leg of a schedule, keyed by the index of its arrival entry.
//
// Le premier arrêt d'un horaire non cyclique n'a pas de trajet d'approche.
// Quand une destination désigne plusieurs quais, la longueur est le plus court
// des parcours entre quais candidats, comme le reste de l'estimation un
// minorant : une moyenne compterait un homonyme lointain que le train ne prend
// pas.
func (n *network) legsOf(t *model.Train, stations *stationIndex) map[int]*float64 {
	stops := stopEntries(t.Schedule.Entries)
	out := map[int]*float64{}
	for k, e := range stops {
		prev := k - 1
		if prev < 0 {
			if !t.Schedule.Cyclic || len(stops) < 2 {
				continue
			}
			prev = len(stops) - 1
		}
		from := platforms(stations, stops[prev].Destination, t.GraphUUID)
		to := platforms(stations, e.Destination, t.GraphUUID)
		if d, ok := n.shortestDistance(from, to); ok {
			out[e.Index] = &d
		}
	}
	return out
}

func (n *network) shortestDistance(from, to []model.Station) (float64, bool) {
	best, found := 0.0, false
	for _, a := range from {
		for _, b := range to {
			if a.Track == nil || b.Track == nil {
				continue
			}
			if d, ok := n.distance(*a.Track, *b.Track); ok && (!found || d < best) {
				best, found = d, true
			}
		}
	}
	return best, found
}

// minTurnCos bounds the angle between two consecutive edges a train may chain.
//
// Create refuse de rebrousser par un aiguillage. Seules les cordes des tronçons
// sont connues, pas leurs tangentes : une corde de courbe s'écarte d'au plus 45°
// de la tangente, donc deux tronçons enchaînés font au plus 90° entre leurs
// cordes, et un rebroussement au moins 135°. Le seuil, à 112,5°, passe entre les
// deux.
var minTurnCos = math.Cos(112.5 * math.Pi / 180)

// network is the track graph as directed arcs, both ways along every edge.
type network struct {
	arcs  []arc
	out   map[model.Position][]int
	index map[[2]model.Position]int
}

type arc struct {
	from, to model.Position
	length   float64
}

func newNetwork(edges []model.TrackEdge) *network {
	n := &network{
		out:   map[model.Position][]int{},
		index: make(map[[2]model.Position]int, 2*len(edges)),
	}
	for _, e := range edges {
		n.add(arc{e.From, e.To, e.Length})
		n.add(arc{e.To, e.From, e.Length})
	}
	return n
}

func (n *network) add(a arc) {
	i := len(n.arcs)
	n.out[a.from] = append(n.out[a.from], i)
	n.index[[2]model.Position{a.from, a.to}] = i
	n.arcs = append(n.arcs, a)
}

// distance is the shortest track length from src to dst, without reversing.
//
// Le train part dans l'un ou l'autre sens : son sens réel au départ n'est pas
// connu, ce qui fait de la longueur un minorant quand il devrait faire demi-tour
// par une boucle.
func (n *network) distance(src, dst model.TrackLocation) (float64, bool) {
	fwd, ok := n.index[[2]model.Position{src.From, src.To}]
	if !ok {
		return 0, false
	}
	back := n.index[[2]model.Position{src.To, src.From}]
	d, ok := n.index[[2]model.Position{dst.From, dst.To}]
	if !ok {
		return 0, false
	}
	srcLen, dstLen := n.arcs[fwd].length, n.arcs[d].length
	// Create mesure le décalage le long de la courbe, plus longue que la corde
	// dont on connaît la longueur.
	p := max(0, min(src.Offset, srcLen))
	q := max(0, min(dst.Offset, dstLen))
	switch {
	case src.From == dst.From && src.To == dst.To:
		return math.Abs(p - q), true
	case src.From == dst.To && src.To == dst.From:
		return math.Abs(p - (dstLen - q)), true
	}

	// Une entrée vaut un arc parcouru jusqu'à son extrémité, ou l'arrivée (-1).
	best := map[int]float64{}
	pq := &queue{}
	for _, e := range []entry{{srcLen - p, fwd}, {p, back}} {
		best[e.arc] = e.cost
		heap.Push(pq, e)
	}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(entry)
		if cur.arc < 0 {
			return cur.cost, true
		}
		if cur.cost > best[cur.arc] {
			continue
		}
		in := n.arcs[cur.arc]
		for _, i := range n.out[in.to] {
			next := n.arcs[i]
			if next.to == in.from || !smooth(in, next) {
				continue
			}
			switch {
			case next.from == dst.From && next.to == dst.To:
				heap.Push(pq, entry{cur.cost + q, -1})
				continue
			case next.from == dst.To && next.to == dst.From:
				heap.Push(pq, entry{cur.cost + dstLen - q, -1})
				continue
			}
			cost := cur.cost + next.length
			if old, seen := best[i]; !seen || cost < old {
				best[i] = cost
				heap.Push(pq, entry{cost, i})
			}
		}
	}
	return 0, false
}

func smooth(a, b arc) bool {
	ax, ay, az := float64(a.to.X-a.from.X), float64(a.to.Y-a.from.Y), float64(a.to.Z-a.from.Z)
	bx, by, bz := float64(b.to.X-b.from.X), float64(b.to.Y-b.from.Y), float64(b.to.Z-b.from.Z)
	na := math.Sqrt(ax*ax + ay*ay + az*az)
	nb := math.Sqrt(bx*bx + by*by + bz*bz)
	if na == 0 || nb == 0 {
		return true
	}
	return (ax*bx+ay*by+az*bz)/(na*nb) >= minTurnCos
}

type entry struct {
	cost float64
	arc  int
}

type queue []entry

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(entry)) }
func (q *queue) Pop() any {
	old := *q
	e := old[len(old)-1]
	*q = old[:len(old)-1]
	return e
}
