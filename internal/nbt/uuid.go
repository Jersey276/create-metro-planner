package nbt

import "fmt"

// UUIDFromInts decodes a Minecraft UUID.
//
// Create stocke ses identifiants en TAG_Int_Array de 4 entiers signés 32 bits,
// gros-boutiste (confirmé en F1). Ce sont ces UUID qui rattachent les données
// saisies, jamais les noms, qui changent.
func UUIDFromInts(v []int32) (string, error) {
	if len(v) != 4 {
		return "", fmt.Errorf("nbt: un UUID attend 4 entiers, %d reçus", len(v))
	}
	hi := uint64(uint32(v[0]))<<32 | uint64(uint32(v[1]))
	lo := uint64(uint32(v[2]))<<32 | uint64(uint32(v[3]))
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		hi>>32, (hi>>16)&0xffff, hi&0xffff, lo>>48, lo&0xffff_ffff_ffff), nil
}
