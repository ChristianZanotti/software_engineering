# CLAUDE.md – Texas Hold'em

Kleines, überschaubares Projekt. Wichtiger als Cleverness ist, dass man den Code schnell versteht und leicht ändern kann.
**Die fachlichen Anforderungen stehen in `README.md`. Was dort steht, gilt.**

## Arbeitsweise
1. Vor jeder Änderung `README.md` lesen und die betroffene Anforderung benennen (`H1`–`H8`).
2. Neue oder geänderte Anforderungen **zuerst** in `README.md` eintragen (mit Akzeptanzkriterien), **dann** implementieren.
3. Business-Logik mit Tests absichern, die die Akzeptanzkriterien abbilden. Der Testname enthält die ID (`TestH3_…`, `TestH6_…`).
4. Vor jedem Commit (im Ordner `backend/`): `gofmt -w .`, `go vet ./...`, `go test ./...` müssen sauber durchlaufen.
5. Den Abschnitt „Umsetzungsstatus“ in `README.md` aktuell halten.
6. Widersprechen sich Code und `README.md`, gilt die README. Bei Unklarheiten nachfragen statt raten.

## Stack
- Backend: Go, nur Standardbibliothek. Structs mit Methoden; Interfaces nur dort, wo es wirklich mehrere Implementierungen gibt (`Evaluator`).
- Keine Datenbank: Das Backend rechnet nur und hält keinen Zustand.
- Frontend: reines HTML/CSS/JS ohne Build-Schritt im eigenen Ordner `frontend/`. Es wird nicht ins Backend eingebettet und spricht nur per HTTP mit ihm.
- Versionierung: Git.

## Befehle (im Ordner `backend/`)
- Starten: `go run .` → http://localhost:8080 (`PORT` überschreibt den Port)
- Tests: `go test ./...` (`-short` überspringt den Vollvergleich aller Hände)
- Benchmarks: `go test -bench . ./internal/eval`
- Formatieren / statische Prüfung: `gofmt -w .`, `go vet ./...`
- Frontend: `cd frontend && python -m http.server 5173`

## Struktur
```
backend/
  main.go               Einstieg: HTTP-Server, Routing, CORS
  internal/card/        Suit, Rank, Card, Einlesen/Ausgeben ("AS"), ErrValidation      – H1
  internal/eval/        HandVal, Hand, Evaluator-Interface,
                        simple.go (Gruppieren), array.go (Zähltabelle),
                        BestHand, Compare                                              – H1–H5
  internal/prob/        CalcWinProb (Monte Carlo)                                      – H6
  internal/handler/     HTTP-Handler: JSON rein/raus, Fehler → Statuscode              – H7
frontend/
  index.html, style.css, app.js                                                        – H8
```
- `card`, `eval` und `prob` kennen kein HTTP. Nur `handler` hängt von den anderen Paketen ab.
- Standard-Evaluator ist `ArrayEvaluator`. `SimpleEvaluator` bleibt als Vergleichsimplementierung erhalten und muss für jede Hand dasselbe Ergebnis liefern.
- Die Bewertung liegt im heißen Pfad der Simulation: dort keine Allokationen pro Hand einführen (mit `-benchmem` prüfen).
- Zufall (`*rand.Rand`) wird hineingereicht, damit Tests mit festem Seed deterministisch sind.
- Keine globalen veränderlichen Variablen.
- Fehler mit `fmt.Errorf("…: %w", err)` wrappen. Eingabefehler umschließen `card.ErrValidation` und werden zu HTTP 400.

## Konventionen
- Bezeichner auf Englisch, mit den Fachbegriffen aus der README (`handVal`, `cardsCalculator`, `isPoker`, `CalcWinProb`, `talon`, `noOfPlayers`).
- Oberfläche und Fehlermeldungen auf Deutsch.
- JSON-Felder in camelCase. Karten als Kurzstring (`"AS"`, `"TD"`, `"7H"`), `HandVal` als Großbuchstaben-Name (`"FULLHOUSE"`).
- Methoden an Structs hängen statt lose Hilfsfunktionen zu sammeln, wo es Sinn ergibt.
- Kein Dependency-Injection-Framework. Neue Abhängigkeiten nur nach Rücksprache. Keine Secrets im Code.

## Frontend
- Schlankes Vanilla-JS. Alle Ergebnisse kommen vom Backend, keine Bewertungslogik im Browser.
- Die API-Basis-URL steht an genau **einer** Stelle (`API_BASE` in `app.js`, Standard `http://localhost:8080`).
- Optik: dunkle Navigationsleiste (`#2c3e50`), Kennzahlen als Kacheln mit Farbverlauf, ♥ ♦ rot, ♣ ♠ schwarz.
- Zahlen deutsch formatieren (`Intl.NumberFormat('de-DE')`). Rückmeldungen als Toast.

## Regeln
- Generierte Dateien nicht von Hand bearbeiten.
- Commit-Messages: kurz, im Imperativ, mit Anforderungs-ID (`H3: Ass als 1 in isStraight`).
- Bei Unklarheiten nachfragen statt raten.
- Im Zweifel die einfachere Lösung wählen.
