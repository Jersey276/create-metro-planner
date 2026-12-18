package navigator

import (
	"fmt"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// parseGroups reads the station groups, Navigator's StationTags.
//
// Un groupe rassemble les quais d'une même gare : « Admin Office » réunit
// « Admin Office A » et « Admin Office B ». C'est ce qui donne une gare au sens
// voyageur, là où Create ne nomme que des quais.
//
// Relevé du 18/12/2026 sur Midway : 27 groupes, 82 membres, tous avec un libellé
// de quai. Elderland en a zéro — mod déclaré, section vide (recette R-05).
func parseGroups(settings nbt.Compound) ([]model.StationGroup, error) {
	tags, err := nbt.GetCompound(settings, keyStationTags)
	if err != nil {
		return nil, fmt.Errorf("navigator: %s : %w", keyStationTags, err)
	}

	out := make([]model.StationGroup, 0, len(tags))
	for _, uuid := range sortedKeys(tags) {
		g, err := nbt.GetCompound(tags, uuid)
		if err != nil {
			return nil, fmt.Errorf("navigator: %s/%s : %w", keyStationTags, uuid, err)
		}
		out = append(out, model.StationGroup{
			// La clé du compound est l'UUID du groupe, et le champ Id porte le
			// même : vérifié le 18/12/2026, les 27 groupes de Midway concordent,
			// zéro écart. La clé est retenue, étant celle par laquelle le reste
			// du fichier référence le groupe.
			UUID:    uuid,
			Name:    groupName(g),
			Members: parseMembers(g),
		})
	}
	return out, nil
}

// groupName reads the display name of a group, under TagName/Name.
//
// Le nom est à deux niveaux — TagName est un compound qui ne contient que Name.
// Il est brut, SANS les guillemets des noms de train : relevé le 18/12/2026, 0
// des 27 groupes et 0 des 82 membres de Midway en portent. Les déguillemeter
// abîmerait une gare légitimement nommée « Terminus ».
func groupName(g nbt.Compound) string {
	return nbt.GetStringOr(g, "", "TagName", "Name")
}

// parseMembers reads the platforms of one group, in file order.
//
// StationData est une TAG_List, contrairement aux sections de premier niveau :
// c'est le seul endroit du fichier où l'ordre est celui du jeu et non celui
// d'un tri d'UUID. Il est conservé tel quel.
func parseMembers(g nbt.Compound) []model.StationGroupMember {
	entries := nbt.ListOrEmpty(g, keyStationData)
	out := make([]model.StationGroupMember, 0, len(entries))
	for _, mv := range entries {
		m, ok := mv.(nbt.Compound)
		if !ok {
			// Un membre mal formé est sauté et non fatal : le groupe reste
			// exploitable amputé d'un quai, là où un groupe sans clé ne se
			// rattache à rien.
			continue
		}
		out = append(out, model.StationGroupMember{
			// Navigator ne stocke QUE le nom du quai, jamais son UUID : le
			// rattachement à extrait_station se fait donc par nom, au lot 2.
			// Relevé le 18/12/2026 : 78 des 82 membres de Midway correspondent à
			// une gare de create_tracks.dat, 4 non — d'où station_uuid nullable
			// et station_name NOT NULL, qui permet de signaler l'écart au lieu
			// de perdre le membre.
			StationName:   nbt.GetStringOr(m, "", "Name"),
			PlatformLabel: nbt.GetStringOr(m, "", "Platform"),
		})
	}
	return out
}

// sortedKeys returns a compound's keys in a stable order.
//
// Les sections de Navigator sont des compounds indexés par UUID, et un compound
// est une map Go : son ordre de parcours est délibérément aléatoire. Sans tri,
// deux lectures de la même sauvegarde rendraient les groupes et les lignes dans
// un ordre différent, ce qui ferait apparaître des changements fantômes dans le
// rapport d'import de F7.
func sortedKeys(c nbt.Compound) []string {
	out := make([]string, 0, len(c))
	for k := range c {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sortByIndex orders measured stops by their schedule index.
//
// Les clés de Stops sont des index ÉCRITS EN TEXTE : sortedKeys les rend donc
// dans l'ordre lexicographique (0, 1, 10, 11, 2…), qui n'est pas celui du
// parcours. Le tri numérique rétablit l'ordre dans lequel le train dessert.
func sortByIndex(t []model.MeasuredTime) {
	sort.Slice(t, func(i, j int) bool { return t[i].ScheduleIndex < t[j].ScheduleIndex })
}
