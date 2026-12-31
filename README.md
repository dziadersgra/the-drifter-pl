# The Drifter po polsku

<p align="center">
  <a href="https://github.com/dziadersgra/the-drifter-pl/raw/main/pobierz/Spolszczenie-The-Drifter.exe"><img src="obrazki/pobierz-launcher.png" width="400" alt="Pobierz launcher (.exe)"></a>
  <a href="https://github.com/dziadersgra/the-drifter-pl/raw/main/pobierz/Spolszczenie-The-Drifter.zip"><img src="obrazki/launcher-bez-internetu.png" width="400" alt="Launcher bez internetu (ZIP ze spolszczeniem w środku)"></a>
</p>

Nieoficjalne, fanowskie spolszczenie The Drifter na Windows. Przetłumaczone są dialogi, opisy, przedmioty, menu i karty rozdziałów. Głosy zostają angielskie. Polski jest dodatkowym językiem, więc pozostałe języki gry nadal działają.

![Launcher](podglad.png)

## Instalacja

**Launcher:** [pobierz launcher](https://github.com/dziadersgra/the-drifter-pl/raw/main/pobierz/Spolszczenie-The-Drifter.exe), zamknij grę, uruchom program i kliknij „Zainstaluj”. Sam szuka gry ze Steama, a folder można też wskazać ręcznie. Spolszczenie pobiera z tej strony, więc potrzebny jest internet.

**Launcher bez internetu:** [pobierz launcher ze spolszczeniem w środku (ZIP)](https://github.com/dziadersgra/the-drifter-pl/raw/main/pobierz/Spolszczenie-The-Drifter.zip), rozpakuj go w całości i uruchom program z rozpakowanego folderu. To ten sam launcher, tylko spolszczenie ma już obok siebie, więc niczego nie pobiera. Z tego powodu sam nie zobaczy nowych wersji.

Gra powinna od razu ruszyć po polsku. Jeśli nie, w ustawieniach gry wybierz język **Polski**.

**Aktualizacje:** launcher przy każdym uruchomieniu sprawdza, czy jest nowsze spolszczenie, i pobiera je po kliknięciu „Zaktualizuj”.

## Windows ostrzega przed launcherem?

To może się zdarzyć. Windows pokazuje przy launcherze „Nieznany wydawca”, bo to darmowy, fanowski program i jego autor nie wykupił płatnej weryfikacji wydawcy. Przed takimi programami często ostrzega z automatu, nawet gdy nie znalazł w nich niczego złego.

- **Okno z napisem „Nieznany wydawca”** albo „System Windows ochronił ten komputer”: kliknij „Więcej informacji”, a potem „Uruchom mimo to”.
- **Przeglądarka pisze, że plik jest rzadko pobierany:** wybierz w menu pobierania zachowanie pliku.
- **Defender podaje nazwę zagrożenia albo usuwa plik:** to już co innego. Nie wyłączaj ochrony i nie uruchamiaj pliku na siłę, tylko zgłoś to w zakładce Issues, najlepiej ze zrzutem ekranu.

Pobieraj launcher tylko z tej strony. Sumy kontrolne plików są w [`pobierz/SHA256.txt`](pobierz/SHA256.txt), a cały kod programu jest tutaj do wglądu.

## Usuwanie

Kliknij „Usuń spolszczenie” w launcherze. Oryginalne pliki gry wracają co do bajta.

Tłumaczenie to osobny plik `translation.csv`, który gra sama umie wczytać. Launcher zmienia też dwa pliki w `TheDrifter_Data`, bo czcionki gry nie miały polskich liter, a słowo „CHAPTER” jest obrazkiem. Kopie oryginałów zapisuje obok z końcówką `.oryginal`. Nie kasuj ich. Bez nich grę naprawi Steam: Właściwości → Zainstalowane pliki → Sprawdź spójność plików.

## Co warto wiedzieć

- Spolszczenie powstało do wersji 1.1.5 ze Steama. Przy innych plikach gry launcher niczego nie zmieni i powie o tym.
- Gdy Steam zaktualizuje grę, uruchom launcher jeszcze raz. Czasem trzeba będzie poczekać na nową wersję spolszczenia.
- Tłumaczenie powstało z pomocą AI (Claude).
- Całej gry po polsku nikt jeszcze nie przeszedł, więc mogą się trafić literówki i złe formy. Zgłoś je w zakładce Issues, najlepiej ze zrzutem ekranu.
- Szyldy i nazwy własne narysowane w tle zostały bez zmian.

## Dla ciekawych: kod i nowe wersje

Launcher nie ma w sobie spolszczenia. Czyta `pobierz/wersja.json` i pobiera `pobierz/spolszczenie.zip`, w którym są `translation.csv` i różnice do dwóch plików gry. Samych plików gry tam nie ma, launcher składa je z plików gracza.

- `latka.go`: instalacja, kopie oryginałów, usuwanie i naprawa po przerwanym zapisie.
- `aktualizacje.go`: sprawdzanie i pobieranie nowych wersji.
- `wyglad/`: okno. Podgląd: uruchom tam `python3 -m http.server` i otwórz adres z `?podglad=nowa`.
- `buduj.sh` uruchamia testy i buduje program. `narzedzia/paczka.py` robi łatkę, a `paczka.sh` składa ZIP.

Pixel art w launcherze jest narysowany od zera skryptem `winres/rysuj_grafiki.py`.

## Autor

Spolszczenie udostępnia [Niszownik](https://niszownik.pl/). Jest darmowe. Kawę można postawić na [buycoffee.to/niszownik](https://buycoffee.to/niszownik): to dobrowolne podziękowanie za czas, a nie opłata za pliki ani prawa do gry.

---

Projekt fanowski, niezwiązany z Powerhoof. Potrzebna jest własna kopia gry. The Drifter i materiały z gry należą do Powerhoof. Do czcionek gry dodane są polskie litery. Autorzy czcionek: Powerhoof, Chevy Ray Johnston (Pinch i Little League na licencji [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0/), zmienione wersje na tej samej), Ralph du Carrois (Carrois Gothic, SIL Open Font License; zmieniona wersja nazywa się Niszownik Gothic PL i ma tę samą licencję), Daniel Goulart Araujo (Army of Darkness) i Image Club Graphics (Serif Gothic). Czcionki launchera Bungee i JetBrains Mono są na licencji SIL Open Font License.
