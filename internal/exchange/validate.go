package exchange

import (
	"fmt"
	"math"
	"strings"
)

// Valeurs que le schéma accepte. Retapées ici et confrontées au schéma par un
// test : la validation doit refuser une valeur AVANT que SQLite ne le fasse, pour
// rendre l'emplacement dans le YAML plutôt qu'une violation de contrainte.
var (
	ruleFamilies  = []string{"station", "track", "transfer"}
	severities    = []string{"info", "warning", "error"}
	stationTypes  = []string{"commercial", "turnback", "waypoint", "technical"}
	carriageRoles = []string{"locomotive", "driving_trailer", "passenger", "baggage", "freight", "technical"}
)

// oneOf reports an issue when v is not among allowed.
func oneOf(v string, allowed []string, where, what string) []Issue {
	for _, a := range allowed {
		if v == a {
			return nil
		}
	}
	return []Issue{{
		Severity: "error", Location: where,
		Message: fmt.Sprintf("%s %q inconnu, attendu l'un de %v", what, v, allowed),
	}}
}

// colorOK reports an issue when a colour is not #RRGGBB.
//
// Le schéma documente la forme mais ne la contraint pas : une couleur malformée
// s'écrirait donc sans bruit, pour ne se voir qu'à l'affichage. C'est le genre de
// faute qu'un fichier édité à la main produit, et que le réimport doit attraper.
func colorOK(v, where string) []Issue {
	if v == "" {
		return nil
	}
	if len(v) == 7 && v[0] == '#' && strings.IndexFunc(v[1:], notHex) < 0 {
		return nil
	}
	return []Issue{{
		Severity: "error", Location: where,
		Message: fmt.Sprintf("couleur %q malformée, attendu #RRGGBB", v),
	}}
}

// unique tracks the values already met, to flag a repeat.
//
// Le même contrôle revient dix fois dans ce fichier, à chaque endroit où le
// schéma impose l'unicité : le porter une fois évite qu'une des dix variantes
// oublie de marquer la valeur vue, et le défaut serait alors invisible.
type unique[T comparable] map[T]bool

// seen reports an issue the second time a value shows up.
func (u unique[T]) seen(v T, where, what string) []Issue {
	if u[v] {
		return []Issue{{
			Severity: "error", Location: where,
			// %#v cite les chaînes et laisse les nombres nus, là où %v
			// donnerait un nom de réseau sans guillemets.
			Message: fmt.Sprintf("%s %#v apparaît plusieurs fois", what, v),
		}}
	}
	u[v] = true
	return nil
}

// required reports an issue when a mandatory field is empty.
func required(v, where, what string) []Issue {
	if v != "" {
		return nil
	}
	return []Issue{{Severity: "error", Location: where, Message: what + " est obligatoire"}}
}

func validateNetworks(f *File) []Issue {
	var out []Issue
	names := unique[string]{}
	for i, n := range f.Networks {
		at := fmt.Sprintf("reseaux[%d]", i)
		out = append(out, required(n.Name, at+".nom", "le nom du réseau")...)
		out = append(out, colorOK(n.Color, at+".couleur")...)
		out = append(out, names.seen(n.Name, at+".nom", "le réseau")...)

		keys := unique[string]{}
		for j, r := range n.Rules {
			ra := fmt.Sprintf("%s.regles[%d]", at, j)
			out = append(out, oneOf(r.Family, ruleFamilies, ra+".famille", "famille")...)
			out = append(out, oneOf(r.Severity, severities, ra+".severite", "sévérité")...)
			out = append(out, required(r.Key, ra+".cle", "la clé de règle")...)
			out = append(out, keys.seen(r.Key, ra+".cle", "la règle")...)
		}

		// Seul doublon qui n'est qu'un avertissement : l'intention est sans
		// ambiguïté, et l'écriture ignore la répétition.
		stations := unique[string]{}
		for j, uuid := range n.Stations {
			sa := fmt.Sprintf("%s.gares[%d]", at, j)
			out = append(out, required(uuid, sa, "l'UUID de gare")...)
			if stations[uuid] {
				out = append(out, Issue{Severity: "warning", Location: sa,
					Message: fmt.Sprintf("la gare %q est listée deux fois, le doublon sera ignoré", uuid)})
			}
			stations[uuid] = true
		}
	}
	return out
}

func validateLines(f *File) []Issue {
	known := map[string]bool{}
	for _, n := range f.Networks {
		known[n.Name] = true
	}

	var out []Issue
	seen := unique[string]{}
	for i, l := range f.Lines {
		at := fmt.Sprintf("lignes[%d]", i)
		out = append(out, required(l.UUID, at+".uuid", "l'UUID de ligne")...)
		out = append(out, colorOK(l.Color, at+".couleur")...)
		out = append(out, seen.seen(l.UUID, at+".uuid", "la ligne")...)
		// Le rattachement est par nom : un réseau non déclaré dans ce fichier ne
		// peut pas être retrouvé, les identifiants étant reconstruits.
		if l.Network != "" && !known[l.Network] {
			out = append(out, Issue{Severity: "error", Location: at + ".reseau",
				Message: fmt.Sprintf("le réseau %q n'est pas défini dans ce fichier", l.Network)})
		}
	}
	return out
}

func validateStations(f *File) []Issue {
	var out []Issue
	seen := unique[string]{}
	for i, s := range f.Stations {
		at := fmt.Sprintf("gares[%d]", i)
		out = append(out, required(s.UUID, at+".uuid", "l'UUID de gare")...)
		out = append(out, oneOf(s.Type, stationTypes, at+".type_force", "type")...)
		out = append(out, seen.seen(s.UUID, at+".uuid", "la gare")...)
	}
	return out
}

func validatePrefixes(f *File) []Issue {
	var out []Issue
	seen := unique[string]{}
	for i, p := range f.Prefixes {
		at := fmt.Sprintf("prefixes[%d]", i)
		out = append(out, oneOf(p.Type, stationTypes, at+".type", "type")...)
		out = append(out, required(p.Prefix, at+".prefixe", "le préfixe")...)
		out = append(out, seen.seen(p.Type, at+".type", "le type")...)
	}
	return out
}

func validateGroups(f *File) []Issue {
	var out []Issue
	seen := unique[string]{}
	for i, g := range f.Groups {
		at := fmt.Sprintf("groupes_de_quais[%d]", i)
		out = append(out, required(g.Name, at+".nom", "le nom du groupe")...)
		out = append(out, seen.seen(g.Name, at+".nom", "le groupe")...)

		quais := unique[string]{}
		for j, m := range g.Members {
			ma := fmt.Sprintf("%s.quais[%d]", at, j)
			out = append(out, required(m.UUID, ma+".uuid", "l'UUID de quai")...)
			out = append(out, quais.seen(m.UUID, ma+".uuid", "le quai")...)
		}
	}
	return out
}

func validateTrains(f *File) []Issue {
	var out []Issue
	seen := unique[string]{}
	for i, tr := range f.Trains {
		at := fmt.Sprintf("rames[%d]", i)
		out = append(out, required(tr.UUID, at+".uuid", "l'UUID de rame")...)
		out = append(out, seen.seen(tr.UUID, at+".uuid", "la rame")...)
		if s := tr.MaxSpeed; s != nil && !(*s > 0 && !math.IsInf(*s, 1)) {
			out = append(out, Issue{Severity: "error", Location: at + ".vitesse_max",
				Message: fmt.Sprintf("vitesse %v, attendu un nombre de blocs par seconde strictement positif", *s)})
		}

		positions := unique[int]{}
		for j, c := range tr.Carriages {
			ca := fmt.Sprintf("%s.voitures[%d]", at, j)
			out = append(out, oneOf(c.Role, carriageRoles, ca+".role", "rôle")...)
			if c.Position < 0 {
				out = append(out, Issue{Severity: "error", Location: ca + ".position",
					Message: fmt.Sprintf("position %d négative", c.Position)})
			}
			out = append(out, positions.seen(c.Position, ca+".position", "la position")...)
		}
	}
	return out
}

func validateCompos(f *File) []Issue {
	var out []Issue
	seen := unique[string]{}
	for i, c := range f.Compos {
		at := fmt.Sprintf("compositions[%d]", i)
		out = append(out, required(c.Signature, at+".signature", "la signature")...)
		out = append(out, seen.seen(c.Signature, at+".signature", "la composition")...)

		names := unique[string]{}
		for j, l := range c.Liveries {
			la := fmt.Sprintf("%s.livrees[%d]", at, j)
			out = append(out, required(l.Name, la+".nom", "le nom de la livrée")...)
			out = append(out, colorOK(l.Color, la+".couleur")...)
			out = append(out, names.seen(l.Name, la+".nom", "la livrée")...)
		}
	}
	return out
}

// notHex reports whether r is outside the hexadecimal alphabet.
func notHex(r rune) bool {
	return (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F')
}
