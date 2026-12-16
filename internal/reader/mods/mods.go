package mods

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// Les mods dont une fonction de l'outil dépend. Les autres mods déclarés par la
// sauvegarde sont relevés aussi, mais sans sonde : leur état reste « déclaré »,
// ce qui est exact — l'outil ne sait rien de leurs données et n'en a pas besoin.
//
// Les identifiants sont ceux relevés dans fml/LoadingModList des deux maps le
// 16/12/2026. Attention : l'issue annonçait « CEE* » pour Electro Energetics,
// la sauvegarde dit electroenergetics.
const (
	ModCreate     = "create"
	ModNavigator  = "createrailwaysnavigator"
	ModRailways   = "railways"
	ModElectro    = "electroenergetics"
	ModNumismatic = "numismatics"
	ModInteriors  = "interiors"
)

// probe decides whether a declared mod actually carries usable data.
//
// Chaque sonde rend l'état ET sa justification. La justification n'est pas un
// ornement : sans elle, l'interface ne peut qu'asséner « déclaré sans données »
// là où l'utilisateur veut savoir ce qui a été cherché et où.
type probe func(savePath string) (model.ModState, string)

// probes maps a mod id to its data test. Un mod sans sonde reste « déclaré ».
var probes = map[string]probe{
	ModCreate:    probeCreate,
	ModNavigator: probeNavigator,
	ModRailways:  probeRailways,
	ModElectro:   probeElectro,
}

// Detect lists the mods of a save and classifies each one.
//
// Le résultat est trié par identifiant, pour que deux exécutions sur la même
// sauvegarde produisent le même ordre : un diff de sortie signale alors un
// changement de la map, jamais un aléa de parcours de table de hachage.
func Detect(savePath string) ([]model.Mod, error) {
	declared, err := declaredMods(savePath)
	if err != nil {
		return nil, err
	}

	mods := make([]model.Mod, 0, len(declared))
	for id, version := range declared {
		m := model.Mod{
			ID:      id,
			Version: version,
			State:   model.ModDeclared,
			// Par défaut l'outil ne cherche pas de données : le dire évite de
			// laisser croire qu'il a cherché et rien trouvé.
			Evidence: "déclaré dans fml/LoadingModList ; aucune donnée recherchée (mod hors périmètre de l'outil)",
		}
		if p := probes[id]; p != nil {
			m.State, m.Evidence = p(savePath)
		}
		mods = append(mods, m)
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].ID < mods[j].ID })
	return mods, nil
}

// StateOf returns the state of one mod among the detected ones.
//
// Un mod non relevé est absent, et non une erreur : c'est le cas nominal d'une
// map qui ne l'installe pas.
func StateOf(mods []model.Mod, id string) model.ModState {
	for _, m := range mods {
		if m.ID == id {
			return m.State
		}
	}
	return model.ModAbsent
}

// IsActive reports whether a mod carries usable data.
//
// C'est la question que pose l'orchestrateur avant d'appeler un extracteur
// (contrat reader.Extractor) : « déclaré » ne suffit pas à l'appeler.
func IsActive(mods []model.Mod, id string) bool {
	return StateOf(mods, id) == model.ModActive
}

// declaredMods reads fml/LoadingModList from level.dat.
//
// level.dat n'a pas l'enveloppe des .dat de data/ : sa racine porte « Data » et
// « fml », pas « data ». ReadDatFile échouerait donc ici — vérifié le
// 16/12/2026 sur les deux maps.
func declaredMods(savePath string) (map[string]string, error) {
	root, err := nbt.ReadNBTFile(filepath.Join(savePath, "level.dat"))
	if err != nil {
		return nil, fmt.Errorf("mods: lecture de level.dat : %w", err)
	}
	entries, err := nbt.GetList(root, "fml", "LoadingModList")
	if err != nil {
		return nil, fmt.Errorf("mods: fml/LoadingModList : %w", err)
	}
	// Une liste vide n'est pas « aucun mod » : NeoForge y inscrit toujours au
	// moins minecraft et neoforge. La rendre sans erreur ferait conclure à une
	// map de Minecraft nu, et l'outil désactiverait tout en silence.
	if len(entries) == 0 {
		return nil, fmt.Errorf("mods: fml/LoadingModList est vide : %s n'est pas une sauvegarde NeoForge", savePath)
	}

	declared := make(map[string]string, len(entries))
	for _, e := range entries {
		c, ok := e.(nbt.Compound)
		if !ok {
			continue
		}
		id, err := nbt.GetString(c, "ModId")
		if err != nil || id == "" {
			continue
		}
		// La version est facultative : un mod déclaré sans version reste
		// déclaré, et refuser l'entrée entière pour cela perdrait l'information
		// utile — sa présence.
		declared[id] = nbt.GetStringOr(c, "", "ModVersion")
	}
	return declared, nil
}

// probeCreate checks that the save holds a rail network at all.
//
// Create est le socle : sans voies, l'outil n'a rien à planifier. Il est traité
// comme les autres plutôt qu'en cas particulier, pour que l'absence de voies
// s'affiche comme un état plutôt que de faire échouer l'import.
func probeCreate(savePath string) (model.ModState, string) {
	root, err := nbt.ReadDatFile(filepath.Join(savePath, "data", "create_tracks.dat"))
	if err != nil {
		return model.ModDeclared, "data/create_tracks.dat illisible : " + err.Error()
	}
	graphs := len(nbt.ListOrEmpty(root, "RailGraphs"))
	if graphs == 0 {
		return model.ModDeclared, "data/create_tracks.dat lu, mais aucun graphe de voies"
	}
	return model.ModActive, fmt.Sprintf("%d graphes de voies dans data/create_tracks.dat", graphs)
}

// probeNavigator looks for the lines Navigator stores.
//
// Le critère porte sur TrainLines et non sur l'existence du fichier : Elderland
// a bien les deux fichiers Navigator, dont un avec 3 trains et un journal de
// départs, mais zéro ligne. Un critère « le fichier existe » la classerait
// active, et l'outil chercherait des lignes qui n'existent pas.
func probeNavigator(savePath string) (model.ModState, string) {
	path := filepath.Join(savePath, "data", "createrailwaysnavigator_global_settings.nbt")
	root, err := nbt.ReadNBTFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return model.ModDeclared, "aucun fichier data/createrailwaysnavigator_global_settings.nbt"
		}
		return model.ModDeclared, "data/createrailwaysnavigator_global_settings.nbt illisible : " + err.Error()
	}
	lines, err := nbt.GetCompound(root, "TrainLines")
	if err != nil || len(lines) == 0 {
		return model.ModDeclared, "data/createrailwaysnavigator_global_settings.nbt lu, mais aucune ligne (TrainLines vide)"
	}
	return model.ModActive, fmt.Sprintf("%d lignes dans TrainLines", len(lines))
}

// probeRailways looks for Steam 'n' Rails track materials.
//
// Steam 'n' Rails n'a pas de fichier à lui : ses voies vivent dans
// create_tracks.dat, reconnaissables à leur matériau. Un matériau hors du
// domaine create: est la seule trace exploitable — relevé le 16/12/2026 :
// Elderland n'a que create:andesite, Midway y ajoute railways:monorail,
// railways:tieless et railways:blackstone_wide.
func probeRailways(savePath string) (model.ModState, string) {
	root, err := nbt.ReadDatFile(filepath.Join(savePath, "data", "create_tracks.dat"))
	if err != nil {
		return model.ModDeclared, "data/create_tracks.dat illisible : " + err.Error()
	}
	found := map[string]int{}
	for _, gv := range nbt.ListOrEmpty(root, "RailGraphs") {
		g, ok := gv.(nbt.Compound)
		if !ok {
			continue
		}
		for _, nv := range nbt.ListOrEmpty(g, "Nodes") {
			n, ok := nv.(nbt.Compound)
			if !ok {
				continue
			}
			for _, cv := range nbt.ListOrEmpty(n, "Connections") {
				c, ok := cv.(nbt.Compound)
				if !ok {
					continue
				}
				mat := nbt.GetStringOr(c, "", "EdgeData", "Material")
				if isRailwaysMaterial(mat) {
					found[mat]++
				}
			}
		}
	}
	if len(found) == 0 {
		return model.ModDeclared, "aucun matériau de voie railways: dans data/create_tracks.dat"
	}
	return model.ModActive, fmt.Sprintf("%s dans data/create_tracks.dat", describeCounts(found))
}

// probeElectro looks for the Electro Energetics infrastructure file.
//
// Contrairement aux autres, ce mod a son propre fichier dans data/ : son absence
// suffit à conclure, sans avoir à lire create_tracks.dat.
func probeElectro(savePath string) (model.ModState, string) {
	path := filepath.Join(savePath, "data", "electroenergetics_infrastructure.dat")
	info, err := os.Stat(path)
	if err != nil {
		return model.ModDeclared, "aucun fichier data/electroenergetics_infrastructure.dat"
	}
	if info.Size() == 0 {
		return model.ModDeclared, "data/electroenergetics_infrastructure.dat est vide"
	}
	return model.ModActive, fmt.Sprintf("data/electroenergetics_infrastructure.dat de %d octets", info.Size())
}
