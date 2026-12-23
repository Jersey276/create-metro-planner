package navigator

import (
	"errors"
	"fmt"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// parseLines reads the Navigator lines, plus those only the departure log knows.
//
// Deux sources, et c'est ce qui fait la distinction active/historique :
// TrainLines porte les lignes en service, tandis que DepartureLog cite par gare
// des UUID que TrainLines ne déclare plus — des lignes supprimées en jeu. Les
// effacer rendrait orphelines les données saisies qui les référencent.
//
// Stops et Category restent vides : les deux se lisent dans les horaires Create.
func parseLines(settings, trainData nbt.Compound) ([]model.Line, error) {
	declared, err := nbt.GetCompound(settings, keyTrainLines)
	if err != nil {
		return nil, fmt.Errorf("navigator: %s : %w", keyTrainLines, err)
	}
	out := make([]model.Line, 0, len(declared))
	for _, uuid := range sortedKeys(declared) {
		l, err := nbt.GetCompound(declared, uuid)
		if err != nil {
			return nil, fmt.Errorf("navigator: %s/%s : %w", keyTrainLines, uuid, err)
		}
		out = append(out, model.Line{
			UUID:     uuid,
			Origin:   model.OriginNavigator,
			Status:   model.StatusActive,
			RawName:  nbt.GetStringOr(l, "", "Name"),
			RawColor: hexColor(nbt.GetIntOr(l, 0, "Color")),
		})
	}

	cited, err := citedLines(trainData)
	if err != nil {
		return nil, err
	}
	for _, uuid := range cited {
		if _, ok := declared[uuid]; ok {
			continue
		}
		// Supprimée en jeu : le journal ne garde que l'UUID et un horodatage,
		// donc ni nom ni couleur.
		out = append(out, model.Line{
			UUID:   uuid,
			Origin: model.OriginNavigator,
			Status: model.StatusHistorical,
		})
	}
	return out, nil
}

// citedLines lists the line UUIDs the departure log mentions, in a stable order.
//
// Le journal est indexé par NOM DE GARE, chaque entrée portant un compound
// Lines dont les clés sont les UUID qui y passent. Seules les clés servent ici.
func citedLines(trainData nbt.Compound) ([]string, error) {
	log, err := nbt.GetCompound(trainData, keyDepartures)
	if err != nil {
		return nil, fmt.Errorf("navigator: %s : %w", keyDepartures, err)
	}

	seen := make(map[string]bool)
	// Parcours ordonné pour que deux gares fautives donnent toujours le même
	// message : c'est la première rencontrée qui est imputée.
	for _, station := range sortedKeys(log) {
		e, err := nbt.GetCompound(log, station)
		if err != nil {
			return nil, fmt.Errorf("navigator: %s/%s : %w", keyDepartures, station, err)
		}
		lines, err := nbt.GetCompound(e, "Lines")
		if err != nil {
			if !errors.Is(err, nbt.ErrFieldMissing) {
				return nil, fmt.Errorf("navigator: %s/%s/Lines : %w", keyDepartures, station, err)
			}
			// Une gare sans ligne est sautée sans gravité. Un MAUVAIS TYPE est
			// signalé : le sauter effacerait en silence les lignes historiques.
			continue
		}
		// Pas de sortedKeys ici : les clés entrent dans une map, où leur ordre
		// d'insertion n'a aucun effet observable. Seul le tri de sortie compte.
		for uuid := range lines {
			seen[uuid] = true
		}
	}

	out := make([]string, 0, len(seen))
	for uuid := range seen {
		out = append(out, uuid)
	}
	// Trié pour la même raison que sortedKeys : l'ordre des lignes historiques
	// varierait sinon d'une lecture à l'autre.
	sort.Strings(out)
	return out, nil
}

// hexColor renders a Navigator colour as #RRGGBB.
//
// Navigator stocke la couleur en int32 SIGNÉ, canal alpha compris : « Line A »
// vaut -65536, soit 0xFFFF0000. L'alpha est masqué, le schéma attendant
// #RRGGBB sur six caractères.
//
// Une couleur nulle rend "" et non "#000000" : zéro est indiscernable d'un
// champ absent, et afficher du noir serait inventer une donnée.
func hexColor(c int64) string {
	if c == 0 {
		return ""
	}
	return fmt.Sprintf("#%06X", uint32(c)&0xFFFFFF)
}

// parseCategories reads TrainCategories, whose names the lines refer to.
//
// Rien ici ne relie une catégorie à une ligne : ce lien est porté par les
// instructions travel_section des horaires Create, et c'est là qu'il se fait.
func parseCategories(settings nbt.Compound) ([]model.LineCategory, error) {
	declared, err := nbt.GetCompound(settings, keyCategories)
	if err != nil {
		if errors.Is(err, nbt.ErrFieldMissing) {
			return nil, nil
		}
		return nil, fmt.Errorf("navigator: %s : %w", keyCategories, err)
	}
	out := make([]model.LineCategory, 0, len(declared))
	for _, uuid := range sortedKeys(declared) {
		c, err := nbt.GetCompound(declared, uuid)
		if err != nil {
			return nil, fmt.Errorf("navigator: %s/%s : %w", keyCategories, uuid, err)
		}
		out = append(out, model.LineCategory{UUID: uuid, Name: nbt.GetStringOr(c, "", "Name")})
	}
	return out, nil
}
