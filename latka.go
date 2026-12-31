package main

// Logika instalacji. Gra sama czyta tłumaczenie z pliku translation.csv, ale jej czcionki nie mają
// polskich liter, a słowo „CHAPTER” jest obrazkiem. Dlatego launcher dokłada translation.csv
// i zmienia dwa pliki w TheDrifter_Data. Ich oryginały zostają obok z końcówką .oryginal,
// więc usunięcie przywraca grę co do bajta.
// Łatka nie ma w sobie plików gry, tylko różnice: launcher składa nowy plik z oryginału gracza.
// Ten plik nic nie wie o wyglądzie okna (wygląd jest w folderze wyglad/).

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const wersjaLaunchera = "1.0"

var (
	errBrakGry = errors.New("w tym folderze nie ma tej gry")
	errNowsza  = errors.New("w grze jest nowsza wersja spolszczenia niż na GitHubie, więc jej nie cofam")
	errBrak    = errors.New("spolszczenie nie jest zainstalowane")
	errKopia   = errors.New("brakuje kopii oryginału zrobionej przez launcher albo jest uszkodzona")
	errFormat  = errors.New("ta gra ma inne pliki niż wersja, do której powstało spolszczenie")
)

const (
	stanBrak      = "brak"      // gra bez spolszczenia
	stanAktualne  = "aktualne"  // najnowsza znana wersja łatki
	stanStarsze   = "starsze"   // inna wersja tego spolszczenia
	stanNowsze    = "nowsze"    // wersja nowsza niż najnowsza znana
	stanPrzerwane = "przerwane" // przerwany zapis; kopie oryginałów pozwalają to naprawić
	stanZmienione = "zmienione" // Steam podmienił pliki, które zmienił launcher
)

const (
	koncowkaKopii = ".oryginal"
	koncowkaZmian = ".moje-zmiany"
	limitGry      = 300 << 20 // większych plików nie zmieniamy
)

// zmianaPliku mówi, co launcher zrobił z jednym plikiem gry.
type zmianaPliku struct {
	Nazwa string `json:"nazwa"` // względem folderu gry, z ukośnikami /
	Przed string `json:"przed"` // suma oryginału; pusta, gdy takiego pliku nie było
	Po    string `json:"po"`    // suma po zmianie
}

// znacznik leży w folderze gry i opisuje zainstalowane spolszczenie.
type znacznik struct {
	Wersja string        `json:"wersja"`
	Sha256 string        `json:"sha256"` // suma łatki
	Gotowe bool          `json:"gotowe"` // false w trakcie zapisu
	Pliki  []zmianaPliku `json:"pliki"`
}

// folderPlikow sprawdza, czy we wskazanym folderze jest gra.
func folderPlikow(dir string) (string, error) {
	if dir == "" {
		return "", errBrakGry
	}
	for _, n := range []string{gra.PlikGry, gra.Program} {
		if st, err := os.Stat(sciezka(dir, n)); err != nil || !st.Mode().IsRegular() {
			return "", errBrakGry
		}
	}
	return dir, nil
}

func sciezka(dir, nazwa string) string { return filepath.Join(dir, filepath.FromSlash(nazwa)) }

func suma(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// sumaPliku zwraca "" dla pliku, którego nie ma.
func sumaPliku(p string) (string, error) {
	f, err := os.Open(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// nowsza porównuje wersje liczbami, więc 1.10 jest nowsza niż 1.9.
func nowsza(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		m, n := 0, 0
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}

// czytajZnacznik zwraca jest=false, gdy w grze nie ma spolszczenia.
func czytajZnacznik(d string) (z znacznik, jest bool, err error) {
	b, err := os.ReadFile(sciezka(d, gra.PlikZnacznika))
	if errors.Is(err, fs.ErrNotExist) {
		return z, false, nil
	}
	if err != nil {
		return z, false, err
	}
	if json.Unmarshal(b, &z) != nil {
		return z, true, errKopia
	}
	for _, p := range z.Pliki {
		if !filepath.IsLocal(filepath.FromSlash(p.Nazwa)) {
			return z, true, errKopia
		}
	}
	return z, true, nil
}

// sprawdz mówi, co jest teraz w grze w porównaniu z najnowszym wydaniem cel.
// Gdy cel jest nieznany (brak internetu), każda wersja spolszczenia jest „aktualna”.
func sprawdz(dir string, cel wydanie) (string, error) {
	d, err := folderPlikow(dir)
	if err != nil {
		return "", err
	}
	z, jest, err := czytajZnacznik(d)
	if err != nil {
		return "", err
	}
	if !jest {
		return stanBrak, nil
	}
	if !z.Gotowe {
		return stanPrzerwane, nil
	}
	for _, p := range z.Pliki {
		s, err := sumaPliku(sciezka(d, p.Nazwa))
		if err != nil {
			return "", err
		}
		// Ręczna poprawka w tekstach (plik, którego gra sama nie ma) nic nie psuje.
		if s != p.Po && (p.Przed != "" || s == "") {
			return stanZmienione, nil
		}
	}
	switch {
	case !cel.znane(), z.Sha256 == cel.Sha256:
		return stanAktualne, nil
	case nowsza(z.Wersja, cel.Wersja):
		return stanNowsze, nil
	}
	return stanStarsze, nil
}

// graWylaczona nie pozwala ruszać plików działającej gry: Windows nie da wtedy otworzyć programu do zapisu.
func graWylaczona(d string) error {
	f, err := os.OpenFile(sciezka(d, gra.Program), os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return f.Close()
}

// przywroc oddaje oryginały i usuwa kopie. Zmienia tylko pliki, które wgrał launcher:
// jeśli Steam podmienił je na nowsze, zostają nowsze. Najpierw sprawdza wszystkie kopie.
func przywroc(d string, z znacznik) error {
	var doPrzywrocenia, doUsuniecia []zmianaPliku
	for _, p := range z.Pliki {
		s, err := sumaPliku(sciezka(d, p.Nazwa))
		if err != nil {
			return err
		}
		switch {
		case p.Przed == "":
			doUsuniecia = append(doUsuniecia, p)
		case s == p.Po || s == "":
			k, err := sumaPliku(sciezka(d, p.Nazwa+koncowkaKopii))
			if err != nil {
				return err
			}
			if k != p.Przed {
				return errKopia
			}
			doPrzywrocenia = append(doPrzywrocenia, p)
		}
	}
	for _, p := range doPrzywrocenia {
		// Kopia, a nie przeniesienie: gdyby teraz zgasł prąd, kopia nadal jest.
		b, err := os.ReadFile(sciezka(d, p.Nazwa+koncowkaKopii))
		if err != nil {
			return err
		}
		if err := zapiszPewnie(sciezka(d, p.Nazwa), b); err != nil {
			return err
		}
	}
	for _, p := range doUsuniecia {
		// Teksty poprawione ręcznie zostają pod inną nazwą, której gra nie czyta.
		if s, _ := sumaPliku(sciezka(d, p.Nazwa)); s != "" && s != p.Po && z.Gotowe {
			if err := os.Rename(sciezka(d, p.Nazwa), sciezka(d, p.Nazwa+koncowkaZmian)); err != nil {
				return err
			}
		}
		if err := usun(sciezka(d, p.Nazwa)); err != nil {
			return err
		}
	}
	for _, p := range z.Pliki {
		if err := usun(sciezka(d, p.Nazwa+koncowkaKopii)); err != nil {
			return err
		}
	}
	return usun(sciezka(d, gra.PlikZnacznika))
}

func usun(p string) error {
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// oryginal czyta plik gry sprzed spolszczenia: z kopii, jeśli w grze jest wersja launchera.
func oryginal(d, nazwa string, z znacznik) ([]byte, error) {
	p := sciezka(d, nazwa)
	for _, x := range z.Pliki {
		if x.Nazwa == nazwa {
			if s, err := sumaPliku(p); err != nil {
				return nil, err
			} else if s == x.Po || s == "" {
				p += koncowkaKopii
			}
		}
	}
	st, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) && strings.HasSuffix(p, koncowkaKopii) {
		return nil, errKopia
	}
	if err != nil {
		return nil, err
	}
	if st.Size() > limitGry {
		return nil, errFormat
	}
	return os.ReadFile(p)
}

type nowyPlik struct {
	zmianaPliku
	stary, nowy []byte
}

// instaluj wgrywa łatkę do gry. Wszystko, co może się nie udać, liczy przed pierwszą zmianą.
func instaluj(dir string, w wydanie) error {
	stan, err := sprawdz(dir, w)
	if err != nil {
		return err
	}
	if stan == stanNowsze {
		return errNowsza
	}
	d, _ := folderPlikow(dir)
	if err := graWylaczona(d); err != nil {
		return err
	}
	l, err := czytajLatke(w.dane)
	if err != nil {
		return err
	}
	z, jest, err := czytajZnacznik(d)
	if err != nil {
		return err
	}

	var pliki []nowyPlik
	for _, r := range l.Pliki {
		stary, err := oryginal(d, r.Nazwa, z)
		if err != nil {
			return err
		}
		if suma(stary) != r.Przed {
			return errFormat
		}
		nowy, err := zloz(stary, l.dane[r.Roznice])
		if err != nil {
			return err
		}
		if suma(nowy) != r.Po {
			return fmt.Errorf("%w: zła łatka do %s", errPobieranie, r.Nazwa)
		}
		pliki = append(pliki, nowyPlik{r.zmianaPliku, stary, nowy})
	}
	for _, n := range l.Dodane {
		b := l.dane[n]
		np := nowyPlik{zmianaPliku: zmianaPliku{Nazwa: n, Po: suma(b)}, nowy: b}
		// Cudze tłumaczenie z tym samym plikiem wróci po usunięciu spolszczenia.
		nasz := false
		for _, x := range z.Pliki {
			nasz = nasz || x.Nazwa == n && x.Przed == ""
		}
		if !nasz {
			if np.stary, err = oryginal(d, n, z); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		if np.stary != nil {
			np.Przed = suma(np.stary)
		}
		pliki = append(pliki, np)
	}

	// Od tego miejsca zmieniają się pliki gry. Zaczynamy zawsze od oryginału.
	if jest {
		if err := przywroc(d, z); err != nil {
			return err
		}
	}
	nowe := znacznik{Wersja: w.Wersja, Sha256: w.Sha256}
	for _, p := range pliki {
		nowe.Pliki = append(nowe.Pliki, p.zmianaPliku)
	}
	if err := wgrajPliki(d, pliki, &nowe); err != nil {
		if e := przywroc(d, nowe); e != nil {
			return fmt.Errorf("%w (nie udało się też od razu cofnąć zmian: %v)", err, e)
		}
		return err
	}
	return nil
}

func wgrajPliki(d string, pliki []nowyPlik, z *znacznik) error {
	for _, p := range pliki {
		if p.Przed != "" {
			if err := zapiszPewnie(sciezka(d, p.Nazwa+koncowkaKopii), p.stary); err != nil {
				return err
			}
		}
	}
	if err := zapiszZnacznik(d, *z); err != nil {
		return err
	}
	for _, p := range pliki {
		if err := zapiszPewnie(sciezka(d, p.Nazwa), p.nowy); err != nil {
			return err
		}
	}
	for _, p := range pliki {
		if s, err := sumaPliku(sciezka(d, p.Nazwa)); err != nil || s != p.Po {
			return fmt.Errorf("plik zapisał się z błędem (%s)", p.Nazwa)
		}
	}
	z.Gotowe = true
	return zapiszZnacznik(d, *z)
}

func zapiszZnacznik(d string, z znacznik) error {
	b, err := json.MarshalIndent(z, "", " ")
	if err != nil {
		return err
	}
	return zapiszPewnie(sciezka(d, gra.PlikZnacznika), b)
}

// zapiszPewnie nie zostawia pół pliku pod docelową nazwą.
func zapiszPewnie(sciezka string, b []byte) error {
	tmp := sciezka + ".tmp"
	defer os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, sciezka)
}

// odinstaluj przywraca oryginalne pliki gry i usuwa ich kopie.
func odinstaluj(dir string, cel wydanie) error {
	stan, err := sprawdz(dir, cel)
	if err != nil {
		return err
	}
	if stan == stanBrak {
		return errBrak
	}
	d, _ := folderPlikow(dir)
	if err := graWylaczona(d); err != nil {
		return err
	}
	z, _, err := czytajZnacznik(d)
	if err != nil {
		return err
	}
	return przywroc(d, z)
}

// --- zawartość łatki

type latka struct {
	Pliki []struct {
		zmianaPliku
		Roznice string `json:"roznice"` // plik z różnicami w paczce
	} `json:"pliki"`
	Dodane []string `json:"dodane"` // całe pliki do folderu gry
	dane   map[string][]byte
}

func czytajLatke(b []byte) (l latka, err error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return l, fmt.Errorf("%w: %v", errPobieranie, err)
	}
	l.dane = map[string][]byte{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			return l, fmt.Errorf("%w: %v", errPobieranie, err)
		}
		dane, err := io.ReadAll(io.LimitReader(r, limitPliku))
		r.Close()
		if err != nil {
			return l, fmt.Errorf("%w: %v", errPobieranie, err)
		}
		l.dane[f.Name] = dane
	}
	zla := func(co string) (latka, error) { return l, fmt.Errorf("%w: %s", errPobieranie, co) }
	if json.Unmarshal(l.dane["opis.json"], &l) != nil || len(l.Dodane) == 0 {
		return zla("łatka bez opisu")
	}
	for _, p := range l.Pliki {
		if _, ok := l.dane[p.Roznice]; !ok || !filepath.IsLocal(filepath.FromSlash(p.Nazwa)) || !reSuma.MatchString(p.Przed) || !reSuma.MatchString(p.Po) {
			return zla("zły opis pliku " + p.Nazwa)
		}
	}
	for _, n := range l.Dodane {
		if len(l.dane[n]) == 0 || !filepath.IsLocal(filepath.FromSlash(n)) {
			return zla("brak pliku " + n)
		}
	}
	return l, nil
}

// zloz buduje nowy plik z oryginału i różnic. Różnice to ciąg kroków, każdy z trzech liczb
// uvarint: ile bajtów wziąć z oryginału, od którego miejsca, ile nowych bajtów, a po nich te nowe bajty.
func zloz(stary, roznice []byte) ([]byte, error) {
	zle := fmt.Errorf("%w: zła łatka", errPobieranie)
	var o []byte
	for len(roznice) > 0 {
		var n [3]uint64
		for i := range n {
			v, dl := binary.Uvarint(roznice)
			if dl <= 0 {
				return nil, zle
			}
			n[i], roznice = v, roznice[dl:]
		}
		ile, skad, nowych := n[0], n[1], n[2]
		if skad > uint64(len(stary)) || ile > uint64(len(stary))-skad || nowych > uint64(len(roznice)) || uint64(len(o))+ile+nowych > limitGry {
			return nil, zle
		}
		o = append(o, stary[skad:skad+ile]...)
		o = append(o, roznice[:nowych]...)
		roznice = roznice[nowych:]
	}
	return o, nil
}
