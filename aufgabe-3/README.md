# Texas Hold'em – Handbewertung & Gewinnwahrscheinlichkeit (Aufgabe 3, 5 Punkte)

Entwickelt mit **Spec-Driven Development (SDD)**:

- **README.md** (diese Datei) = *Spezifikation*: **was** das System können muss (Anforderungen mit IDs + Akzeptanzkriterien).
- **CLAUDE.md** = *Arbeitsanweisung*: **wie** entwickelt wird (Stack, Architektur, Konventionen, Workflow).

Tests tragen die Anforderungs-ID im Namen (z. B. `TestH3_StraightWithLowAce`).

Grundlage: Tafelbild + Folien „Bewertung einer Hand nach Texas Hold'em Regeln“ (2026-11-30). Tafeltext:

> **Aufgabe 3: Texas Hold'em Backend in Go** (5 Punkte)
> – Variante ohne 2-dim. Array / mit 2-d. Array + Vergleich  3P (→ VL)
> – calcWinProb(↓ playerCards, ↓ talon, ↓ noOfPlayers) ↑ 0..1 (float)  2P

| Tafel | Inhalt | Punkte | Anforderungen |
|---|---|---|---|
| Variante ohne / mit 2-dim. Array + Vergleich (→ VL) | Handbewertung zweimal implementieren und vergleichen; die 2-dim. Variante wie in der Vorlesung (Folien) | 3 | H1–H5 |
| `calcWinProb(playerCards, talon, noOfPlayers) → 0..1 (float)` | Gewinnwahrscheinlichkeit | 2 | H6 |
| (Zusatz) | kleine Web-Oberfläche, vom Backend getrennt | – | H7, H8 |

---

## Schnellstart

```bash
cd backend
go test ./...                      # alle Tests
go test -bench . ./internal/eval   # Laufzeitvergleich der Varianten (H5)
go run .                           # API auf http://localhost:8080  (PORT=9000 überschreibt)

cd ../frontend && python -m http.server 5173   # UI auf http://localhost:5173
```

Keine externen Abhängigkeiten, nur Go ≥ 1.22 (Standardbibliothek).

---

## Glossar

| Begriff | Bedeutung |
|---|---|
| **Card** | Karte aus `Suit` (Farbe: Club, Diamond, Heart, Spade) und `Rank` (Wert: Two … Ace) |
| **Hand** | 5 Karten, die bewertet werden |
| **playerCards** | die 2 verdeckten Karten (Hole Cards) des eigenen Spielers |
| **talon** | die offenen Gemeinschaftskarten (Board): 0, 3, 4 oder 5 Karten |
| **HandVal** | Aufzähltyp der Handkategorie (Folie 5) |
| **cardsCalculator** | 2-dim. Array `[5][14]int`: Zeilen = Suit (+ Σ-Zeile 4), Spalten = Rank (+ Σ-Spalte 13) (Folien 8–11) |
| **Kicker** | Beikarte, die bei gleicher Kategorie entscheidet (Norvig: `<7, 14, 12>` = Vierling Asse, Kicker Dame) |

---

## Spezifikation

### H1 Datenmodell
- `Suit` (Club, Diamond, Heart, Spade), `Rank` (Two … Ace), `Card{Suit, Rank}`.
- `HandVal` als Aufzähltyp (`iota`) exakt in der Reihenfolge von Folie 5: `HighCard, OnePair, TwoPairs, ThreeOfAKind, Straight, Flush, FullHouse, Poker, StraightFlush, RoyalFlush, NotValid`; `String()` liefert die Folien-Namen (`"TWOPAIRS"` …).
- Struct `Hand` mit Feld `handVal HandVal`, initial `NotValid` (Folie 6), Methode `HandVal()` berechnet und speichert den Wert.
- Kurzschreibweise zum Parsen und Ausgeben: `"AS"` = Ass Pik, `"TD"` = 10 Karo, `"7H"`, `"2C"`.
- Akzeptanz: Eine Hand mit ≠ 5 Karten oder mit doppelten Karten liefert `NotValid`.

### H2 Bewertung – Variante A **ohne** 2-dim. Array
- Implementiert das Interface `Evaluator` nur mit 1-dim. Strukturen (z. B. Zähl-Array pro Rank, sortierte Ränge).
- Liefert `HandVal` und die Tie-Break-Ränge (siehe H4).

### H3 Bewertung – Variante B **mit** 2-dim. Array
- Implementiert `Evaluator` mit `cardsCalculator [5][14]int` wie auf Folien 10–11 (inkl. Zeilen- und Spaltensummen).
- Prüfmethoden wie auf den Folien: `isPoker()` (Spaltensumme == 4), `isFlush()` (Zeilensumme == 5), `isStraight()` (Σ-Zeile als String mit Ass vorne und hinten, `strings.Contains(…, "11111")`), dazu analog `isFullHouse()`, `isThreeOfAKind()`, `isTwoPairs()`, `isOnePair()`, `isStraightFlush()`, `isRoyalFlush()`.
- Akzeptanz (beide Varianten), Beispiele der Folien:
  - 6♠ 6♣ 10♣ 10♦ K♦ → `TWOPAIRS`
  - K♣ K♥ K♠ 10♣ 10♠ → `FULLHOUSE`
  - 8♣ 8♦ 8♥ 8♠ Q♣ → `POKER`
  - Q♣ 8♣ 6♣ 4♣ 3♣ → `FLUSH`
  - 2♦ 3♣ 4♠ 5♦ 6♣ → `STRAIGHT`
  - 5♣ 6♣ 7♣ 8♣ 9♣ → `STRAIGHTFLUSH`
  - 10♣ J♣ Q♣ K♣ A♣ → `ROYALFLUSH`
  - A 2 3 4 5 (gemischte Farben) → `STRAIGHT` (Ass als 1); Q K A 2 3 → **kein** Straight.

### H4 Vergleich zweier Hände
- `Hand.Compare(other Hand) int` (−1/0/1): zuerst `HandVal`, bei Gleichstand die Tie-Break-Ränge (Norvig-Tupel).
- Texas Hold'em: es zählt die **beste 5-Karten-Hand aus bis zu 7 Karten** (2 playerCards + talon): `BestHand(cards []Card) Hand` für 5–7 Karten.
- Akzeptanz: Paar Asse > Paar Könige; gleiches Paar → höherer Kicker gewinnt; Wheel (A-2-3-4-5) < 2-3-4-5-6; gleiche Wertigkeit in anderen Farben → 0.

### H5 Vergleich der beiden Varianten
- **Korrektheit:** Test lässt beide Varianten über **alle 2 598 960** 5-Karten-Hände laufen. Akzeptanz: beide liefern für jede Hand dasselbe Ergebnis, und die Häufigkeiten stimmen:
  Royal Flush 4, Straight Flush 36, Poker 624, Full House 3 744, Flush 5 108, Straight 10 200, Drilling 54 912, Zwei Paare 123 552, Ein Paar 1 098 240, High Card 1 302 540.
- **Laufzeit:** Go-Benchmarks (`BenchmarkVariantA`, `BenchmarkVariantB`) über dieselben Hände.
- **Diskussion:** Abschnitt „Vergleich der Varianten“ unten (Lesbarkeit, Erweiterbarkeit, Laufzeit, Speicher).

### H6 `calcWinProb(playerCards, talon, noOfPlayers)` → `float32` 0..1 (2 P)
- Signatur: `func CalcWinProb(playerCards, talon []Card, noOfPlayers int) (float32, error)`.
- Eingaben: genau 2 playerCards, 0/3/4/5 talon-Karten, `noOfPlayers` 2–10 (inkl. eigener Spieler), keine doppelten Karten, sonst Fehler `ErrValidation`.
- Verfahren: **Monte-Carlo-Simulation**: fehlende talon-Karten und die Hole Cards der Gegner werden zufällig aus dem Restdeck gezogen, Standard 100 000 Durchläufe (Zufallsquelle injizierbar für deterministische Tests; parallel in 16 festen Teilen, Ergebnis bei gleichem Seed identisch).
- Wertung: Sieg = 1, Unentschieden mit k Spielern = 1/k (Split Pot), Niederlage = 0.
- Akzeptanz:
  - Ergebnis immer in `[0, 1]`.
  - A♠ A♥ gegen 1 Gegner, leerer talon: ≈ 0,85 (± 0,01).
  - 7♣ 2♦ gegen 1 Gegner, leerer talon: ≈ 0,35 (± 0,01).
  - Royal Flush komplett im talon → exakt 1/n bei n Spielern (alle splitten).
  - Mehr Gegner → niedrigere Wahrscheinlichkeit (AA: 2 Spieler > 6 Spieler).

### H7 HTTP-API (Backend, eigenständig)
- `POST /api/evaluate` `{ "cards": ["AS","KS",…] }` (5–7 Karten) → `{ "handVal": "FLUSH", "best": [...], "variantA": "...", "variantB": "..." }`
- `POST /api/compare` `{ "a": [...], "b": [...] }` (je 5–7 Karten) → `{ "winner": "a" | "b" | "tie", "handValA": ..., "handValB": ..., "bestA": [...], "bestB": [...] }`
- `POST /api/winprob` `{ "playerCards": [...], "talon": [...], "noOfPlayers": 4 }` → `{ "winProb": 0.312 }`
- Fehlerhafte Eingabe → 400 mit deutscher Fehlermeldung `{ "error": "…" }`. CORS erlaubt, damit das Frontend separat laufen kann.

### H8 Web-Oberfläche (Frontend, getrennt vom Backend)
- Eigener Ordner `frontend/`, reines HTML/CSS/JS, spricht **nur** über die API (H7).
- Kartenauswahl per Klick (52 Karten), Zuordnung zu „Meine Karten“ (2) und „Talon“ (0–5), Spielerzahl 2–10.
- Komfort: „Zufällig austeilen“ (2 + Flop), „Nächste Karte“ (Preflop → Flop → Turn → River), „Zurücksetzen“; Karte im Platz anklicken = entfernen.
- Anzeige: beste Hand + `HandVal` (beide Varianten), Gewinnwahrscheinlichkeit in %; Berechnung automatisch bei jeder Änderung.
- Ist das Backend nicht erreichbar, zeigt die Kopfzeile das an.

---

## Entscheidungen
- **Go** (Tafel: „Backend in Go“); Folien-Bezeichner (`handVal`, `cardsCalculator`, `isPoker`, `talon`, `noOfPlayers`) werden übernommen.
- **„Vergleich“** = beides: Hand gegen Hand (H4) **und** Variante A gegen B (H5).
- **Split Pot** zählt anteilig (1/k).
- **Rückgabetyp** `float32`, wie „float“ an der Tafel.

- **„B.P. (→ VL)“** an der Tafel = **3 Punkte**, „→ VL“ = wie in der Vorlesung (Folien). Zusammen mit den 2 Punkten für `calcWinProb` ergibt das die 5 Punkte der Aufgabe.

## Umsetzungsstatus

| ID | Status | Umsetzung | Tests |
|---|---|---|---|
| H1 | ✅ | `internal/card/card.go`, `internal/eval/handval.go`, `hand.go` | `TestH1_*` |
| H2 | ✅ | `internal/eval/simple.go` (`SimpleEvaluator`) | `TestH3_SlideExamples` (beide Varianten) |
| H3 | ✅ | `internal/eval/array.go` (`ArrayEvaluator`, `cardsCalculator`) | `TestH3_SlideExamples` |
| H4 | ✅ | `Hand.Compare`, `Score.Compare`, `BestHand` | `TestH4_*` |
| H5 | ✅ | Vollaufzählung + Benchmarks in `internal/eval/eval_test.go` | `TestH5_AllHandsBothVariantsAgree`, `BenchmarkH5_*` |
| H6 | ✅ | `internal/prob/winprob.go` (`CalcWinProb`) | `TestH6_*` |
| H7 | ✅ | `internal/handler/handler.go`, `main.go` | `TestH7_*` |
| H8 | ✅ | `frontend/` | manuell |

## Vergleich der Varianten

Gemessen auf einem i9-13900H, Go 1.27 (`go test -bench . ./internal/eval`):

| | Variante A – ohne 2-dim. Array | Variante B – mit 2-dim. Array |
|---|---|---|
| Idee | Ränge sortieren, Gruppen gleicher Ränge bilden, Muster der Gruppengrößen (4-1, 3-2, 3-1-1, …) bestimmt die Kategorie (Norvig) | Karten in `cardsCalculator[5][14]` zählen, Kategorie an Zeilen-/Spaltensummen ablesen (Folien) |
| Korrektheit | alle 2 598 960 Hände identisch bewertet, Häufigkeiten stimmen | ← gleich |
| Laufzeit alle 2 598 960 Hände | ≈ 0,13 s (≈ 48 ns/Hand) | ≈ 0,52 s (≈ 200 ns/Hand) |
| Speicher je Bewertung | 0 Allokationen | 0 Allokationen |
| `calcWinProb` (100 000 Spiele, 6 Spieler) | ≈ 0,12 s | ≈ 0,32 s |
| Lesbarkeit | kompakt, aber die Muster-Logik muss man „kennen“ | sehr anschaulich: jede Regel ist eine eigene kleine Methode (`isPoker`, `isFlush`, …), direkt aus der Tabelle ablesbar |
| Erweiterbarkeit | neue Regeln = neues Gruppenmuster | neue Regeln = neue `is…`-Methode; die Tabelle liefert Farb- **und** Rangsummen gleichzeitig |

**Fazit:** Beide Varianten liefern exakt dieselben Ergebnisse (inkl. Kicker). Variante B ist didaktisch klarer und
näher an den Regeln formuliert. Variante A ist schneller (≈ 4× bei der reinen Bewertung, ≈ 2,5–3× in `calcWinProb`), weil sie kein 70-Felder-Array füllen und
mehrfach durchlaufen muss und Straßen ohne String-Aufbau erkennt. Standard im Backend ist Variante B (Aufgabe),
für `calcWinProb` ließe sich A per `Simulator{Evaluator: eval.SimpleEvaluator{}}` einsetzen.

Kontrollwerte `calcWinProb` (100 000 Spiele, Seed fest): A♠ A♥ gegen 1 Gegner 0,853 · 7♣ 2♦ gegen 1 Gegner 0,348 ·
A♠ A♥ gegen 5 Gegner 0,493 · A♠ K♠ gegen 9 Gegner 0,206.
