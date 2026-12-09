# Texas Hold'em – Handbewertung & Gewinnwahrscheinlichkeit

Kleines Go-Backend, das Poker-Hände nach Texas-Hold'em-Regeln bewertet, Hände miteinander vergleicht und
die Gewinnwahrscheinlichkeit einer Starthand gegen beliebig viele Gegner schätzt. Dazu gibt es eine schlanke
Web-Oberfläche, die nur über die HTTP-API mit dem Backend spricht.

Diese README ist die Spezifikation des Projekts: Jede Anforderung hat eine ID (`H1` … `H8`) und
Akzeptanzkriterien. Die Tests tragen die ID im Namen (z. B. `TestH6_PocketAcesHeadsUp`), damit man vom
Code zur Anforderung und zurück findet. Wie entwickelt wird (Stack, Struktur, Konventionen), steht in `CLAUDE.md`.

## Schnellstart

```bash
cd backend
go test ./...                      # alle Tests
go test -bench . ./internal/eval   # Laufzeitvergleich der beiden Bewertungs-Implementierungen
go run .                           # API auf http://localhost:8080 (Port über PORT=… änderbar)

cd ../frontend
python -m http.server 5173         # Oberfläche auf http://localhost:5173
```

Voraussetzung ist nur Go ≥ 1.22. Es gibt keine externen Abhängigkeiten.

## Begriffe

| Begriff | Bedeutung |
|---|---|
| **Card** | Karte aus `Suit` (Club, Diamond, Heart, Spade) und `Rank` (Two … Ace) |
| **Hand** | genau 5 Karten, die bewertet werden |
| **playerCards** | die 2 verdeckten Karten des eigenen Spielers (Hole Cards) |
| **talon** | die offenen Gemeinschaftskarten (Board): 0 (Preflop), 3 (Flop), 4 (Turn) oder 5 (River) |
| **HandVal** | Kategorie einer Hand, von `HIGHCARD` bis `ROYALFLUSH` |
| **cardsCalculator** | Zähltabelle `[5][14]int`: Zeilen = Farben + Summenzeile, Spalten = Ränge + Summenspalte |
| **Kicker** | Beikarte, die bei gleicher Kategorie entscheidet |

## Anforderungen

### H1 Datenmodell
- `Suit`, `Rank` und `Card{Suit, Rank}` als einfache Werttypen.
- `HandVal` als Aufzählung in aufsteigender Wertigkeit: `HighCard, OnePair, TwoPairs, ThreeOfAKind, Straight, Flush, FullHouse, Poker, StraightFlush, RoyalFlush`, dazu `NotValid` für ungültige Hände. `String()` liefert die Großbuchstaben-Namen (`"TWOPAIRS"`), die auch in der API verwendet werden.
- `Hand` merkt sich ihre Bewertung im Feld `handVal`. Bis zur ersten Bewertung steht es auf `NotValid`; `HandVal()` rechnet beim ersten Aufruf und liefert danach den gespeicherten Wert.
- Karten werden in Kurzschreibweise gelesen und ausgegeben: `"AS"` = Ass Pik, `"TD"` = Zehn Karo, `"7H"`, `"2C"`. Kleinbuchstaben und `"10"` statt `"T"` werden beim Einlesen akzeptiert.
- Akzeptanz: Eine Hand mit mehr oder weniger als 5 Karten oder mit doppelten Karten ergibt `NotValid`.

### H2 Bewertung über Sortieren und Gruppieren
- Implementiert das Interface `Evaluator` ohne zweidimensionale Datenstrukturen: Ränge sortieren, gleiche Ränge zu Gruppen zusammenfassen. Das Muster der Gruppengrößen (4-1, 3-2, 3-1-1, 2-2-1, …) bestimmt die Kategorie; Flush und Straße werden separat geprüft.
- Liefert neben `HandVal` die Ränge für den Tie-Break (siehe H4).
- Dient als unabhängige zweite Implementierung, gegen die H3 geprüft wird (siehe H5).

### H3 Bewertung über eine Zähltabelle (Standard)
- Implementiert `Evaluator` mit `cardsCalculator [5][14]int`. Jede Karte erhöht ihre Zelle sowie die Zeilen- und Spaltensumme; die Kategorie wird an den Summen abgelesen.
- Jede Regel ist eine eigene, kleine Prüfmethode:
  - `isPoker()`: eine Spaltensumme ist 4
  - `isFlush()`: eine Zeilensumme ist 5
  - `isStraight()`: die Summenzeile als Ziffernfolge, mit der Anzahl der Asse vorne und hinten, enthält `"11111"`. So wird das Ass auch als 1 erkannt.
  - analog `isFullHouse()`, `isThreeOfAKind()`, `isTwoPairs()`, `isOnePair()`, `isStraightFlush()`, `isRoyalFlush()`
- Das ist die Standard-Implementierung im Backend, weil jede Regel für sich lesbar und testbar ist.
- Akzeptanz (gilt für H2 und H3):
  - 6♠ 6♣ 10♣ 10♦ K♦ → `TWOPAIRS`
  - K♣ K♥ K♠ 10♣ 10♠ → `FULLHOUSE`
  - 8♣ 8♦ 8♥ 8♠ Q♣ → `POKER`
  - Q♣ 8♣ 6♣ 4♣ 3♣ → `FLUSH`
  - 2♦ 3♣ 4♠ 5♦ 6♣ → `STRAIGHT`
  - 5♣ 6♣ 7♣ 8♣ 9♣ → `STRAIGHTFLUSH`
  - 10♣ J♣ Q♣ K♣ A♣ → `ROYALFLUSH`
  - A 2 3 4 5 in gemischten Farben → `STRAIGHT` (Ass als 1); A 2 3 4 5 in einer Farbe → `STRAIGHTFLUSH`, nicht `ROYALFLUSH`
  - Q K A 2 3 → keine Straße („um die Ecke“ gibt es nicht)

### H4 Hände vergleichen
- `(*Hand).Compare(other *Hand) int` liefert −1, 0 oder 1. Verglichen wird zuerst die Kategorie, bei Gleichstand die Tie-Break-Ränge in absteigender Wichtigkeit, z. B. für Vierling Asse mit Dame: `(POKER, A, Q)`.
- Im Spiel zählt die beste 5-Karten-Hand aus bis zu 7 Karten (2 eigene + Board): `BestHand(cards []Card, ev Evaluator) (*Hand, error)` für 5–7 Karten.
- Akzeptanz:
  - Paar Asse schlägt Paar Könige; bei gleichem Paar gewinnt der höhere Kicker.
  - Bei zwei Paaren entscheidet das höhere Paar; beim Full House zuerst der Drilling.
  - Die niedrigste Straße A-2-3-4-5 verliert gegen 2-3-4-5-6.
  - Gleiche Ränge in anderen Farben ergeben 0 (Split).
  - Aus 7 Karten wird z. B. bei drei Paaren die Kombination aus den zwei höchsten Paaren plus bestem Kicker gewählt.

### H5 Die beiden Implementierungen gegeneinander prüfen
- Ein Test bewertet **alle 2 598 960** möglichen 5-Karten-Hände mit H2 und H3.
- Akzeptanz: Beide liefern für jede Hand dasselbe Ergebnis (Kategorie und Tie-Break), und die Häufigkeiten entsprechen den bekannten Werten:
  Royal Flush 4, Straight Flush 36, Poker 624, Full House 3 744, Flush 5 108, Straße 10 200, Drilling 54 912, Zwei Paare 123 552, Ein Paar 1 098 240, High Card 1 302 540.
- Benchmarks `BenchmarkH5_VariantA` (H2) und `BenchmarkH5_VariantB` (H3) messen die Laufzeit über dieselben Hände. Ergebnisse und Einordnung stehen unten unter „Design-Notizen“.

### H6 Gewinnwahrscheinlichkeit
- `func CalcWinProb(playerCards, talon []Card, noOfPlayers int) (float32, error)` liefert einen Wert zwischen 0 und 1.
- Eingaben: genau 2 eigene Karten, 0/3/4/5 Board-Karten, 2–10 Spieler (einschließlich des eigenen). Keine Karte darf doppelt vorkommen. Andernfalls gibt die Funktion einen Fehler zurück, der `ErrValidation` umschließt.
- Verfahren: Monte-Carlo-Simulation mit 100 000 Durchläufen. Pro Durchlauf werden die fehlenden Board-Karten und je 2 Karten pro Gegner zufällig aus dem Restdeck gezogen.
- Wertung je Durchlauf: Sieg = 1, Unentschieden mit k Spielern = 1/k (Split Pot), Niederlage = 0.
- Die Zufallsquelle ist injizierbar. Die Simulation läuft parallel in einer festen Anzahl von Teilen, damit dasselbe Seed unabhängig von der CPU-Anzahl dasselbe Ergebnis liefert.
- Akzeptanz:
  - Das Ergebnis liegt immer in `[0, 1]`.
  - A♠ A♥ gegen 1 Gegner, ohne Board: ≈ 0,85 (± 0,01)
  - 7♣ 2♦ gegen 1 Gegner, ohne Board: ≈ 0,35 (± 0,01)
  - Royal Flush komplett auf dem Board → genau 1/n bei n Spielern (alle splitten)
  - Eigener Royal Flush → genau 1
  - Mehr Gegner → niedrigere Wahrscheinlichkeit (AA mit 2 Spielern > AA mit 6 Spielern)
  - Antwortzeit im normalen Betrieb unter 1 Sekunde, auch bei 10 Spielern

### H7 HTTP-API
- `POST /api/evaluate` `{ "cards": ["AS","KS",…] }` mit 5–7 Karten → `{ "handVal": "FLUSH", "best": [...], "variantA": "...", "variantB": "..." }`. `variantA`/`variantB` zeigen das Ergebnis beider Implementierungen und dienen zur Kontrolle.
- `POST /api/compare` `{ "a": [...], "b": [...] }` mit je 5–7 Karten → `{ "winner": "a" | "b" | "tie", "handValA": ..., "handValB": ..., "bestA": [...], "bestB": [...] }`
- `POST /api/winprob` `{ "playerCards": [...], "talon": [...], "noOfPlayers": 4 }` → `{ "winProb": 0.312 }`
- Ungültige Eingaben ergeben HTTP 400 mit `{ "error": "…" }` und einer deutschen, für Nutzer verständlichen Meldung.
- CORS ist offen, weil das Frontend getrennt ausgeliefert wird.

### H8 Web-Oberfläche
- Liegt in einem eigenen Ordner `frontend/`: reines HTML/CSS/JS ohne Build-Schritt. Alle Ergebnisse kommen von der API (H7); Bewertungslogik gibt es im Frontend nicht.
- Karten werden per Klick aus allen 52 Karten gewählt und landen in „Meine Karten“ (2) oder „Talon“ (bis 5). Ein Klick auf eine gelegte Karte nimmt sie wieder weg. Die Spielerzahl ist zwischen 2 und 10 einstellbar.
- „Zufällig austeilen“ legt 2 eigene Karten und den Flop. „Nächste Karte“ deckt Schritt für Schritt auf: Preflop → Flop → Turn → River. „Zurücksetzen“ leert den Tisch.
- Bei jeder Änderung wird automatisch neu gerechnet. Angezeigt werden die beste Hand mit Kategorie (beide Implementierungen) und die Gewinnwahrscheinlichkeit in Prozent.
- Ist das Backend nicht erreichbar, zeigt die Kopfzeile das an.

## Entscheidungen

- **Zwei Bewertungs-Implementierungen.** Die Tabellen-Variante (H3) ist die lesbare Referenz. Die Gruppierungs-Variante (H2) ist unabhängig davon geschrieben, sodass der Vollvergleich in H5 Fehler in beiden aufdecken würde.
- **Monte Carlo statt exakter Aufzählung.** Exakt aufzählen ist ab drei Spielern vor dem Flop nicht mehr in akzeptabler Zeit machbar. 100 000 Durchläufe ergeben eine Standardabweichung unter 0,002, was für die Anzeige reicht.
- **Split Pot zählt anteilig.** Das entspricht der üblichen Definition von Equity und sorgt dafür, dass sich die Werte aller Spieler zu 1 addieren.
- **`float32` als Rückgabetyp.** Mehr Genauigkeit liefert die Simulation ohnehin nicht.
- **Frontend getrennt vom Backend.** Die API soll auch ohne Oberfläche nutzbar bleiben, und das Frontend lässt sich austauschen.

## Umsetzungsstatus

| ID | Status | Umsetzung | Tests |
|---|---|---|---|
| H1 | ✅ | `internal/card/card.go`, `internal/eval/handval.go`, `hand.go` | `TestH1_*` |
| H2 | ✅ | `internal/eval/simple.go` (`SimpleEvaluator`) | `TestH3_ReferenceHands` (prüft beide Implementierungen) |
| H3 | ✅ | `internal/eval/array.go` (`ArrayEvaluator`, `cardsCalculator`) | `TestH3_ReferenceHands` |
| H4 | ✅ | `Hand.Compare`, `Score.Compare`, `BestHand` | `TestH4_*` |
| H5 | ✅ | Vollaufzählung + Benchmarks in `internal/eval/eval_test.go` | `TestH5_AllHandsBothVariantsAgree`, `BenchmarkH5_*` |
| H6 | ✅ | `internal/prob/winprob.go` (`CalcWinProb`) | `TestH6_*` |
| H7 | ✅ | `internal/handler/handler.go`, `main.go` | `TestH7_*` |
| H8 | ✅ | `frontend/` | manuell |

## Design-Notizen: Gruppieren vs. Zähltabelle

Gemessen auf einem i9-13900H mit Go 1.27 (`go test -bench . ./internal/eval`):

| | Gruppieren (H2, `SimpleEvaluator`) | Zähltabelle (H3, `ArrayEvaluator`) |
|---|---|---|
| Idee | Ränge sortieren, gleiche Ränge gruppieren; das Muster der Gruppengrößen bestimmt die Kategorie | Karten in `cardsCalculator[5][14]` zählen und die Kategorie an Zeilen- und Spaltensummen ablesen |
| Korrektheit | alle 2 598 960 Hände identisch bewertet, Häufigkeiten stimmen | identisch |
| Alle 2 598 960 Hände | ≈ 0,13 s (≈ 48 ns pro Hand) | ≈ 0,52 s (≈ 200 ns pro Hand) |
| Allokationen pro Bewertung | 0 | 0 |
| `CalcWinProb` (100 000 Spiele, 6 Spieler) | ≈ 0,12 s | ≈ 0,32 s |
| Lesbarkeit | kompakt, aber man muss die Muster-Logik kennen | jede Regel ist eine eigene `is…`-Methode und direkt an der Tabelle nachvollziehbar |
| Erweiterbarkeit | neue Regel = neues Gruppenmuster | neue Regel = neue `is…`-Methode; die Tabelle liefert Farb- und Rangsummen gleichzeitig |

**Fazit:** Beide liefern exakt dieselben Ergebnisse, Kicker eingeschlossen. Die Zähltabelle ist leichter zu lesen
und zu prüfen und bleibt deshalb Standard. Das Gruppieren ist schneller (≈ 4× bei der reinen Bewertung,
≈ 2,5–3× in `CalcWinProb`), weil es keine 70-Felder-Tabelle füllen und mehrfach durchlaufen muss und Straßen
ohne Umweg über einen String erkennt. Sollte die Simulation zu langsam werden, lässt sie sich mit
`Simulator{Evaluator: eval.SimpleEvaluator{}}` umstellen.

Referenzwerte `CalcWinProb` (100 000 Spiele, fester Seed): A♠ A♥ gegen 1 Gegner 0,853 · 7♣ 2♦ gegen 1 Gegner 0,348 ·
A♠ A♥ gegen 5 Gegner 0,493 · A♠ K♠ gegen 9 Gegner 0,206.
