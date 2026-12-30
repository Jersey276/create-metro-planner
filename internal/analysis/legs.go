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
// quand l'une des deux gares n'est pas résolue, ou qu'aucun parcours ne les relie.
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
func (n *network) legsOf(t *model.Train, stations map[string][]model.Station) map[int]*float64 {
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
		from := resolveStation(stations, stops[prev].Destination, t.GraphUUID)
		to := resolveStation(stations, e.Destination, t.GraphUUID)
		if from == nil || to == nil || from.Track == nil || to.Track == nil {
			continue
		}
		if d, ok := n.distance(*from.Track, *to.Track); ok {
			out[e.Index] = &d
		}
	}
	return out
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
	arcs    []arc
	out     map[model.Position][]int
	lengths map[[2]model.Position]float64
}

type arc struct {
	from, to model.Position
	length   float64
}

func newNetwork(edges []model.TrackEdge) *network {
	n := &network{
		out:     map[model.Position][]int{},
		lengths: make(map[[2]model.Position]float64, len(edges)),
	}
	for _, e := range edges {
		n.lengths[[2]model.Position{e.FromNode, e.ToNode}] = e.Length
		n.lengths[[2]model.Position{e.ToNode, e.FromNode}] = e.Length
		n.add(arc{e.FromNode, e.ToNode, e.Length})
		n.add(arc{e.ToNode, e.FromNode, e.Length})
	}
	return n
}

func (n *network) add(a arc) {
	n.out[a.from] = append(n.out[a.from], len(n.arcs))
	n.arcs = append(n.arcs, a)
}

// distance is the shortest track length from src to dst, without reversing.
//
// Le train part dans l'un ou l'autre sens : son sens réel au départ n'est pas
// connu, ce qui fait de la longueur un minorant quand il devrait faire demi-tour
// par une boucle.
func (n *network) distance(src, dst model.TrackLocation) (float64, bool) {
	srcLen, ok := n.lengths[[2]model.Position{src.From, src.To}]
	if !ok {
		return 0, false
	}
	dstLen, ok := n.lengths[[2]model.Position{dst.From, dst.To}]
	if !ok {
		return 0, false
	}
	p := clamp(src.Offset, srcLen)
	q := clamp(dst.Offset, dstLen)
	switch {
	case src.From == dst.From && src.To == dst.To:
		return math.Abs(p - q), true
	case src.From == dst.To && src.To == dst.From:
		return math.Abs(p - (dstLen - q)), true
	}

	// Une entrée vaut un arc parcouru jusqu'à son extrémité, ou l'arrivée (-1).
	best := map[int]float64{}
	pq := &queue{}
	start := func(from, to model.Position, cost float64) {
		for _, i := range n.out[from] {
			if n.arcs[i].to == to {
				best[i] = cost
				heap.Push(pq, entry{cost, i})
			}
		}
	}
	start(src.From, src.To, srcLen-p)
	start(src.To, src.From, p)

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

// clamp keeps an offset on its edge: Create le mesure le long de la courbe, plus
// longue que la corde dont on connaît la longueur.
func clamp(offset, length float64) float64 {
	return math.Max(0, math.Min(offset, length))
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
