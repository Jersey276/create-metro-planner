package nbt

import "testing"

func TestUUIDFromInts(t *testing.T) {
	// Valeurs relevées en F1 sur Midway : la ligne D refondue.
	got, err := UUIDFromInts([]int32{-1309179888, 2063223136, -1709643394, 878073138})
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	// Préfixe b1f78010 : c'est bien la ligne D identifiée en F1.
	const want = "b1f78010-7afa-4960-9a18-e97e34565532"
	if got != want {
		t.Errorf("UUIDFromInts = %q, attendu %q", got, want)
	}
}

func TestUUIDFromIntsWrongLength(t *testing.T) {
	if _, err := UUIDFromInts([]int32{1, 2, 3}); err == nil {
		t.Error("attendu une erreur pour 3 entiers, aucune reçue")
	}
}
