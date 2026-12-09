# CLAUDE.md – Texas Hold'em (Prototyp)

Nur Prototyp. Priorität: schnell verständlich, leicht änderbar.
**Die Spezifikation steht in `README.md`. Sie ist die einzige Quelle der Wahrheit für fachliche Anforderungen.**

## SDD-Workflow (immer einhalten)
1. Vor jeder Änderung `README.md` lesen und die betroffene Anforderungs-ID nennen (`H1`–`H8`).
2. Neue oder geänderte Anforderung **zuerst** in `README.md` eintragen (inkl. Akzeptanzkriterien), **dann** implementieren.
3. Business-Logik mit Tests absichern, die die Akzeptanzkriterien abbilden. Testname enthält die ID (`TestH3_…`, `TestH6_…`).
4. Vor Abschluss (im Ordner `backend/`): `gofmt -w .`, `go vet ./...`, `go test ./...` müssen sauber sein.
5. Abschnitt „Umsetzungsstatus“ in `README.md` aktualisieren.
6. Weicht der Code von der Spezifikation ab, gilt die Spezifikation. Bei Widersprüchen nachfragen statt raten.

## Stack
- Backend: Go, nur Standardbibliothek („objektorientiert“: Structs + Methoden, Interfaces nur wo sinnvoll)
- Keine Datenbank nötig (reine Berechnung, zustandslos)
- Frontend: reines HTML/CSS/JS ohne Build-Schritt, **eigener Ordner `frontend/`**, nicht ins Backend eingebettet; kommuniziert nur per HTTP
- Versionierung: lokales Git, Abgabe als ZIP bzw. öffentliches GitHub-Repo

## Commands (im Ordner `backend/`)
- Starten: `go run .` → http://localhost:8080 (`PORT` überschreibt)
- Tests: `go test ./...`
- Benchmark (H5): `go test -bench . ./internal/eval`
- Format / Prüfung: `gofmt -w .`, `go vet ./...`
- Frontend: `cd frontend && python -m http.server 5173`

## Architektur
```
backend/
  main.go               Einstieg: HTTP-Server, Routing, CORS
  internal/card/        Suit, Rank, Card, Parsen/Ausgeben ("AS")               – H1
  internal/eval/        HandVal, Hand, Evaluator-Interface,
                        simple.go (ohne 2D), array.go (cardsCalculator),
                        BestHand, Compare                                      – H1–H5
  internal/prob/        CalcWinProb (Monte Carlo)                              – H6
  internal/handler/     HTTP-Handler: JSON rein/raus, Fehler → Statuscode      – H7
frontend/
  index.html, style.css, app.js                                                – H8
```
- `card`/`eval`/`prob` kennen kein HTTP. `handler` kennt alle anderen.
- Das Interface `Evaluator` macht beide Varianten austauschbar; Standard ist Variante B (2D-Array), A dient dem Vergleich.
- Zufall (`*rand.Rand`) wird übergeben, damit Tests mit festem Seed deterministisch sind.
- Keine globalen veränderlichen Variablen.
- Fehler mit `fmt.Errorf("…: %w", err)` wrappen; `ErrValidation` → HTTP 400.

## Konventionen
- Code-Bezeichner Englisch und so nah wie möglich an den Folien/Tafel (`handVal`, `cardsCalculator`, `isPoker`, `CalcWinProb`, `talon`, `noOfPlayers`).
- Oberfläche und Fehlermeldungen Deutsch.
- JSON-Felder camelCase; Karten als Kurzstring `"AS"`, `"TD"`, `"7H"`; `HandVal` als Folien-Name (`"FULLHOUSE"`).
- Methoden an Structs hängen statt freier Funktionen, wo es Sinn ergibt.
- Kein Dependency-Injection-Framework, keine neuen Dependencies ohne Nachfrage. Keine Secrets im Code.

## Frontend
- Schlankes Vanilla-JS, alle Ergebnisse kommen vom Backend (keine Bewertungslogik doppelt im Frontend).
- API-Basis-URL an **einer** Stelle konfigurierbar (`app.js`, Standard `http://localhost:8080`).
- Kartenfarben: ♥ ♦ rot, ♣ ♠ schwarz; Prozent mit `Intl.NumberFormat('de-DE')`.
- Farbschema wie Aufgabe 1: dunkle Navigationsleiste, Kacheln mit Farbverlauf.

## Regeln
- Keine generierten Dateien von Hand editieren.
- Commit-Messages: kurz und imperativ, mit Anforderungs-ID (`H3: isStraight mit Ass als 1`).
- Bei Unklarheit fragen statt raten.
- Prototyp-Fokus: lieber einfach und klar als elegant und komplex.
