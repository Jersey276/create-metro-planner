package mods

import "testing"

// Le critère porte sur l'espace de noms, pas sur une liste close de matériaux :
// une liste close classerait « déclaré » une map n'utilisant qu'un matériau
// ajouté par une version plus récente du mod — exactement le cas où l'outil doit
// s'activer. Les quatre premiers cas sont les matériaux relevés sur les maps le
// 16/12/2026 ; le cinquième est l'hypothétique matériau futur.
func TestIsRailwaysMaterial(t *testing.T) {
	cases := map[string]bool{
		"railways:monorail":          true,
		"railways:tieless":           true,
		"railways:blackstone_wide":   true,
		"railways:inventé_plus_tard": true,
		"create:andesite":            false,
		"":                           false,
		// Un matériau d'un autre mod ne doit pas activer Steam 'n' Rails : le
		// préfixe doit être en tête, pas n'importe où.
		"autre:railways:piege": false,
		"railways":             false,
	}
	for material, want := range cases {
		if got := isRailwaysMaterial(material); got != want {
			t.Errorf("isRailwaysMaterial(%q) = %v, attendu %v", material, got, want)
		}
	}
}

// L'ordre est trié : la justification finit dans extrait_mod et dans
// l'interface, où un ordre variable ferait croire à un changement de la map d'un
// import à l'autre. Le parcours d'une map Go étant volontairement aléatoire,
// seule une garantie explicite tient — et un seul passage ne la prouve pas.
func TestDescribeCountsIsStable(t *testing.T) {
	counts := map[string]int{
		"railways:tieless":         126,
		"railways:monorail":        10,
		"railways:blackstone_wide": 20,
	}
	want := "railways:blackstone_wide (20), railways:monorail (10), railways:tieless (126)"
	for i := range 20 {
		if got := describeCounts(counts); got != want {
			t.Fatalf("passage %d : describeCounts = %q, attendu %q", i, got, want)
		}
	}
}

func TestDescribeCountsOnEmptyMap(t *testing.T) {
	if got := describeCounts(nil); got != "" {
		t.Errorf("describeCounts(nil) = %q, attendu une chaîne vide", got)
	}
}
