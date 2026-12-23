package exchange

import "fmt"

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

// required reports an issue when a mandatory field is empty.
func required(v, where, what string) []Issue {
	if v != "" {
		return nil
	}
	return []Issue{{Severity: "error", Location: where, Message: what + " est obligatoire"}}
}

func validateNetworks(f *File) []Issue {
	var out []Issue
	seen := map[string]bool{}
	for i, n := range f.Networks {
		at := fmt.Sprintf("reseaux[%d]", i)
		out = append(out, required(n.Name, at+".nom", "le nom du réseau")...)
		if seen[n.Name] {
			out = append(out, Issue{Severity: "error", Location: at + ".nom",
				Message: fmt.Sprintf("le réseau %q apparaît plusieurs fois", n.Name)})
		}
		seen[n.Name] = true

		keys := map[string]bool{}
		for j, r := range n.Rules {
			ra := fmt.Sprintf("%s.regles[%d]", at, j)
			out = append(out, oneOf(r.Family, ruleFamilies, ra+".famille", "famille")...)
			out = append(out, oneOf(r.Severity, severities, ra+".severite", "sévérité")...)
			out = append(out, required(r.Key, ra+".cle", "la clé de règle")...)
			if keys[r.Key] {
				out = append(out, Issue{Severity: "error", Location: ra + ".cle",
					Message: fmt.Sprintf("la règle %q est déjà définie pour ce réseau", r.Key)})
			}
			keys[r.Key] = true
		}

		stations := map[string]bool{}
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
	seen := map[string]bool{}
	for i, l := range f.Lines {
		at := fmt.Sprintf("lignes[%d]", i)
		out = append(out, required(l.UUID, at+".uuid", "l'UUID de ligne")...)
		if seen[l.UUID] {
			out = append(out, Issue{Severity: "error", Location: at + ".uuid",
				Message: fmt.Sprintf("la ligne %q apparaît plusieurs fois", l.UUID)})
		}
		seen[l.UUID] = true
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
	seen := map[string]bool{}
	for i, s := range f.Stations {
		at := fmt.Sprintf("gares[%d]", i)
		out = append(out, required(s.UUID, at+".uuid", "l'UUID de gare")...)
		out = append(out, oneOf(s.Type, stationTypes, at+".type_force", "type")...)
		if seen[s.UUID] {
			out = append(out, Issue{Severity: "error", Location: at + ".uuid",
				Message: fmt.Sprintf("la gare %q apparaît plusieurs fois", s.UUID)})
		}
		seen[s.UUID] = true
	}
	return out
}

func validatePrefixes(f *File) []Issue {
	var out []Issue
	seen := map[string]bool{}
	for i, p := range f.Prefixes {
		at := fmt.Sprintf("prefixes[%d]", i)
		out = append(out, oneOf(p.Type, stationTypes, at+".type", "type")...)
		out = append(out, required(p.Prefix, at+".prefixe", "le préfixe")...)
		if seen[p.Type] {
			out = append(out, Issue{Severity: "error", Location: at + ".type",
				Message: fmt.Sprintf("le type %q a déjà un préfixe", p.Type)})
		}
		seen[p.Type] = true
	}
	return out
}

func validateGroups(f *File) []Issue {
	var out []Issue
	seen := map[string]bool{}
	for i, g := range f.Groups {
		at := fmt.Sprintf("groupes_de_quais[%d]", i)
		out = append(out, required(g.Name, at+".nom", "le nom du groupe")...)
		if seen[g.Name] {
			out = append(out, Issue{Severity: "error", Location: at + ".nom",
				Message: fmt.Sprintf("le groupe %q apparaît plusieurs fois", g.Name)})
		}
		seen[g.Name] = true

		quais := map[string]bool{}
		for j, m := range g.Members {
			ma := fmt.Sprintf("%s.quais[%d]", at, j)
			out = append(out, required(m.UUID, ma+".uuid", "l'UUID de quai")...)
			if quais[m.UUID] {
				out = append(out, Issue{Severity: "error", Location: ma + ".uuid",
					Message: fmt.Sprintf("le quai %q est déjà dans ce groupe", m.UUID)})
			}
			quais[m.UUID] = true
		}
	}
	return out
}

func validateTrains(f *File) []Issue {
	var out []Issue
	seen := map[string]bool{}
	for i, tr := range f.Trains {
		at := fmt.Sprintf("rames[%d]", i)
		out = append(out, required(tr.UUID, at+".uuid", "l'UUID de rame")...)
		if seen[tr.UUID] {
			out = append(out, Issue{Severity: "error", Location: at + ".uuid",
				Message: fmt.Sprintf("la rame %q apparaît plusieurs fois", tr.UUID)})
		}
		seen[tr.UUID] = true

		positions := map[int]bool{}
		for j, c := range tr.Carriages {
			ca := fmt.Sprintf("%s.voitures[%d]", at, j)
			out = append(out, oneOf(c.Role, carriageRoles, ca+".role", "rôle")...)
			if c.Position < 0 {
				out = append(out, Issue{Severity: "error", Location: ca + ".position",
					Message: fmt.Sprintf("position %d négative", c.Position)})
			}
			if positions[c.Position] {
				out = append(out, Issue{Severity: "error", Location: ca + ".position",
					Message: fmt.Sprintf("la position %d est déjà définie pour cette rame", c.Position)})
			}
			positions[c.Position] = true
		}
	}
	return out
}

func validateCompos(f *File) []Issue {
	var out []Issue
	seen := map[string]bool{}
	for i, c := range f.Compos {
		at := fmt.Sprintf("compositions[%d]", i)
		out = append(out, required(c.Signature, at+".signature", "la signature")...)
		if seen[c.Signature] {
			out = append(out, Issue{Severity: "error", Location: at + ".signature",
				Message: fmt.Sprintf("la composition %q apparaît plusieurs fois", c.Signature)})
		}
		seen[c.Signature] = true

		names := map[string]bool{}
		for j, l := range c.Liveries {
			la := fmt.Sprintf("%s.livrees[%d]", at, j)
			out = append(out, required(l.Name, la+".nom", "le nom de la livrée")...)
			if names[l.Name] {
				out = append(out, Issue{Severity: "error", Location: la + ".nom",
					Message: fmt.Sprintf("la livrée %q est déjà définie pour cette composition", l.Name)})
			}
			names[l.Name] = true
		}
	}
	return out
}
