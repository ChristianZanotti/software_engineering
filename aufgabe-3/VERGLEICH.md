# Vergleich: Handbewertung ohne und mit 2-dim. Array

Die Bewertung einer Poker-Hand ist zweimal implementiert, einmal **ohne** und einmal **mit** zweidimensionalem
Array. Dieses Dokument beschreibt beide Varianten, wie sie verglichen wurden und was dabei herauskam.

## Die beiden Varianten

### Variante A: ohne 2-dim. Array, [`SimpleEvaluator`](backend/internal/eval/simple.go)

1. Die 5 Ränge werden absteigend sortiert.
2. Gleiche Ränge werden zu Gruppen zusammengefasst und nach (Anzahl, Rang) sortiert.
   Beispiel K♣ K♥ K♠ 10♣ 10♠ → Gruppen `(K, 3), (10, 2)`.
3. Das Muster der Gruppengrößen bestimmt die Kategorie: `4-1` Poker, `3-2` Full House, `3-1-1` Drilling,
   `2-2-1` zwei Paare, `2-1-1-1` ein Paar.
4. Flush: alle Karten haben die Farbe der ersten. Straße: 5 verschiedene Ränge mit Abstand 4, oder A-5-4-3-2.
5. Die Ränge der Gruppen in dieser Reihenfolge sind zugleich die Kicker für den Vergleich zweier Hände
   (Idee von Peter Norvig, z. B. `(POKER, A, Q)`).

Es werden nur eindimensionale Arrays fester Größe verwendet.

### Variante B: mit 2-dim. Array, [`ArrayEvaluator`](backend/internal/eval/array.go)

Jede Karte wird in die Tabelle `cardsCalculator [5][14]int` eingetragen: Zeile = Farbe, Spalte = Rang.
Zeile 4 enthält die Spaltensummen (Anzahl je Rang), Spalte 13 die Zeilensummen (Anzahl je Farbe).

```
         2  3  4  5  6  7  8  9 10  J  Q  K  A | Σ
C        .  .  .  .  .  .  .  .  1  .  .  1  . | 2
D        .  .  .  .  .  .  .  .  .  .  .  .  . | 0
H        .  .  .  .  .  .  .  .  .  .  .  1  . | 1
S        .  .  .  .  .  .  .  .  1  .  .  1  . | 2
Σ        0  0  0  0  0  0  0  0  2  0  0  3  0          → Full House (3 + 2)
```

Jede Regel ist eine eigene kleine Methode, die an den Summen abliest:

| Methode | Prüfung |
|---|---|
| `isPoker()` | eine Spaltensumme (Zeile 4) ist 4 |
| `isFlush()` | eine Zeilensumme (Spalte 13) ist 5 |
| `isStraight()` | die Summenzeile als Ziffernfolge, mit der Anzahl der Asse vorne und hinten, enthält `"11111"` (so zählt das Ass auch als 1) |
| `isFullHouse()` | genau eine Spaltensumme 3 und eine 2 |
| `isThreeOfAKind()`, `isTwoPairs()`, `isOnePair()` | Anzahl der Spaltensummen 3 bzw. 2 |
| `isStraightFlush()`, `isRoyalFlush()` | Kombination aus Straße und Flush, Royal mit Ass als höchster Karte |

Die Kicker werden aus der Summenzeile gelesen: zuerst Ränge mit Anzahl 4, dann 3, 2, 1, jeweils vom Ass abwärts.

## Wie verglichen wurde

1. **Korrektheit:** Der Test [`TestH5_AllHandsBothVariantsAgree`](backend/internal/eval/eval_test.go) bewertet
   **alle 2 598 960** möglichen 5-Karten-Hände mit beiden Varianten. Er prüft, dass Kategorie **und** Kicker
   bei jeder Hand übereinstimmen, und vergleicht die Häufigkeiten mit den bekannten Werten.
2. **Beispiele:** Beide Varianten müssen dieselben Referenzhände erkennen (`TestH3_ReferenceHands`), darunter
   Sonderfälle wie A-2-3-4-5 (Straße mit Ass als 1) und Q-K-A-2-3 (keine Straße).
3. **Laufzeit:** Die Go-Benchmarks `BenchmarkH5_VariantA` und `BenchmarkH5_VariantB` messen beide Varianten über
   dieselben 2 598 960 Hände, einschließlich der Speicher-Allokationen.
4. **Praxis:** `calcWinProb` (Monte-Carlo-Simulation, 100 000 Spiele) wurde mit beiden Varianten laufen gelassen.
   Gemessen wurden Laufzeit und Ergebnis.

Reproduzieren:

```bash
cd backend
go test -run TestH5 -v ./internal/eval             # Vollvergleich
go test -run xxx -bench . -benchmem ./internal/eval # Laufzeit
```

## Ergebnisse

Gemessen auf einem Intel i9-13900H mit Go 1.27.

**Häufigkeiten aller 2 598 960 Hände: bei beiden Varianten identisch und korrekt**

| Kategorie | Anzahl |
|---|---:|
| Royal Flush | 4 |
| Straight Flush | 36 |
| Poker | 624 |
| Full House | 3 744 |
| Flush | 5 108 |
| Straße | 10 200 |
| Drilling | 54 912 |
| Zwei Paare | 123 552 |
| Ein Paar | 1 098 240 |
| High Card | 1 302 540 |

**Laufzeit und Speicher**

| | A: ohne 2-dim. Array | B: mit 2-dim. Array |
|---|---:|---:|
| alle 2 598 960 Hände | ≈ 0,13 s | ≈ 0,52 s |
| pro Hand | ≈ 48 ns | ≈ 200 ns |
| Allokationen pro Bewertung | 0 | 0 |
| `calcWinProb`, 2 Spieler (A♠ A♥) | ≈ 44 ms | ≈ 120 ms |
| `calcWinProb`, 6 Spieler (A♠ A♥) | ≈ 116 ms | ≈ 319 ms |
| `calcWinProb`, 10 Spieler (A♠ K♠) | ≈ 166 ms | ≈ 331 ms |

Bei gleichem Zufalls-Seed liefert `calcWinProb` mit beiden Varianten exakt dieselben Werte (z. B. A♠ A♥ gegen
1 Gegner 0,8526; 7♣ 2♦ gegen 1 Gegner 0,3480).

## Bewertung

| Kriterium | A: ohne 2-dim. Array | B: mit 2-dim. Array |
|---|---|---|
| Korrektheit | ✔ identisch | ✔ identisch |
| Laufzeit | **≈ 4× schneller** bei der reinen Bewertung, ≈ 2–3× in `calcWinProb` | langsamer: die 70-Felder-Tabelle wird gefüllt und mehrfach durchlaufen, Straßen werden über eine Ziffernfolge gesucht |
| Speicher | wenige Bytes auf dem Stack | 70 `int`-Felder (560 Byte) auf dem Stack; ebenfalls keine Heap-Allokationen |
| Lesbarkeit | kompakt, aber man muss das Prinzip „Muster der Gruppengrößen“ kennen | **sehr anschaulich**: die Tabelle lässt sich auf Papier nachvollziehen, jede Regel ist eine eigene `is…`-Methode |
| Erweiterbarkeit | neue Regel = neues Gruppenmuster; farbbezogene Regeln brauchen eigene Logik | **Farb- und Rangsummen liegen gleichzeitig vor**; neue Regel = neue `is…`-Methode |
| Testbarkeit | eine Funktion, getestet über ihre Ergebnisse | jede Regel einzeln prüfbar |

## Fazit

Beide Varianten sind gleichwertig korrekt: Über alle möglichen Hände stimmen sie vollständig überein, Kicker
eingeschlossen.

- **Variante B (mit 2-dim. Array)** ist die verständlichere Lösung. Die Tabelle macht Farb- und Rangverteilung
  sichtbar, und jede Poker-Regel lässt sich als kurze Abfrage auf Zeilen- oder Spaltensummen formulieren. Deshalb
  ist sie im Backend der Standard.
- **Variante A (ohne 2-dim. Array)** ist etwa viermal schneller, weil sie mit 5 sortierten Werten statt einer
  5×14-Tabelle arbeitet. Das lohnt sich dort, wo sehr viele Hände bewertet werden, also in der
  Monte-Carlo-Simulation von `calcWinProb`.

Dass es zwei unabhängig geschriebene Varianten gibt, hat zusätzlich einen praktischen Nutzen: Jede dient der
anderen als Kontrolle. Ein Fehler in einer der beiden wäre im Vollvergleich sofort aufgefallen.
