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
// Deux sources, et c'est ce qui fait la distinction active/historique (décision
// D-05) :
//
//   - TrainLines porte les lignes en service, avec leur nom et leur couleur.
//   - DepartureLog cite des UUID de ligne par gare, et en conserve que
//     TrainLines ne déclare plus : ce sont des lignes supprimées en jeu.
//
// Relevé du 18/12/2026 sur Midway : 10 lignes déclarées, 12 UUID distincts cités
// par les 76 gares du journal, donc 2 historiques. Aucune ligne déclarée n'est
// absente du journal. Effacer ces deux-là rendrait orphelines les données
// saisies qui les référencent, sans raison visible pour le joueur.
//
// Deux champs de model.Line restent vides, et pour la même raison — ces deux
// fichiers ne les portent pas :
//
//   - Stops : une ligne Navigator n'a aucune desserte, qui se lit dans les
//     horaires Create (écart E-04).
//   - Category : rien dans TrainCategories ne rattache une catégorie à une
//     ligne. Midway en déclare deux (« DeltaSub » et « UTN »), mais le
//     rattachement passe par DepartureLog/<gare>/Categories, indexé par GARE et
//     non par ligne. La correspondance n'est donc pas dérivable ici.
//
// Les deux se complètent au lot 2, où les horaires donnent le lien.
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
			// Category et Stops restent vides : voir les commentaires de parseLines.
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
		// Une ligne que le journal cite sans que TrainLines la déclare a été
		// supprimée en jeu. Son nom et sa couleur sont perdus avec elle : le
		// journal ne garde que l'UUID et un horodatage.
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
// Le journal est indexé par NOM DE GARE, et chaque entrée porte un compound
// Lines dont les clés sont les UUID des lignes qui y passent, associés à
// l'horodatage du dernier départ. Seules les clés nous intéressent ici.
func citedLines(trainData nbt.Compound) ([]string, error) {
	log, err := nbt.GetCompound(trainData, keyDepartures)
	if err != nil {
		return nil, fmt.Errorf("navigator: %s : %w", keyDepartures, err)
	}

	seen := make(map[string]bool)
	// Les gares sont parcourues dans l'ordre pour que DEUX gares fautives
	// donnent toujours le même message d'erreur : c'est la première rencontrée
	// qui est imputée, et sans tri elle varierait d'une exécution à l'autre.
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
			// Une gare sans aucune ligne est possible, et sans gravité : elle est
			// sautée, et les gares suivantes sont quand même lues. Un mauvais
			// TYPE, lui, est signalé — le sauter effacerait en silence toutes les
			// lignes historiques, ce qui viderait la décision D-05 de son effet.
			continue
		}
		// Sans sortedKeys ici : les clés entrent dans une map, où l'ordre
		// d'insertion n'a aucun effet observable. Les trier était 66 tris jetés
		// sur Midway, la moitié du coût de cette fonction. Seul le tri de sortie
		// compte.
		for uuid := range lines {
			seen[uuid] = true
		}
	}

	out := make([]string, 0, len(seen))
	for uuid := range seen {
		out = append(out, uuid)
	}
	// Trié pour la même raison que sortedKeys : sans cela, l'ordre des lignes
	// historiques varierait d'une lecture à l'autre.
	sort.Strings(out)
	return out, nil
}

// hexColor renders a Navigator colour as #RRGGBB.
//
// Navigator stocke la couleur en int32 SIGNÉ, canal alpha compris : « Line A »
// vaut -65536, soit 0xFFFF0000. Relevé du 18/12/2026, l'alpha des 10 lignes de
// Midway vaut toujours 0xFF — il est donc écarté plutôt que rendu, le schéma
// attendant #RRGGBB sur six caractères.
//
// Une couleur nulle rend "" et non "#000000" : la section n'ayant pas de valeur
// « non colorée », zéro est indiscernable d'un champ absent, et prétendre au
// noir serait inventer une donnée.
func hexColor(c int64) string {
	if c == 0 {
		return ""
	}
	return fmt.Sprintf("#%06X", uint32(c)&0xFFFFFF)
}
