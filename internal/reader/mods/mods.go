package mods

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"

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

// Les fichiers de data/ que les sondes interrogent. Les nommer ici évite qu'une
// chaîne nue se disperse entre la lecture et la justification, où elles doivent
// rester la même.
const (
	trackFile     = "create_tracks.dat"
	navigatorFile = "createrailwaysnavigator_global_settings.nbt"
	electroFile   = "electroenergetics_infrastructure.dat"
)

// save is one save being probed, and what has already been read from it.
//
// Deux sondes jugent sur create_tracks.dat (Create et Steam 'n' Rails). Sans ce
// partage, le fichier était décodé deux fois : mesuré le 17/12/2026 sur Midway,
// 1,4 Mio gzippé, 264 ms et 282 Mio par décodage — soit la moitié du coût de
// Detect dépensée à relire ce qu'on venait de lire. La lecture est paresseuse
// pour qu'une map sans ces mods n'ouvre rien.
//
// Le contexte ne doit pas survivre à Detect : il retient l'arbre décodé, et le
// rendre à l'appelant garderait 282 Mio en vie.
type save struct {
	path string

	tracksOnce sync.Once
	tracksRoot nbt.Compound
	tracksErr  error
}

// tracks decodes create_tracks.dat once and serves it to every probe that asks.
func (s *save) tracks() (nbt.Compound, error) {
	s.tracksOnce.Do(func() {
		s.tracksRoot, s.tracksErr = nbt.ReadDatFile(filepath.Join(s.path, "data", trackFile))
	})
	return s.tracksRoot, s.tracksErr
}

// sourceEvidence turns a read error into the reason the mod stays declared.
//
// errors.Is et non os.IsNotExist : le paquet nbt enveloppe avec %w, et
// os.IsNotExist ne déroule pas les chaînes d'erreurs. Avec lui, l'absence d'un
// fichier remontait comme « illisible : … », traînant le chemin absolu de la
// machine et un texte d'erreur dans la langue du système — jusque dans la
// colonne evidence puis à l'écran. Factorisé parce que les trois sondes qui
// lisent un fichier posaient la même question, et que deux d'entre elles se
// trompaient de réponse.
func sourceEvidence(file string, err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return "aucun fichier data/" + file
	}
	return "data/" + file + " illisible : " + err.Error()
}

// probe decides whether a declared mod actually carries usable data.
//
// Chaque sonde rend l'état ET sa justification. La justification n'est pas un
// ornement : sans elle, l'interface ne peut qu'asséner « déclaré sans données »
// là où l'utilisateur veut savoir ce qui a été cherché et où.
type probe func(s *save) (model.ModState, string)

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

	s := &save{path: savePath}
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
			m.State, m.Evidence = p(s)
		}
		mods = append(mods, m)
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].ID < mods[j].ID })
	return mods, nil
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
	// Aucun mod retenu n'est « aucun mod » : NeoForge inscrit toujours au moins
	// minecraft et neoforge. Rendre une liste vide sans erreur ferait conclure à
	// une map de Minecraft nu, et l'outil désactiverait tout en silence.
	//
	// La garde porte sur declared et non sur entries : une liste non vide dont
	// toutes les entrées sont abîmées donne une map vide, et c'est ce silence-là
	// qu'il faut attraper.
	if len(declared) == 0 {
		return nil, fmt.Errorf("mods: aucun mod exploitable dans fml/LoadingModList : %s n'est pas une sauvegarde NeoForge", savePath)
	}
	return declared, nil
}

// probeCreate checks that the save holds a rail network at all.
//
// Create est le socle : sans voies, l'outil n'a rien à planifier. Il est traité
// comme les autres plutôt qu'en cas particulier, pour que l'absence de voies
// s'affiche comme un état plutôt que de faire échouer l'import.
func probeCreate(s *save) (model.ModState, string) {
	root, err := s.tracks()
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
// Le critère porte sur TrainLines et non sur l'existence du fichier : Elderland
// a bien les deux fichiers Navigator, dont un avec 3 trains et un journal de
// départs, mais zéro ligne. Un critère « le fichier existe » la classerait
// active, et l'outil chercherait des lignes qui n'existent pas.
func probeNavigator(s *save) (model.ModState, string) {
	root, err := nbt.ReadNBTFile(filepath.Join(s.path, "data", navigatorFile))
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
// domaine create: est la seule trace exploitable — relevé le 16/12/2026 :
// Elderland n'a que create:andesite, Midway y ajoute railways:monorail,
// railways:tieless et railways:blackstone_wide.
func probeRailways(s *save) (model.ModState, string) {
	root, err := s.tracks()
	if err != nil {
		return model.ModDeclared, sourceEvidence(trackFile, err)
	}
	// Le graphe Create est bidirectionnel : chaque tronçon est inscrit sur ses
	// deux nœuds d'extrémité, donc chaque matériau est rencontré deux fois.
	// Compter les rencontres annoncerait 126 voies tieless là où la map en a 63.
	// Mesuré le 17/12/2026 sur Midway : les trois matériaux railways: tombent
	// pile sur la moitié du nombre de tronçons dédoublonnés (126→63, 20→10,
	// 10→5), ce qui vaut mieux ici qu'un dédoublonnage par positions — la sonde
	// n'a besoin que d'un ordre de grandeur juste, pas de la topologie.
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
// Contrairement aux autres, ce mod a son propre fichier dans data/ : son absence
// suffit à conclure, sans avoir à lire create_tracks.dat.
func probeElectro(s *save) (model.ModState, string) {
	info, err := os.Stat(filepath.Join(s.path, "data", electroFile))
	if err != nil {
		// Comme les autres sondes : un fichier absent et un fichier illisible
		// (droits, erreur d'E/S) ne disent pas la même chose, et les confondre
		// ferait passer une panne pour une absence de mod.
		return model.ModDeclared, sourceEvidence(electroFile, err)
	}
	if info.Size() == 0 {
		return model.ModDeclared, "data/" + electroFile + " est vide"
	}
	return model.ModActive, fmt.Sprintf("data/%s de %d octets", electroFile, info.Size())
}
