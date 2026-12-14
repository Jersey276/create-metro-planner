// Élague un fichier de région Anvil : ne conserve que les chunks demandés,
// en produisant un fichier toujours valide.
//
// Un .mca est composé d'une table d'index de 4096 octets (1024 entrées de
// 4 octets : offset sur 3 octets en secteurs de 4 Kio, puis taille), d'une
// table d'horodatages de 4096 octets, puis des chunks. Vider une entrée de la
// table d'index suffit à déclarer le chunk absent : Minecraft le regénérera.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	sectorSize = 4096
	entries    = 1024
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("usage: prune <source.mca> <dest.mca> <cx,cz> [cx,cz ...]")
		fmt.Println("  cx,cz : coordonnées de chunk ABSOLUES à conserver")
		os.Exit(2)
	}
	src, dst := os.Args[1], os.Args[2]

	keep := map[int]bool{}
	for _, a := range os.Args[3:] {
		p := strings.Split(a, ",")
		if len(p) != 2 {
			fmt.Printf("coordonnée invalide : %q\n", a)
			os.Exit(2)
		}
		cx, _ := strconv.Atoi(p[0])
		cz, _ := strconv.Atoi(p[1])
		// Index dans la table : (x mod 32) + (z mod 32) * 32
		idx := mod32(cx) + mod32(cz)*32
		keep[idx] = true
	}

	data, err := os.ReadFile(src)
	if err != nil {
		fmt.Println("lecture:", err)
		os.Exit(1)
	}
	if len(data) < 2*sectorSize {
		fmt.Println("fichier trop court pour être un .mca")
		os.Exit(1)
	}

	// Nouveau fichier : les deux tables, puis les chunks conservés, réécrits
	// à la suite pour éliminer les trous.
	out := make([]byte, 2*sectorSize)
	copy(out[sectorSize:], data[sectorSize:2*sectorSize]) // horodatages conservés

	kept, dropped := 0, 0
	for i := 0; i < entries; i++ {
		off := int(data[i*4])<<16 | int(data[i*4+1])<<8 | int(data[i*4+2])
		cnt := int(data[i*4+3])
		if off == 0 || cnt == 0 {
			continue // chunk déjà absent
		}
		if !keep[i] {
			dropped++
			// Entrée laissée à zéro dans out : chunk déclaré absent.
			continue
		}
		start, end := off*sectorSize, (off+cnt)*sectorSize
		if end > len(data) {
			fmt.Printf("chunk %d hors limites, ignoré\n", i)
			continue
		}
		// Position du chunk dans le nouveau fichier, en secteurs.
		newOff := len(out) / sectorSize
		out = append(out, data[start:end]...)
		binary.BigEndian.PutUint32(out[i*4:], uint32(newOff)<<8|uint32(cnt))
		kept++
	}

	if err := os.WriteFile(dst, out, 0o644); err != nil {
		fmt.Println("écriture:", err)
		os.Exit(1)
	}
	fmt.Printf("%s : %d chunks conservés, %d retirés — %.1f Mo -> %.2f Mo\n",
		dst, kept, dropped,
		float64(len(data))/1024/1024, float64(len(out))/1024/1024)
}

func mod32(v int) int {
	m := v % 32
	if m < 0 {
		m += 32
	}
	return m
}
