package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var oryginaly = map[string]string{
	"TheDrifter_Data/sharedassets0.assets": strings.Repeat("czcionka zero ", 50),
	"TheDrifter_Data/sharedassets1.assets": strings.Repeat("czcionka jeden ", 90),
	"TheDrifter.exe":                       "exe",
	"inny plik.txt":                        "nie ruszać",
}

func nowaGra(t *testing.T) (dir string, oryginal map[string]string) {
	dir = filepath.Join(t.TempDir(), "Gra ze spacją i ą")
	zapisz(t, dir, oryginaly)
	return dir, oryginaly
}

func zapisz(t *testing.T, dir string, pliki map[string]string) {
	t.Helper()
	for n, b := range pliki {
		os.MkdirAll(filepath.Dir(sciezka(dir, n)), 0o755)
		if err := os.WriteFile(sciezka(dir, n), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func zawartosc(dir string) map[string]string {
	m := map[string]string{}
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, _ error) error {
		if !e.IsDir() {
			b, _ := os.ReadFile(p)
			n, _ := filepath.Rel(dir, p)
			m[filepath.ToSlash(n)] = string(b)
		}
		return nil
	})
	return m
}

// krok koduje jeden krok różnic: kawałek oryginału i nowe bajty.
func krok(ile, skad int, nowe string) []byte {
	b := binary.AppendUvarint(nil, uint64(ile))
	b = binary.AppendUvarint(b, uint64(skad))
	b = binary.AppendUvarint(b, uint64(len(nowe)))
	return append(b, nowe...)
}

func poZmianie(n, tekst string) string {
	return oryginaly[n][:20] + "POLSKIE " + tekst + oryginaly[n][30:]
}

func paczka(tekst string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	dodaj := func(n string, b []byte) { f, _ := z.Create(n); f.Write(b) }
	type p struct {
		zmianaPliku
		Roznice string `json:"roznice"`
	}
	var pliki []p
	for _, n := range []string{"TheDrifter_Data/sharedassets0.assets", "TheDrifter_Data/sharedassets1.assets"} {
		o := oryginaly[n]
		dodaj(n+".r", append(krok(20, 0, "POLSKIE "+tekst), krok(len(o)-30, 30, "")...))
		pliki = append(pliki, p{zmianaPliku{n, suma([]byte(o)), suma([]byte(poZmianie(n, tekst)))}, n + ".r"})
	}
	opis, _ := json.Marshal(map[string]any{"pliki": pliki, "dodane": []string{"translation.csv"}})
	dodaj("opis.json", opis)
	dodaj("translation.csv", []byte("teksty "+tekst))
	z.Close()
	return b.Bytes()
}

func nowe(wersja, tekst string) wydanie { return wydanie{Wersja: wersja, Sha256: suma(paczka(tekst))} }

// serwer udaje folder pobierz/ na GitHubie. Pusta paczka oznacza awarię pobierania.
func serwer(t *testing.T, w wydanie, wPaczce []byte) wydanie {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/"+plikWersji:
			json.NewEncoder(o).Encode(w)
		case r.URL.Path == "/"+gra.Paczka && wPaczce != nil:
			o.Write(wPaczce)
		default:
			http.Error(o, "awaria", 500)
		}
	}))
	stary := adresPobierania
	adresPobierania = s.URL + "/"
	t.Cleanup(func() { s.Close(); adresPobierania = stary })
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	return cel
}

func zwykly(t *testing.T, wersja, tekst string) wydanie {
	t.Helper()
	return serwer(t, nowe(wersja, tekst), paczka(tekst))
}

func maStan(t *testing.T, dir string, cel wydanie, chce string) {
	t.Helper()
	if s, err := sprawdz(dir, cel); err != nil || s != chce {
		t.Fatalf("stan %q (%v), miał być %q", s, err, chce)
	}
}

func jakOryginal(t *testing.T, dir string, oryginal map[string]string) {
	t.Helper()
	m := zawartosc(dir)
	for n, b := range oryginal {
		if m[n] != b {
			t.Fatal("plik nie jest taki jak przed instalacją:", n)
		}
	}
	if len(m) != len(oryginal) {
		t.Fatal("zostały śmieci", m)
	}
}

func maPolski(t *testing.T, dir, tekst string) {
	t.Helper()
	m := zawartosc(dir)
	if m["translation.csv"] != "teksty "+tekst || m["inny plik.txt"] != "nie ruszać" {
		t.Fatal("złe teksty", m["translation.csv"])
	}
	for _, n := range []string{"TheDrifter_Data/sharedassets0.assets", "TheDrifter_Data/sharedassets1.assets"} {
		if m[n] != poZmianie(n, tekst) || m[n+koncowkaKopii] != oryginaly[n] {
			t.Fatal("zły plik albo kopia", n)
		}
	}
	for n := range m {
		if strings.HasSuffix(n, ".tmp") {
			t.Fatal("został plik tymczasowy", n)
		}
	}
}

func TestPelnyCykl(t *testing.T) {
	dir, ory := nowaGra(t)
	cel := zwykly(t, "1.3", "a jeden")
	maStan(t, dir, cel, stanBrak)
	ostatni := 0
	if err := wgraj(dir, cel, func(p int) { ostatni = p }); err != nil || ostatni != 100 {
		t.Fatal(err, ostatni)
	}
	maStan(t, dir, cel, stanAktualne)
	maPolski(t, dir, "a jeden")
	nowszy := zwykly(t, "1.10", "b dwa")
	maStan(t, dir, nowszy, stanStarsze)
	for i := 0; i < 3; i++ {
		if err := wgraj(dir, nowszy, nil); err != nil {
			t.Fatal(err)
		}
		maPolski(t, dir, "b dwa")
	}
	// GitHub może przez chwilę podawać poprzedni opis: nie wolno cofnąć gry.
	maStan(t, dir, cel, stanNowsze)
	if err := wgraj(dir, cel, nil); !errors.Is(err, errNowsza) {
		t.Fatal("cofnęło", err)
	}
	if err := odinstaluj(dir, nowszy); err != nil {
		t.Fatal(err)
	}
	jakOryginal(t, dir, ory)
	if !errors.Is(odinstaluj(dir, nowszy), errBrak) {
		t.Fatal("brak błędu")
	}
}

func TestBezInternetu(t *testing.T) {
	dir, ory := nowaGra(t)
	if err := wgraj(dir, zwykly(t, "1.3", "a jeden"), nil); err != nil {
		t.Fatal(err)
	}
	adresPobierania = "http://127.0.0.1:1/"
	cel, err := najnowsze()
	if !errors.Is(err, errPobieranie) || cel.znane() {
		t.Fatal(cel, err)
	}
	maStan(t, dir, cel, stanAktualne) // można grać
	if err := wgraj(dir, cel, nil); !errors.Is(err, errPobieranie) {
		t.Fatal(err)
	}
	maPolski(t, dir, "a jeden")
	if err := odinstaluj(dir, cel); err != nil {
		t.Fatal(err)
	}
	jakOryginal(t, dir, ory)
	if err := wgraj(dir, cel, nil); !errors.Is(err, errPobieranie) {
		t.Fatal(err)
	}
	jakOryginal(t, dir, ory)
}

func TestZlaPaczkaNiczegoNieZmienia(t *testing.T) {
	smiec := []byte("to nie zip")
	for nazwa, c := range map[string]struct {
		w      wydanie
		paczka []byte
		blad   error
	}{
		"awaria":   {nowe("1.4", "b"), nil, errPobieranie},
		"zła suma": {nowe("1.4", "b"), paczka("inna"), errSuma},
		"nie zip":  {wydanie{Wersja: "1.4", Sha256: suma(smiec)}, smiec, errPobieranie},
	} {
		t.Run(nazwa, func(t *testing.T) {
			dir, _ := nowaGra(t)
			if err := wgraj(dir, zwykly(t, "1.3", "a jeden"), nil); err != nil {
				t.Fatal(err)
			}
			if err := wgraj(dir, serwer(t, c.w, c.paczka), nil); !errors.Is(err, c.blad) {
				t.Fatal(err)
			}
			maPolski(t, dir, "a jeden")
		})
	}
}

// Prąd mógł zgasnąć po zapisaniu dowolnej części plików, przy wgrywaniu i przy przywracaniu.
func TestPrzerwanyZapis(t *testing.T) {
	const s0, s1 = "TheDrifter_Data/sharedassets0.assets", "TheDrifter_Data/sharedassets1.assets"
	for ile := 0; ile < 6; ile++ {
		for _, naprawa := range []bool{true, false} {
			dir, ory := nowaGra(t)
			cel := zwykly(t, "1.3", "a jeden")
			if err := wgraj(dir, cel, nil); err != nil {
				t.Fatal(err)
			}
			p := sciezka(dir, gra.PlikZnacznika)
			b, _ := os.ReadFile(p)
			os.WriteFile(p, bytes.Replace(b, []byte(`"gotowe": true`), []byte(`"gotowe": false`), 1), 0o644)
			if ile > 0 {
				os.Remove(sciezka(dir, "translation.csv"))
			}
			if ile > 1 {
				zapisz(t, dir, map[string]string{s1: ory[s1], s1 + ".tmp": "pół pliku"})
			}
			if ile > 2 {
				zapisz(t, dir, map[string]string{s0: ory[s0]})
			}
			if ile > 3 {
				os.Remove(sciezka(dir, s0+koncowkaKopii))
			}
			if ile > 4 {
				os.Remove(sciezka(dir, s1+koncowkaKopii))
			}
			maStan(t, dir, cel, stanPrzerwane)
			if naprawa {
				if err := wgraj(dir, cel, nil); err != nil {
					t.Fatal(ile, err)
				}
				maPolski(t, dir, "a jeden")
			}
			if err := odinstaluj(dir, cel); err != nil {
				t.Fatal(ile, err)
			}
			os.Remove(sciezka(dir, s1+".tmp"))
			jakOryginal(t, dir, ory)
		}
	}
}

// Steam podmienił pliki: ani instalacja, ani usuwanie nie może przywrócić starej kopii.
func TestAktualizacjaGry(t *testing.T) {
	const s1 = "TheDrifter_Data/sharedassets1.assets"
	cel := zwykly(t, "1.3", "a jeden")
	dir, ory := nowaGra(t)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	zapisz(t, dir, map[string]string{s1: "nowa wersja gry"})
	maStan(t, dir, cel, stanZmienione)
	if err := wgraj(dir, cel, nil); !errors.Is(err, errFormat) {
		t.Fatal(err)
	}
	if err := odinstaluj(dir, cel); err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for n, b := range ory {
		m[n] = b
	}
	m[s1] = "nowa wersja gry"
	jakOryginal(t, dir, m)

	// Sprawdzenie spójności na Steamie wraca do znanego oryginału: naprawa działa.
	dir, ory = nowaGra(t)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	zapisz(t, dir, ory)
	maStan(t, dir, cel, stanZmienione)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maPolski(t, dir, "a jeden")
}

func TestBrakKopii(t *testing.T) {
	dir, _ := nowaGra(t)
	cel := zwykly(t, "1.3", "a jeden")
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	przed := zawartosc(dir)
	os.WriteFile(sciezka(dir, "TheDrifter_Data/sharedassets1.assets"+koncowkaKopii), []byte("zepsuta"), 0o644)
	if err := odinstaluj(dir, cel); !errors.Is(err, errKopia) {
		t.Fatal(err)
	}
	for n, b := range zawartosc(dir) {
		if b != przed[n] && !strings.HasSuffix(n, koncowkaKopii) {
			t.Fatal("zmieniło", n)
		}
	}
}

func TestInnaWersjaGry(t *testing.T) {
	dir, _ := nowaGra(t)
	zapisz(t, dir, map[string]string{"TheDrifter_Data/sharedassets0.assets": "co innego"})
	przed := zawartosc(dir)
	if err := wgraj(dir, zwykly(t, "1.3", "a"), nil); !errors.Is(err, errFormat) {
		t.Fatal(err)
	}
	jakOryginal(t, dir, przed)
}

func TestCudzeTlumaczenie(t *testing.T) {
	dir, _ := nowaGra(t)
	zapisz(t, dir, map[string]string{"translation.csv": "po rosyjsku"})
	przed := zawartosc(dir)
	cel := zwykly(t, "1.3", "a")
	for i := 0; i < 2; i++ {
		if err := wgraj(dir, cel, nil); err != nil {
			t.Fatal(err)
		}
	}
	maPolski(t, dir, "a")
	if err := odinstaluj(dir, cel); err != nil {
		t.Fatal(err)
	}
	jakOryginal(t, dir, przed)
}

func TestReczneZmianyTekstow(t *testing.T) {
	dir, _ := nowaGra(t)
	cel := zwykly(t, "1.3", "a")
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	zapisz(t, dir, map[string]string{"translation.csv": "moje"})
	maStan(t, dir, cel, stanAktualne)
	if err := odinstaluj(dir, cel); err != nil {
		t.Fatal(err)
	}
	m := zawartosc(dir)
	if _, jest := m["translation.csv"]; jest || m["translation.csv"+koncowkaZmian] != "moje" {
		t.Fatal(m)
	}
}

// Nieudany zapis w połowie: wraca oryginał.
func TestCofnieciePoBledzie(t *testing.T) {
	dir, ory := nowaGra(t)
	os.Mkdir(sciezka(dir, "translation.csv.tmp"), 0o755) // tu zapis się nie uda
	if err := wgraj(dir, zwykly(t, "1.3", "a"), nil); err == nil {
		t.Fatal("brak błędu")
	}
	jakOryginal(t, dir, ory)
}

func TestZleRoznice(t *testing.T) {
	for _, r := range [][]byte{krok(11, 0, ""), krok(1, 10, ""), krok(5, 1<<40, ""), {1}, {1, 0, 9, 'x'}, bytes.Repeat([]byte{0xff}, 30)} {
		if _, err := zloz([]byte("0123456789"), r); err == nil {
			t.Error("przyjęło", r)
		}
	}
}

func TestZlyFolder(t *testing.T) {
	d := t.TempDir()
	w := zwykly(t, "1.3", "a")
	if !errors.Is(wgraj(d, w, nil), errBrakGry) || !errors.Is(wgraj("", w, nil), errBrakGry) {
		t.Fatal("zainstalowało poza grą")
	}
}

func TestFolderTestowy(t *testing.T) {
	d := t.TempDir()
	stary := folderTestowy
	folderTestowy = func() string { return d }
	defer func() { folderTestowy = stary }()
	b, _ := json.Marshal(nowe("1.7", "z dysku"))
	os.WriteFile(filepath.Join(d, plikWersji), b, 0o644)
	os.WriteFile(filepath.Join(d, gra.Paczka), paczka("z dysku"), 0o644)
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := nowaGra(t)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maPolski(t, dir, "z dysku")
}

func TestZlyOpisWersji(t *testing.T) {
	for _, s := range []string{`{}`, `{"wersja":"9"}`, `{"wersja":"<b>9</b>","sha256":"` + suma(nil) + `"}`, `{"wersja":"9","sha256":"../x"}`, `<html>`} {
		h := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, r *http.Request) { o.Write([]byte(s)) }))
		stary := adresPobierania
		adresPobierania = h.URL + "/"
		if w, err := najnowsze(); err == nil || w.znane() {
			t.Error("przyjęło zły opis", s)
		}
		h.Close()
		adresPobierania = stary
	}
}

func TestNowsza(t *testing.T) {
	for _, c := range []struct {
		a, b string
		chce bool
	}{{"1.1", "1.0", true}, {"1.0", "1.1", false}, {"1.1", "1.1", false}, {"1.10", "1.9", true}, {"1.1.1", "1.1", true}, {"", "1.0", false}} {
		if nowsza(c.a, c.b) != c.chce {
			t.Errorf("nowsza(%q, %q) != %v", c.a, c.b, c.chce)
		}
	}
}

func TestBiblioteki(t *testing.T) {
	got := bibliotekiSteam("\"libraryfolders\"\n{\n\t\"1\"\n\t{\n\t\t\"path\"\t\t\"D:\\\\Gry\"\n\t}\n}")
	if len(got) != 1 || got[0] != `D:\Gry` {
		t.Fatal(got)
	}
}

// Nazwa i wersja we właściwościach pliku mają zgadzać się z programem.
func TestWinres(t *testing.T) {
	b, _ := os.ReadFile("winres/winres.json")
	for _, s := range []string{gra.Tytul, `"FileVersion": "` + wersjaLaunchera + `"`} {
		if !strings.Contains(string(b), s) {
			t.Error("brak w winres.json:", s)
		}
	}
}

// Prawdziwa gra (KOPIA!) i prawdziwa paczka z pobierz/: GRA=folder go test -run PrawdziwaGra
func TestPrawdziwaGra(t *testing.T) {
	dir := os.Getenv("GRA")
	if dir == "" {
		t.Skip("bez GRA=")
	}
	stary := folderTestowy
	folderTestowy = func() string { return cmp.Or(os.Getenv("POBIERZ"), "pobierz") }
	defer func() { folderTestowy = stary }()
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	przed, err := sprawdz(dir, cel)
	if err != nil {
		t.Fatal(err)
	}
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, cel, stanAktualne)
	t.Log("stan przed:", przed, "wersja:", cel.Wersja)
}

// Usuwanie z prawdziwej kopii gry: GRA=folder USUN=1 go test -run PrawdziweUsuwanie
func TestPrawdziweUsuwanie(t *testing.T) {
	if os.Getenv("GRA") == "" || os.Getenv("USUN") == "" {
		t.Skip("bez GRA= i USUN=")
	}
	if err := odinstaluj(os.Getenv("GRA"), wydanie{}); err != nil {
		t.Fatal(err)
	}
}
