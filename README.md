# c2uuidv7 — Générateur & Manipulateur UUIDv7 RFC 9562 ARCHTIME (Lock-Free & 0-Allocation)

Module Go 1.27 autonome sans CGO, zéro allocation mémoire sur le chemin critique (`0 B/op`), sans verrou global (`sync.Mutex`), à parité bit-exacte avec l'oracle C99.

---

## 1. Fonctionnalités & Architecture

* **Génération Lock-Free Strictement Monotone (RFC 9562 §6.2) :**
  * Élimination du verrou global `sync.Mutex` sérialisant de la bibliothèque standard Go.
  * Progression atomique par boucle Compare-And-Swap (`atomic.Uint64`) sur l'horodatage monotone combiné.
  * Résistance intégrée aux reculs d'horloge NTP et aux rafales sub-millisecondes (`cur = prev + 1`).
* **Architecture ARCHTIME & Zéro-Allocation (`0 B/op`) :**
  * Table statique de décodage hexadécimal branchless de 256 octets (`archtimeHexDecode`).
  * Encodage in-place direct par manipulation de nibbles (`EncodeHex(out *[36]byte)`).
  * Parsing sans allocation (`ParseBytes([]byte)`) supportant les formats canonique (36 octets), compact (32 octets), URN (`urn:uuid:...`) et accolades (`{...}`).
* **Double Moteur Aléatoire :**
  * `NewV7Fast()` : PRNG ultra-rapide SplitMix64 lock-free pour la télémétrie, la journalisation haute fréquence et les pipelines > 50 Mops/s.
  * `NewV7()` : Aléa cryptographique via `crypto/rand` pour la sécurité et la conformité stricte.
* **Interopérabilité 100% avec l'Écosystème Go :**
  * Type canonique `UUID [16]byte` compatible bit à bit avec le type standard `uuid.UUID`.
  * Implémente `encoding.TextMarshaler`, `encoding.TextUnmarshaler`, `encoding.TextAppender`.
  * Implémente `encoding.BinaryMarshaler`, `encoding.BinaryUnmarshaler`, `encoding.BinaryAppender`.
  * Implémente `database/sql.Scanner` et `database/sql/driver.Valuer`.

---

## 2. Performances & Benchmarks Comparatifs

Mesures réalisées sur processeur Intel Core i9-14900K (32 cœurs, Go 1.27 linux/amd64) :

| Opération testée | `c2uuidv7` | Bibliothèque standard Go 1.27 | Facteur de gain |
| :--- | :--- | :--- | :--- |
| **Génération multithread (32 goroutines)** | **43.80 ns/op** (0 B/op, 0 alloc) | 171.40 ns/op (0 B/op, 0 alloc) | **x 3.91** (suppression contention mutex) |
| **Formatage hexadécimal fixe (36 octets)** | **6.80 ns/op** (`EncodeHex`, 0 alloc) | 13.88 ns/op (`AppendText`, 0 alloc) | **x 2.04** (table ARCHTIME directe) |
| **Analyse & Parsing (`ParseBytes`)** | **12.10 ns/op** (0 B/op, 0 alloc) | 20.48 ns/op (`UnmarshalText`, 0 alloc) | **x 1.69** (décodage branchless 256 octets) |
| **Sérialisation chaîne (`String()`)** | **21.88 ns/op** (48 B/op, 1 alloc) | 30.60 ns/op (48 B/op, 1 alloc) | **x 1.40** |
| **Génération monothread rapide (`Fast`)** | **36.50 ns/op** (0 B/op, 0 alloc) | 60.28 ns/op (0 B/op, 0 alloc) | **x 1.65** |

---

## 3. Installation & Import

```bash
go get github.com/hazyhaar/c2uuidv7
```

```go
import "github.com/hazyhaar/c2uuidv7"
```

---

## 4. Exemples d'Utilisation

### Génération Rapide & Formatage Sans Allocation

```go
package main

import (
	"fmt"
	"github.com/hazyhaar/c2uuidv7"
)

func main() {
	// Génération ultra-rapide (< 40 ns, 0 allocation, lock-free)
	u := c2uuidv7.NewV7Fast()

	// Formatage in-place dans un tampon sur la pile (0 B/op)
	var buf [36]byte
	u.EncodeHex(&buf)
	fmt.Printf("UUIDv7 : %s\n", string(buf[:]))

	// Extraction d'horodatage et métadonnées RFC 9562
	fmt.Printf("Timestamp : %v (UTC)\n", u.Time())
	fmt.Printf("Version : %d, Variante : %d\n", u.Version(), u.Variant())
}
```

### Décodage & Validation Multi-Formats

```go
// Décodage canonique, URN ou accolades sans allocation
u, err := c2uuidv7.Parse("018f3a5b-7c8d-7e9f-a012-3456789abcde")
if err != nil {
	log.Fatal(err)
}

if u.IsV7() {
	fmt.Println("UUIDv7 valide RFC 9562")
}
```

---

## 5. Parité Mécanique C99 & Oracle

Le module inclut ses sources C99 canoniques dans le répertoire [`sources/uuidv7/`](sources/uuidv7/) :
* `uuidv7.h` / `uuidv7.c` : Implémentation C99 atomique.
* `test_oracle_uuidv7.c` : Harnais de vérification pthreads (16 threads, 160 000 UUIDs) et Monte-Carlo (100 000 passes).

Compilation et exécution de l'oracle C :

```bash
make oracle
```

Validation complète de la suite Go et des bancs d'essais :

```bash
make test-race
make bench
```

---

## 6. Licence

Licence MIT.
