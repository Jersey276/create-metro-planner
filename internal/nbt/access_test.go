package nbt

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// sample reproduit les formes réellement rencontrées dans les sauvegardes :
// largeurs d'entier mêlées, drapeaux à 0/1/127, compound imbriqué, liste vide.
func sample() Compound {
	return Compound{
		"octet":    int8(127),
		"court":    int16(-300),
		"entier":   int32(3334),
		"long":     int64(1446315),
		"flottant": float32(1.5),
		"double":   float64(-2.25),
		"nom":      "Admin Office",
		"uuid":     []int32{-1309179888, 2063223136, -1709643394, 878073138},
		"longs":    []int64{1, -1},
		"octets":   []byte{1, 2, 3},
		"liste":    []any{int32(1), int32(2)},
		"vide":     []any{},
		"actif":    int8(1),
		"inactif":  int8(0),
		"etat127":  int8(127),
		"imbrique": Compound{
			"profond": Compound{"feuille": "ok"},
		},
	}
}

func TestGetTypedAccessors(t *testing.T) {
	c := sample()

	if v, err := GetString(c, "nom"); err != nil || v != "Admin Office" {
		t.Errorf("GetString = %q (err %v)", v, err)
	}
	if v, err := GetCompound(c, "imbrique"); err != nil || len(v) != 1 {
		t.Errorf("GetCompound = %#v (err %v)", v, err)
	}
	if v, err := GetList(c, "liste"); err != nil || len(v) != 2 {
		t.Errorf("GetList = %#v (err %v)", v, err)
	}
	if v, err := GetIntArray(c, "uuid"); err != nil || len(v) != 4 {
		t.Errorf("GetIntArray = %#v (err %v)", v, err)
	}
	if v, err := GetLongArray(c, "longs"); err != nil || len(v) != 2 || v[1] != -1 {
		t.Errorf("GetLongArray = %#v (err %v)", v, err)
	}
	if v, err := GetByteArray(c, "octets"); err != nil || len(v) != 3 {
		t.Errorf("GetByteArray = %#v (err %v)", v, err)
	}
	if v, err := GetUUID(c, "uuid"); err != nil || v != "b1f78010-7afa-4960-9a18-e97e34565532" {
		t.Errorf("GetUUID = %q (err %v)", v, err)
	}
}

// GetInt élargit toutes les largeurs : Create n'est pas constant d'un champ à
// l'autre, et TotalDuration est un TAG_Long là où Leg.Reference est un TAG_Int.
func TestGetIntAcceptsEveryWidth(t *testing.T) {
	c := sample()
	cases := []struct {
		key  string
		want int64
	}{
		{"octet", 127},
		{"court", -300},
		{"entier", 3334},
		{"long", 1446315},
	}
	for _, tc := range cases {
		got, err := GetInt(c, tc.key)
		if err != nil {
			t.Errorf("GetInt(%q) : %v", tc.key, err)
			continue
		}
		if got != tc.want {
			t.Errorf("GetInt(%q) = %d, attendu %d", tc.key, got, tc.want)
		}
	}

	if _, err := GetInt(c, "nom"); err == nil {
		t.Error("GetInt sur une chaîne : aucune erreur")
	}
}

func TestGetFloatAcceptsBothWidths(t *testing.T) {
	c := sample()
	if v, err := GetFloat(c, "flottant"); err != nil || v != 1.5 {
		t.Errorf("GetFloat(flottant) = %v (err %v), attendu 1.5", v, err)
	}
	if v, err := GetFloat(c, "double"); err != nil || v != -2.25 {
		t.Errorf("GetFloat(double) = %v (err %v), attendu -2.25", v, err)
	}
	if _, err := GetFloat(c, "entier"); err == nil {
		t.Error("GetFloat sur un entier : aucune erreur")
	}
}

// NBT n'a pas de booléen : toute valeur non nulle vaut vrai. Les drapeaux
// relevés en F1 portent 0, 1 ou 127.
func TestGetBool(t *testing.T) {
	c := sample()
	for _, tc := range []struct {
		key  string
		want bool
	}{
		{"actif", true},
		{"inactif", false},
		{"etat127", true},
	} {
		got, err := GetBool(c, tc.key)
		if err != nil {
			t.Errorf("GetBool(%q) : %v", tc.key, err)
			continue
		}
		if got != tc.want {
			t.Errorf("GetBool(%q) = %v, attendu %v", tc.key, got, tc.want)
		}
	}
	if _, err := GetBool(c, "nom"); err == nil {
		t.Error("GetBool sur une chaîne : aucune erreur")
	}
}

func TestGetWalksNestedPath(t *testing.T) {
	c := sample()

	if v, err := GetString(c, "imbrique", "profond", "feuille"); err != nil || v != "ok" {
		t.Errorf("chemin imbriqué = %q (err %v)", v, err)
	}

	// Traverser autre chose qu'un compound doit le dire explicitement, et non
	// se présenter comme un champ absent.
	_, err := Get(c, "nom", "suite")
	if err == nil {
		t.Fatal("traversée d'une chaîne : aucune erreur")
	}
	if !errors.Is(err, ErrWrongType) {
		t.Errorf("erreur = %v, attendu ErrWrongType", err)
	}
	if !strings.Contains(err.Error(), "attendu un compound") {
		t.Errorf("erreur = %q, attendu qu'elle parle de compound", err)
	}

	// Le chemin fautif doit être nommé en entier.
	_, err = Get(c, "imbrique", "absent")
	if err == nil {
		t.Fatal("champ absent : aucune erreur")
	}
	if !errors.Is(err, ErrFieldMissing) {
		t.Errorf("erreur = %v, attendu ErrFieldMissing", err)
	}
	if !strings.Contains(err.Error(), "imbrique/absent") {
		t.Errorf("erreur = %q, attendu le chemin complet", err)
	}

	// Un segment INTERMÉDIAIRE absent reste un champ absent, et non un type
	// inattendu. Sans garde dédiée, l'assertion de compound qui suit verrait un
	// nil et parlerait de type : un extracteur traitant l'absence comme normale
	// la prendrait alors pour une anomalie. C'est D-08 qui se joue ici, et le
	// cas du dernier segment ci-dessus ne le couvre pas.
	_, err = Get(c, "absent", "feuille")
	if err == nil {
		t.Fatal("segment intermédiaire absent : aucune erreur")
	}
	if !errors.Is(err, ErrFieldMissing) {
		t.Errorf("erreur = %v, attendu ErrFieldMissing", err)
	}
	if errors.Is(err, ErrWrongType) {
		t.Errorf("erreur = %v, ne doit pas se présenter comme un type inattendu", err)
	}
	// Le chemin s'arrête au segment fautif, sans mentionner la suite.
	if !strings.Contains(err.Error(), "absent") || strings.Contains(err.Error(), "feuille") {
		t.Errorf("erreur = %q, attendu le segment fautif seul", err)
	}

	if _, err := Get(c); err == nil {
		t.Error("chemin vide : aucune erreur")
	}
}

// Le message d'erreur nomme le type NBT, pas le type Go : c'est la structure de
// la sauvegarde que l'utilisateur lit.
func TestErrorsNameNBTTypes(t *testing.T) {
	c := sample()
	_, err := GetString(c, "entier")
	if err == nil {
		t.Fatal("aucune erreur")
	}
	if !errors.Is(err, ErrWrongType) {
		t.Errorf("erreur = %v, attendu ErrWrongType", err)
	}
	if !strings.Contains(err.Error(), "TAG_Int") {
		t.Errorf("erreur = %q, attendu qu'elle mentionne TAG_Int", err)
	}
}

func TestFallbackAccessors(t *testing.T) {
	c := sample()

	// Valeur présente : le repli ne s'applique pas.
	if v := GetStringOr(c, "défaut", "nom"); v != "Admin Office" {
		t.Errorf("GetStringOr = %q, attendu la valeur lue", v)
	}
	if v := GetIntOr(c, -1, "entier"); v != 3334 {
		t.Errorf("GetIntOr = %d, attendu 3334", v)
	}
	if v := GetFloatOr(c, -1, "flottant"); v != 1.5 {
		t.Errorf("GetFloatOr = %v, attendu 1.5", v)
	}
	if v := GetBoolOr(c, false, "actif"); !v {
		t.Error("GetBoolOr = false, attendu true")
	}
	if v := GetUUIDOr(c, "", "uuid"); v != "b1f78010-7afa-4960-9a18-e97e34565532" {
		t.Errorf("GetUUIDOr = %q, attendu la valeur lue", v)
	}
	if v := ListOrEmpty(c, "liste"); len(v) != 2 {
		t.Errorf("ListOrEmpty = %d éléments, attendu 2", len(v))
	}

	// Champ absent : le repli s'applique.
	if v := GetStringOr(c, "défaut", "absent"); v != "défaut" {
		t.Errorf("GetStringOr(absent) = %q, attendu le repli", v)
	}
	if v := GetIntOr(c, -1, "absent"); v != -1 {
		t.Errorf("GetIntOr(absent) = %d, attendu -1", v)
	}
	if v := GetFloatOr(c, math.NaN(), "absent"); !math.IsNaN(v) {
		t.Errorf("GetFloatOr(absent) = %v, attendu le repli", v)
	}
	if v := GetBoolOr(c, true, "absent"); !v {
		t.Error("GetBoolOr(absent) = false, attendu le repli true")
	}
	// Un identifiant absent est le cas normal : extrait_train.graph_uuid est
	// nullable parce qu'un train sur 38 ne déclare aucun graphe sur Midway.
	if v := GetUUIDOr(c, "", "absent"); v != "" {
		t.Errorf("GetUUIDOr(absent) = %q, attendu le repli vide", v)
	}

	// Mauvais type : le repli s'applique aussi, sans panique.
	if v := GetStringOr(c, "défaut", "entier"); v != "défaut" {
		t.Errorf("GetStringOr(mauvais type) = %q, attendu le repli", v)
	}
	if v := GetUUIDOr(c, "", "entier"); v != "" {
		t.Errorf("GetUUIDOr(mauvais type) = %q, attendu le repli vide", v)
	}
	// Un tableau de la mauvaise taille passe GetIntArray mais pas UUIDFromInts :
	// c'est la seconde branche de repli, distincte de l'absence.
	if v := GetUUIDOr(Compound{"court": []int32{1, 2}}, "", "court"); v != "" {
		t.Errorf("GetUUIDOr(tableau court) = %q, attendu le repli vide", v)
	}
	// L'UUID nul veut dire « aucun » : le rendre tel quel créerait un rattachement
	// vers un identifiant que rien ne porte.
	if v := GetUUIDOr(Compound{"nul": []int32{0, 0, 0, 0}}, "", "nul"); v != "" {
		t.Errorf("GetUUIDOr(UUID nul) = %q, attendu le repli vide", v)
	}

	// Une liste absente se parcourt comme une liste vide, pas comme nil : les
	// sauvegardes mélangent les deux pour un même champ.
	if v := ListOrEmpty(c, "absent"); v == nil || len(v) != 0 {
		t.Errorf("ListOrEmpty(absent) = %#v, attendu une liste vide non nulle", v)
	}
}

func TestHas(t *testing.T) {
	c := sample()
	if !Has(c, "nom") {
		t.Error("Has(nom) = false")
	}
	if !Has(c, "imbrique", "profond", "feuille") {
		t.Error("Has sur un chemin imbriqué = false")
	}
	if Has(c, "absent") {
		t.Error("Has(absent) = true")
	}
	// Une liste vide existe : Has ne doit pas confondre « vide » et « absent ».
	if !Has(c, "vide") {
		t.Error("Has(vide) = false alors que le champ existe")
	}
}

// Les sentinelles valent pour TOUS les accesseurs, y compris les trois qui ne
// passent pas par getAs : un extracteur traite l'absence comme normale (champ
// facultatif) et le mauvais type comme une anomalie. Si l'un d'eux omet le
// wrap, l'appelant classe une donnée malformée parmi les absences bénignes.
func TestEveryAccessorWrapsSentinels(t *testing.T) {
	c := sample()

	// Un champ existant, mais du mauvais type pour l'accesseur appelé.
	wrongType := map[string]func() error{
		"GetCompound": func() error { _, err := GetCompound(c, "nom"); return err },
		"GetString":   func() error { _, err := GetString(c, "entier"); return err },
		"GetList":     func() error { _, err := GetList(c, "nom"); return err },
		"GetIntArray": func() error { _, err := GetIntArray(c, "nom"); return err },
		"GetLongArr":  func() error { _, err := GetLongArray(c, "nom"); return err },
		"GetByteArr":  func() error { _, err := GetByteArray(c, "nom"); return err },
		"GetInt":      func() error { _, err := GetInt(c, "nom"); return err },
		"GetFloat":    func() error { _, err := GetFloat(c, "nom"); return err },
		"GetBool":     func() error { _, err := GetBool(c, "nom"); return err },
		"GetUUID":     func() error { _, err := GetUUID(c, "nom"); return err },
	}
	for name, call := range wrongType {
		err := call()
		if err == nil {
			t.Errorf("%s sur un champ du mauvais type : aucune erreur", name)
			continue
		}
		if !errors.Is(err, ErrWrongType) {
			t.Errorf("%s = %v, attendu ErrWrongType", name, err)
		}
		if errors.Is(err, ErrFieldMissing) {
			t.Errorf("%s = %v, ne doit pas se présenter comme un champ absent", name, err)
		}
	}

	// Le même ensemble, sur un champ qui n'existe pas.
	missing := map[string]func() error{
		"GetCompound": func() error { _, err := GetCompound(c, "absent"); return err },
		"GetString":   func() error { _, err := GetString(c, "absent"); return err },
		"GetList":     func() error { _, err := GetList(c, "absent"); return err },
		"GetIntArray": func() error { _, err := GetIntArray(c, "absent"); return err },
		"GetLongArr":  func() error { _, err := GetLongArray(c, "absent"); return err },
		"GetByteArr":  func() error { _, err := GetByteArray(c, "absent"); return err },
		"GetInt":      func() error { _, err := GetInt(c, "absent"); return err },
		"GetFloat":    func() error { _, err := GetFloat(c, "absent"); return err },
		"GetBool":     func() error { _, err := GetBool(c, "absent"); return err },
		"GetUUID":     func() error { _, err := GetUUID(c, "absent"); return err },
	}
	for name, call := range missing {
		err := call()
		if err == nil {
			t.Errorf("%s sur un champ absent : aucune erreur", name)
			continue
		}
		if !errors.Is(err, ErrFieldMissing) {
			t.Errorf("%s = %v, attendu ErrFieldMissing", name, err)
		}
		if errors.Is(err, ErrWrongType) {
			t.Errorf("%s = %v, ne doit pas se présenter comme un type inattendu", name, err)
		}
	}
}

func TestTagTypeString(t *testing.T) {
	cases := map[TagType]string{
		TagEnd:       "TAG_End",
		TagByte:      "TAG_Byte",
		TagShort:     "TAG_Short",
		TagInt:       "TAG_Int",
		TagLong:      "TAG_Long",
		TagFloat:     "TAG_Float",
		TagDouble:    "TAG_Double",
		TagByteArray: "TAG_Byte_Array",
		TagString:    "TAG_String",
		TagList:      "TAG_List",
		TagCompound:  "TAG_Compound",
		TagIntArray:  "TAG_Int_Array",
		TagLongArray: "TAG_Long_Array",
	}
	for tt, want := range cases {
		if got := tt.String(); got != want {
			t.Errorf("TagType(%d).String() = %q, attendu %q", byte(tt), got, want)
		}
	}
	if got := TagType(99).String(); !strings.Contains(got, "99") {
		t.Errorf("type inconnu = %q, attendu qu'il porte le numéro", got)
	}
}

func TestGoTypeNamesEveryPayload(t *testing.T) {
	// Une tranche plutôt qu'une map : les types composés ne sont pas
	// comparables et ne peuvent donc pas servir de clé.
	cases := []struct {
		v    any
		want string
	}{
		{int8(1), "TAG_Byte"},
		{int16(1), "TAG_Short"},
		{int32(1), "TAG_Int"},
		{int64(1), "TAG_Long"},
		{float32(1), "TAG_Float"},
		{float64(1), "TAG_Double"},
		{[]byte{1}, "TAG_Byte_Array"},
		{"x", "TAG_String"},
		{[]any{}, "TAG_List"},
		{Compound{}, "TAG_Compound"},
		{[]int32{1}, "TAG_Int_Array"},
		{[]int64{1}, "TAG_Long_Array"},
		// Hors des types que le décodeur produit : le repli doit rester lisible.
		{nil, "nil"},
		{struct{}{}, "struct {}"},
	}
	for _, tc := range cases {
		if got := goType(tc.v); got != tc.want {
			t.Errorf("goType(%#v) = %q, attendu %q", tc.v, got, tc.want)
		}
	}
}
