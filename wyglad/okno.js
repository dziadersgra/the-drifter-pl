// Łączy okno z programem. Program woła pokaz(stan), a przyciski wołają akcja(nazwa).
// Nazwy akcji: start, instaluj, odinstaluj, folder, graj, admin, strona, kawa, launcher.
// Teksty zależne od gry są w gra.json.
const $ = id => document.getElementById(id);
let gra = {};

function naglowek(s) {
  if (s.zajete) return s.praca || "Chwila…";
  switch (s.stan) {
    case "brak": return "Gra znaleziona, można instalować";
    case "aktualne": return s.nowa ? "Masz najnowsze spolszczenie: " + s.nowa : "Spolszczenie jest zainstalowane";
    case "starsze": return "Jest nowa wersja spolszczenia: " + s.nowa;
    case "nowsze": return "Masz już nowszą wersję spolszczenia";
    case "zmienione": return "Pliki gry się zmieniły";
    case "przerwane": return "Poprzednie wgrywanie zostało przerwane";
  }
  return "Nie widzę gry na tym komputerze";
}

function opis(s) {
  if (s.zajete) return "";
  if (s.komunikat) return s.komunikat;
  if (s.bezSieci && s.stan === "aktualne") return "Nie udało się sprawdzić, czy jest nowsza wersja. W grę możesz grać normalnie.";
  if (s.bezSieci && s.stan) return "Nie udało się połączyć z GitHubem, a stamtąd pobieram spolszczenie. Sprawdź internet i spróbuj ponownie.";
  switch (s.stan) {
    case "brak": return "Pobiorę z GitHuba wersję " + s.nowa + " i wgram ją do gry. Najpierw zrobię kopię tego, co zmieniam.";
    case "starsze": return (s.zmiany ? "Co nowego: " + s.zmiany + " " : "") + "Kliknij „Zaktualizuj”, a pobiorę ją i wgram do gry.";
    case "aktualne": return gra.poInstalacji;
    case "nowsze": return "W grze masz wersję nowszą niż na GitHubie, więc niczego nie zmieniam.";
    case "zmienione": return "Steam zaktualizował albo naprawił grę. Kliknij „Napraw i zainstaluj”, żeby wgrać spolszczenie jeszcze raz.";
    case "przerwane": return "Mam kopię oryginału. Kliknij „Napraw i zainstaluj” albo usuń spolszczenie, żeby wrócić do czystej gry.";
  }
  return "";
}

function pokaz(s) {
  const jest = s.stan === "aktualne" || s.stan === "nowsze";
  const naprawa = s.stan === "przerwane" || s.stan === "zmienione";
  const [tekst, akcja] = jest ? ["Uruchom grę", "graj"] : s.bezSieci ? ["Spróbuj ponownie", "start"]
    : s.stan === "starsze" ? ["Zaktualizuj", "instaluj"] : naprawa ? ["Napraw i zainstaluj", "instaluj"] : ["Zainstaluj", "instaluj"];
  $("wersja").textContent = s.wersja;
  $("naglowek").textContent = naglowek(s);
  $("folder").textContent = s.folder || "Wskaż folder, w którym jest plik " + gra.program + ".";
  $("folder").title = s.folder;
  $("zmien").textContent = s.folder ? "Zmień folder" : "Wskaż folder";
  $("komunikat").textContent = opis(s);
  $("komunikat").className = s.blad ? "blad" : "";
  $("glowny").dataset.akcja = akcja;
  $("glowny").textContent = tekst;
  $("usun").hidden = !(jest || s.stan === "starsze" || naprawa);
  $("launcher").hidden = !s.launcher;
  $("admin").hidden = !s.admin;
  document.querySelectorAll("button").forEach(b => b.disabled = s.zajete);
  $("glowny").disabled = s.zajete || !s.stan;
}

document.querySelectorAll("button").forEach(b =>
  b.addEventListener("click", () => window.akcja(b.dataset.akcja)));

// Podgląd wyglądu: uruchom w tym folderze python3 -m http.server i otwórz adres z ?podglad=nazwa.
const PODGLAD = {
  brak: { stan: "brak" },
  nowa: { stan: "starsze", zmiany: "poprawione literówki w rozdziale 3.", launcher: true },
  pobieranie: { stan: "starsze", zajete: true, praca: "Pobieram wersję 1.1: 42%" },
  aktualne: { stan: "aktualne" },
  bezsieci: { stan: "brak", nowa: "", bezSieci: true },
  bezsieci2: { stan: "aktualne", nowa: "", bezSieci: true },
  nowsze: { stan: "nowsze" },
  przerwane: { stan: "przerwane" },
  zmienione: { stan: "zmienione" },
  nic: { stan: "", folder: "" },
  blad: { stan: "brak", blad: true, admin: true, komunikat: "Windows nie pozwala zapisać w folderze gry. Zamknij grę, a jeśli to nie pomoże, uruchom launcher jako administrator." },
};

fetch("gra.json").then(r => r.json()).then(g => {
  gra = g;
  $("tytul").textContent = gra.tytul;
  $("wlasciciel").textContent = gra.wlasciciel;
  if (window.akcja) return window.akcja("start");
  window.akcja = a => console.log("akcja:", a);
  pokaz({ wersja: "1.0", nowa: "1.0", komunikat: "", folder: "C:\\Program Files (x86)\\Steam\\steamapps\\common\\" + gra.foldery[0],
    ...PODGLAD[new URLSearchParams(location.search).get("podglad") || "brak"] });
});
