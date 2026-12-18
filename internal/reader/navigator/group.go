package navigator

import (
	"errors"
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
		members, err := parseMembers(g, uuid)
		if err != nil {
			return nil, err
		}
		out = append(out, model.StationGroup{
			// La clé du compound porte l'UUID, que le champ Id répète. La clé
			// est retenue, étant celle par laquelle le fichier référence le
			// groupe.
			UUID:    uuid,
			Name:    groupName(g),
			Members: members,
		})
	}
	return out, nil
}

// groupName reads the display name of a group, under TagName/Name.
//
// Le nom est à deux niveaux — TagName est un compound qui ne contient que Name.
// Il est brut, SANS les guillemets des noms de train : les déguillemeter
// abîmerait une gare légitimement nommée « Terminus ».
func groupName(g nbt.Compound) string {
	return nbt.GetStringOr(g, "", "TagName", "Name")
}

// parseMembers reads the platforms of one group, in file order.
// StationData est une TAG_List, contrairement aux sections de premier niveau :
// c'est le seul endroit du fichier où l'ordre est celui du jeu et non celui
// d'un tri d'UUID. Il est conservé tel quel.
//
// La lire avec ListOrEmpty donnerait un groupe à zéro quai SANS ERREUR si le
// champ changeait de type : l'accesseur de repli confond « absent » et « d'un
// autre type ».
func parseMembers(g nbt.Compound, groupUUID string) ([]model.StationGroupMember, error) {
	entries, err := nbt.GetList(g, keyStationData)
	if err != nil {
		if !errors.Is(err, nbt.ErrFieldMissing) {
			return nil, fmt.Errorf("navigator: %s/%s/%s : %w", keyStationTags, groupUUID, keyStationData, err)
		}
		// Un groupe sans aucun quai est possible : il vient d'être créé en jeu.
		return nil, nil
	}

	out := make([]model.StationGroupMember, 0, len(entries))
	for _, mv := range entries {
		m, ok := mv.(nbt.Compound)
		if !ok {
			// Sauté et non fatal : le groupe reste exploitable amputé d'un quai.
			continue
		}
		out = append(out, model.StationGroupMember{
			// Navigator ne stocke QUE le nom du quai, jamais son UUID : le
			// rattachement se fait par nom. Tous les membres ne correspondent
			// pas à une gare connue, d'où station_uuid nullable et
			// station_name NOT NULL, qui signale l'écart au lieu de le perdre.
			StationName:   nbt.GetStringOr(m, "", "Name"),
			PlatformLabel: nbt.GetStringOr(m, "", "Platform"),
		})
	}
	return out, nil
}

// sortedKeys returns a compound's keys in a stable order.
//
// Les sections de Navigator sont des compounds indexés par UUID, et un compound
// est une map Go, dont l'ordre de parcours est aléatoire. Sans tri, deux
// lectures de la même sauvegarde rendraient un ordre différent, ce qui ferait
// apparaître des changements fantômes dans le rapport d'import.
func sortedKeys(c nbt.Compound) []string {
	out := make([]string, 0, len(c))
	for k := range c {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
