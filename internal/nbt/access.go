package nbt

import (
	"errors"
	"fmt"
	"strings"
)

// Accès typés aux valeurs décodées. Les erreurs distinguent « champ absent » de
// « champ d'un autre type », pour qu'une faute de frappe sur un nom ne passe pas
// pour une donnée manquante. GetXxx rend cette erreur ; GetXxxOr rend une valeur
// de repli, pour les champs facultatifs — nombreux dans les sauvegardes.

// Les deux natures d'échec, données comme sentinelles plutôt que seulement dans
// le texte du message : un extracteur traite souvent l'absence comme normale
// (champ facultatif) et le mauvais type comme une anomalie à signaler. Sans
// sentinelle il ne peut les séparer qu'en cherchant une sous-chaîne, ce qui se
// casse au premier remaniement de la phrase.
var (
	// ErrFieldMissing is returned when a path names no existing field.
	ErrFieldMissing = errors.New("champ absent")
	// ErrWrongType is returned when a field exists but holds another NBT type.
	ErrWrongType = errors.New("type inattendu")
)

// Get walks a path of compound keys and returns the value found.
//
// Le chemin est donné clé par clé : Get(c, "Owner", "Name"). Chaque étape doit
// être un compound, sauf la dernière.
func Get(c Compound, path ...string) (any, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("nbt: chemin vide")
	}
	cur := c
	// Les étapes intermédiaires doivent toutes être des compounds ; la dernière
	// est la valeur cherchée, de n'importe quel type.
	for i, key := range path[:len(path)-1] {
		v, ok := cur[key]
		if !ok {
			return nil, fmt.Errorf("nbt: %w : %s", ErrFieldMissing, strings.Join(path[:i+1], "/"))
		}
		next, ok := v.(Compound)
		if !ok {
			return nil, fmt.Errorf("nbt: %w : %s est %s, attendu un compound", ErrWrongType,
				strings.Join(path[:i+1], "/"), goType(v))
		}
		cur = next
	}
	last := path[len(path)-1]
	v, ok := cur[last]
	if !ok {
		return nil, fmt.Errorf("nbt: %w : %s", ErrFieldMissing, strings.Join(path, "/"))
	}
	return v, nil
}

// GetCompound returns the compound at path.
func GetCompound(c Compound, path ...string) (Compound, error) {
	return getAs[Compound](c, "un compound", path...)
}

// GetString returns the string at path.
func GetString(c Compound, path ...string) (string, error) {
	return getAs[string](c, "une chaîne", path...)
}

// GetList returns the list at path.
func GetList(c Compound, path ...string) ([]any, error) {
	return getAs[[]any](c, "une liste", path...)
}

// GetIntArray returns the int array at path.
func GetIntArray(c Compound, path ...string) ([]int32, error) {
	return getAs[[]int32](c, "un TAG_Int_Array", path...)
}

// GetLongArray returns the long array at path.
func GetLongArray(c Compound, path ...string) ([]int64, error) {
	return getAs[[]int64](c, "un TAG_Long_Array", path...)
}

// GetByteArray returns the byte array at path.
func GetByteArray(c Compound, path ...string) ([]byte, error) {
	return getAs[[]byte](c, "un TAG_Byte_Array", path...)
}

// GetInt returns an integer at path, whatever its NBT width.
//
// Create n'est pas constant sur la largeur : un même champ peut être TAG_Byte
// ici et TAG_Int là, et TotalDuration est un TAG_Long là où Leg.Reference est un
// TAG_Int. Exiger la largeur exacte obligerait chaque appelant à la connaître ;
// on élargit donc vers int64, sans perte.
func GetInt(c Compound, path ...string) (int64, error) {
	v, err := Get(c, path...)
	if err != nil {
		return 0, err
	}
	switch n := v.(type) {
	case int8:
		return int64(n), nil
	case int16:
		return int64(n), nil
	case int32:
		return int64(n), nil
	case int64:
		return n, nil
	default:
		return 0, fmt.Errorf("nbt: %w : %s est %s, attendu un entier", ErrWrongType,
			strings.Join(path, "/"), goType(v))
	}
}

// GetFloat returns a floating-point value at path, of either NBT width.
func GetFloat(c Compound, path ...string) (float64, error) {
	v, err := Get(c, path...)
	if err != nil {
		return 0, err
	}
	switch n := v.(type) {
	case float32:
		return float64(n), nil
	case float64:
		return n, nil
	default:
		return 0, fmt.Errorf("nbt: %w : %s est %s, attendu un flottant", ErrWrongType,
			strings.Join(path, "/"), goType(v))
	}
}

// GetBool reads a TAG_Byte used as a flag.
//
// NBT n'a pas de booléen : Create emploie un TAG_Byte, où toute valeur non nulle
// vaut vrai. Les drapeaux relevés en F1 portent 0, 1 ou 127 — d'où le test de
// non-nullité plutôt qu'une égalité à 1.
func GetBool(c Compound, path ...string) (bool, error) {
	n, err := GetInt(c, path...)
	if err != nil {
		return false, err
	}
	return n != 0, nil
}

// GetUUID reads a Create stable identifier at path.
//
// C'est le cas d'usage le plus fréquent : les identifiants stables rattachent
// toutes les données saisies (voir UUIDFromInts).
func GetUUID(c Compound, path ...string) (string, error) {
	v, err := GetIntArray(c, path...)
	if err != nil {
		return "", err
	}
	u, err := UUIDFromInts(v)
	if err != nil {
		return "", fmt.Errorf("%s : %w", strings.Join(path, "/"), err)
	}
	return u, nil
}

// GetStringOr returns the string at path, or def if absent or of another type.
func GetStringOr(c Compound, def string, path ...string) string {
	if v, err := GetString(c, path...); err == nil {
		return v
	}
	return def
}

// GetIntOr returns the integer at path, or def if absent or of another type.
func GetIntOr(c Compound, def int64, path ...string) int64 {
	if v, err := GetInt(c, path...); err == nil {
		return v
	}
	return def
}

// GetFloatOr returns the float at path, or def if absent or of another type.
func GetFloatOr(c Compound, def float64, path ...string) float64 {
	if v, err := GetFloat(c, path...); err == nil {
		return v
	}
	return def
}

// GetBoolOr returns the flag at path, or def if absent or of another type.
func GetBoolOr(c Compound, def bool, path ...string) bool {
	if v, err := GetBool(c, path...); err == nil {
		return v
	}
	return def
}

// GetUUIDOr returns the identifier at path, or def if absent or malformed.
//
// Un identifiant facultatif est le cas normal dans ces sauvegardes : un train
// sur 38 ne déclare aucun graphe sur Midway, et les rattachements de ligne et de
// groupe de gares sont nullables pour la même raison.
func GetUUIDOr(c Compound, def string, path ...string) string {
	if v, err := GetUUID(c, path...); err == nil {
		return v
	}
	return def
}

// ListOrEmpty returns the list at path, or an empty list if absent.
//
// Un repli vide plutôt que nil : une liste absente et une liste vide se
// parcourent pareil, et les sauvegardes mélangent les deux pour le même champ.
func ListOrEmpty(c Compound, path ...string) []any {
	if v, err := GetList(c, path...); err == nil {
		return v
	}
	return []any{}
}

// Has reports whether path exists, whatever its type.
func Has(c Compound, path ...string) bool {
	_, err := Get(c, path...)
	return err == nil
}

// getAs resolves path then asserts the Go type the decoder produces.
func getAs[T any](c Compound, want string, path ...string) (T, error) {
	var zero T
	v, err := Get(c, path...)
	if err != nil {
		return zero, err
	}
	t, ok := v.(T)
	if !ok {
		return zero, fmt.Errorf("nbt: %w : %s est %s, attendu %s", ErrWrongType,
			strings.Join(path, "/"), goType(v), want)
	}
	return t, nil
}

// tagOf reports the NBT tag a decoded Go value came from.
//
// Inverse de ce que readPayload produit. Rend un TagType plutôt qu'une chaîne,
// pour que les noms restent écrits une seule fois — dans TagType.String() — et
// ne divergent pas si un type Go change de tag.
//
// Une valeur d'un type que le décodeur ne produit pas rend TagEnd, false.
func tagOf(v any) (TagType, bool) {
	switch v.(type) {
	case int8:
		return TagByte, true
	case int16:
		return TagShort, true
	case int32:
		return TagInt, true
	case int64:
		return TagLong, true
	case float32:
		return TagFloat, true
	case float64:
		return TagDouble, true
	case []byte:
		return TagByteArray, true
	case string:
		return TagString, true
	case []any:
		return TagList, true
	case Compound:
		return TagCompound, true
	case []int32:
		return TagIntArray, true
	case []int64:
		return TagLongArray, true
	default:
		return TagEnd, false
	}
}

// goType names the NBT type behind a decoded Go value, for error messages.
//
// Le nom NBT est plus parlant que le nom Go : l'utilisateur lit la structure de
// la sauvegarde, pas celle du décodeur.
func goType(v any) string {
	if t, ok := tagOf(v); ok {
		return t.String()
	}
	if v == nil {
		// En NBT l'absence de valeur se dit TAG_End, mais un nil Go dans un
		// compound décodé n'en vient pas : c'est une valeur jamais écrite.
		return "nil"
	}
	return fmt.Sprintf("%T", v)
}
