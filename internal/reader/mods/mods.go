package mods

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// Les fichiers de data/ que les sondes interrogent. La lecture et la
// justification doivent nommer le même fichier, d'où la constante.
const (
	trackFile     = "create_tracks.dat"
	navigatorFile = "createrailwaysnavigator_global_settings.nbt"
	electroFile   = "electroenergetics_infrastructure.dat"
)

// sourceEvidence turns a read error into the reason the mod stays declared.
//
// errors.Is et non os.IsNotExist : le paquet nbt enveloppe avec %w, que
// os.IsNotExist ne déroule pas. Sinon un fichier absent remonte comme
// « illisible », avec un chemin absolu et un texte dans la langue du système,
// jusque dans la colonne evidence.
func sourceEvidence(file string, err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return "aucun fichier data/" + file
	}
	return "data/" + file + " illisible : " + err.Error()
}

// probe decides whether a declared mod actually carries usable data.
//
// Chaque sonde rend l'état ET sa justification, sans quoi l'interface ne peut
// qu'asséner « déclaré sans données » sans dire ce qui a été cherché.
type probe func(s *reader.Save) (model.ModState, string)

// probes maps a mod id to its data test, par l'identifiant que model déclare.
//
// Un mod sans sonde reste « déclaré » : c'est exact, l'outil ne sait rien de ses
// données et n'en a pas besoin.
var probes = map[string]probe{
	model.ModCreate:    probeCreate,
	model.ModNavigator: probeNavigator,
	model.ModRailways:  probeRailways,
	model.ModElectro:   probeElectro,
}

// Detect lists the mods of a save and classifies each one.
func Detect(savePath string) ([]model.Mod, error) {
	return DetectIn(&reader.Save{Path: savePath})
}

// Declared lists the mods a save declares, without looking for their data:
// a check cheap enough to run before an import.
//
// Trié par identifiant, pour qu'un diff de sortie signale un changement de la
// map et jamais un aléa de parcours de table de hachage.
func Declared(savePath string) ([]model.Mod, error) {
	declared, err := declaredMods(savePath)
	if err != nil {
		return nil, err
	}
	mods := make([]model.Mod, 0, len(declared))
	for id, version := range declared {
		m := model.Mod{ID: id, Version: version, State: model.ModDeclared,
			// Le dire évite de laisser croire qu'il a cherché et rien trouvé.
			Evidence: "déclaré dans fml/LoadingModList ; aucune donnée recherchée (mod hors périmètre de l'outil)"}
		if probes[id] != nil {
			m.Evidence = "déclaré dans fml/LoadingModList ; ses données sont recherchées à l'import"
		}
		mods = append(mods, m)
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].ID < mods[j].ID })
	return mods, nil
}

// DetectIn classifies the mods of an already-open save.
//
// Deux sondes jugent sur create_tracks.dat : passer le Save de l'appelant évite
// de le décoder une fois pour la détection et une fois pour l'extraction — 269
// Mio sur la map principale.
func DetectIn(s *reader.Save) ([]model.Mod, error) {
	mods, err := Declared(s.Path)
	if err != nil {
		return nil, err
	}
	for i, m := range mods {
		if p := probes[m.ID]; p != nil {
			mods[i].State, mods[i].Evidence = p(s)
		}
	}
	return mods, nil
}

// declaredMods reads fml/LoadingModList from level.dat.
//
// level.dat n'a pas l'enveloppe des .dat de data/ : sa racine porte « Data » et
// « fml », pas « data ». ReadDatFile échouerait donc ici.
func declaredMods(savePath string) (map[string]string, error) {
	root, err := nbt.ReadNBTFile(filepath.Join(savePath, "level.dat"))
	if err != nil {
		return nil, fmt.Errorf("mods: lecture de level.dat : %w", err)
	}
	entries, err := nbt.GetList(root, "fml", "LoadingModList")
	if err != nil {
		return nil, fmt.Errorf("mods: fml/LoadingModList : %w", err)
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
		// La version est facultative : refuser l'entrée perdrait l'information
		// utile, sa présence.
		declared[id] = nbt.GetStringOr(c, "", "ModVersion")
	}
	// NeoForge inscrit toujours au moins minecraft et neoforge : une liste vide
	// ferait conclure à une map de Minecraft nu et désactiverait tout en
	// silence. La garde porte sur declared et non sur entries, pour attraper
	// aussi une liste dont toutes les entrées sont abîmées.
	if len(declared) == 0 {
		return nil, fmt.Errorf("mods: aucun mod exploitable dans fml/LoadingModList : %s n'est pas une sauvegarde NeoForge", savePath)
	}
	return declared, nil
}

// probeCreate checks that the save holds a rail network at all.
//
// Traité comme les autres plutôt qu'en cas particulier, pour que l'absence de
// voies s'affiche comme un état plutôt que de faire échouer l'import.
func probeCreate(s *reader.Save) (model.ModState, string) {
	root, err := s.Tracks()
	if err != nil {
		return model.ModDeclared, sourceEvidence(trackFile, err)
	}
	graphs := len(nbt.ListOrEmpty(root, "RailGraphs"))
	if graphs == 0 {
		return model.ModDeclared, "data/create_tracks.dat lu, mais aucun graphe de voies"
	}
	return model.ModActive, fmt.Sprintf("%d graphes de voies dans data/create_tracks.dat", graphs)
}

// probeNavigator looks for the lines Navigator stores.
//
// Le critère porte sur TrainLines et non sur l'existence du fichier : une map
// peut avoir les deux fichiers Navigator et zéro ligne. Un critère « le fichier
// existe » la classerait active, et l'outil chercherait des lignes absentes.
func probeNavigator(s *reader.Save) (model.ModState, string) {
	root, err := nbt.ReadNBTFile(s.DataFile(navigatorFile))
	if err != nil {
		return model.ModDeclared, sourceEvidence(navigatorFile, err)
	}
	lines, err := nbt.GetCompound(root, "TrainLines")
	if err != nil || len(lines) == 0 {
		return model.ModDeclared, "data/" + navigatorFile + " lu, mais aucune ligne (TrainLines vide)"
	}
	return model.ModActive, fmt.Sprintf("%d lignes dans TrainLines", len(lines))
}

// probeRailways looks for Steam 'n' Rails track materials.
//
// Steam 'n' Rails n'a pas de fichier à lui : ses voies vivent dans
// create_tracks.dat, reconnaissables à leur matériau. Un matériau hors du
// domaine create: est la seule trace exploitable.
func probeRailways(s *reader.Save) (model.ModState, string) {
	root, err := s.Tracks()
	if err != nil {
		return model.ModDeclared, sourceEvidence(trackFile, err)
	}
	// Le graphe étant bidirectionnel, chaque matériau est rencontré deux fois.
	// Diviser par deux suffit ici : la sonde n'a besoin que d'un ordre de
	// grandeur juste, pas de la topologie.
	halved := map[string]int{}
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
					halved[mat]++
				}
			}
		}
	}
	if len(halved) == 0 {
		return model.ModDeclared, "data/" + trackFile + " lu, mais aucun matériau de voie railways:"
	}
	found := make(map[string]int, len(halved))
	for mat, seen := range halved {
		found[mat] = seen / 2
	}
	return model.ModActive, fmt.Sprintf("%s dans data/%s", describeCounts(found), trackFile)
}

// probeElectro looks for the Electro Energetics infrastructure file.
//
// Ce mod a son propre fichier dans data/ : son absence suffit à conclure.
func probeElectro(s *reader.Save) (model.ModState, string) {
	info, err := os.Stat(s.DataFile(electroFile))
	if err != nil {
		// Un fichier absent et un fichier illisible ne disent pas la même
		// chose : les confondre ferait passer une panne pour un mod absent.
		return model.ModDeclared, sourceEvidence(electroFile, err)
	}
	if info.Size() == 0 {
		return model.ModDeclared, "data/" + electroFile + " est vide"
	}
	return model.ModActive, fmt.Sprintf("data/%s de %d octets", electroFile, info.Size())
}
