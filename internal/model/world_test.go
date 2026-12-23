package model

import "testing"

// Un mod non déclaré est absent, et non une erreur : c'est le cas nominal d'une
// map qui ne l'installe pas, et l'orchestrateur doit pouvoir poser la question
// sans distinguer « pas trouvé » de « pas demandé ».
func TestModStateOfUnknownModIsAbsent(t *testing.T) {
	w := World{Mods: []Mod{{ID: "create", State: ModActive}}}
	if got := w.ModState("inexistant"); got != ModAbsent {
		t.Errorf("état = %q, attendu %q", got, ModAbsent)
	}
	if w.IsModActive("inexistant") {
		t.Error("un mod absent ne doit pas être actif")
	}
}

// IsModActive distingue « actif » de « déclaré » : c'est le seul critère qui
// autorise l'orchestrateur à appeler un extracteur (décision D-03, contrat
// reader.Extractor). Un IsModActive qui rendrait vrai sur « déclaré » ferait
// chercher des données inexistantes.
func TestIsModActiveRejectsDeclared(t *testing.T) {
	w := World{Mods: []Mod{
		{ID: "create", State: ModActive},
		{ID: "createrailwaysnavigator", State: ModDeclared},
		{ID: "electroenergetics", State: ModAbsent},
	}}
	if !w.IsModActive("create") {
		t.Error("un mod actif doit être actif")
	}
	if w.IsModActive("createrailwaysnavigator") {
		t.Error("un mod déclaré sans données ne doit pas être actif")
	}
	if w.IsModActive("electroenergetics") {
		t.Error("un mod absent ne doit pas être actif")
	}
}

// Un World sans aucun mod relevé ne doit pas activer de fonction : c'est l'état
// d'un World fraîchement construit, avant toute détection.
func TestEmptyWorldActivatesNothing(t *testing.T) {
	var w World
	if got := w.ModState("create"); got != ModAbsent {
		t.Errorf("état = %q, attendu %q", got, ModAbsent)
	}
	if w.IsModActive("create") {
		t.Error("un World vide ne doit activer aucun mod")
	}
}

// WasSkipped distingue l'extracteur qui n'a pas tourné de celui qui n'a rien
// trouvé : c'est ce qui évite qu'une tranche vide passe pour une disparition.
func TestWasSkipped(t *testing.T) {
	w := World{Skipped: []string{ModNavigator}}
	if !w.WasSkipped(ModNavigator) {
		t.Error("l'extracteur noté sauté n'est pas reconnu")
	}
	if w.WasSkipped("create") {
		t.Error("un extracteur qui a tourné est donné pour sauté")
	}
	var vierge World
	if vierge.WasSkipped(ModNavigator) {
		t.Error("aucun extracteur sauté, et pourtant reconnu comme tel")
	}
}
