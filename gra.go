package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed wyglad/gra.json
var graJSON []byte

// gra to wszystko, co zależy od konkretnej gry. Dla następnej gry zmienia się wyglad/gra.json,
// obrazki w wyglad/ i nazwy w winres/winres.json.
var gra = func() (g struct {
	Tytul         string   `json:"tytul"`
	Adres         string   `json:"adres"`         // folder z wersja.json i paczką ZIP
	Paczka        string   `json:"paczka"`        // łatka: teksty, czcionki i karty rozdziałów
	Projekt       string   `json:"projekt"`       // strona z ręcznym pobieraniem
	Steam         int      `json:"steam"`         // numer gry na Steamie
	Foldery       []string `json:"foldery"`       // nazwy folderu gry w bibliotekach
	Program       string   `json:"program"`       // plik, który uruchamia grę
	PlikGry       string   `json:"plikGry"`       // po nim i po programie poznajemy folder gry
	PlikZnacznika string   `json:"plikZnacznika"` // opis tego, co launcher zmienił w grze
	DaneProgramu  string   `json:"daneProgramu"`  // folder w LOCALAPPDATA
	PoInstalacji  string   `json:"poInstalacji"`
}) {
	if err := json.Unmarshal(graJSON, &g); err != nil {
		panic("zły plik wyglad/gra.json: " + err.Error())
	}
	return g
}()
