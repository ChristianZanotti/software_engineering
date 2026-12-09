# Prompts

Alle Prompts, mit denen dieses Projekt zusammen mit Claude Code (Modell Claude Opus 5.5) entwickelt wurde, in
chronologischer Reihenfolge und im Wortlaut. Rückfragen von Claude und die Antworten darauf sind ebenfalls
aufgeführt, weil sie die Spezifikation mitbestimmt haben.

Vorgehen wie im vorherigen Projekt (`aufgabe-1/`): **Spec-Driven Development**. Die `README.md` ist die
Spezifikation, die `CLAUDE.md` die Arbeitsanweisung für Claude. Erst wird die Spezifikation geschrieben und
abgestimmt, dann implementiert.

---

## Prompt 1: Repo vorbereiten und Aufgabe einlesen

**Anhänge:**
- Foto des Tafelbilds mit der Aufgabenstellung → [`docs/tafelbild.jpg`](docs/tafelbild.jpg)
- Foliensatz „2026-11-30 2-dim.Arrays, Texas Hold'em hand eval.pdf“ (Bewertung einer Hand nach Texas-Hold'em-Regeln, `HandVal`, `cardsCalculator`, `isPoker`, `isFlush`, `isStraight`)

> This is the repo of a previous exercise, shelf the current content so that i can reuse this repo for the next exercise. I provided the image of the next exercise and somne background. If anything is uncler i want you to ask before doing. In general we are doing the same development strategy as in the previous exercise

**Rückfragen von Claude und Antworten:**

| Frage | Antwort |
|---|---|
| Wie soll der bisherige Inhalt (Aufgabe 1) beiseitegelegt werden? | Move to subfolder (→ `aufgabe-1/`) |
| Welche Sprache: Java (wie in den Folien) oder Go (wie in Aufgabe 1)? | This is mentioned in the exercise description |
| Was bedeutet „+ Vergleich“ an der Tafel? | No idea |
| Soll es ein Frontend geben? | do a small ui, but separate the backend |

Ergebnis: Aufgabe 1 nach `aufgabe-1/` verschoben; erste Fassung von `README.md` und `CLAUDE.md` (fälschlich mit Java, weil die Tafel als „Backend info“ gelesen wurde).

## Prompt 2: Tafelbild korrekt lesen

> It says Backend in GO... Look at the image again carefully, list the text on it, that clarifies a lot. 2 good. 3. Nah its fine

(„2 good“ = „Vergleich“ meint beides: Hand gegen Hand und die beiden Varianten gegeneinander. „3. Nah its fine“ = ein Unentschieden mit k Spielern zählt als 1/k.)

Ergebnis: Tafeltext transkribiert, Spezifikation und `CLAUDE.md` auf Go umgestellt.

## Prompt 3: Umsetzen

> go ahead

Ergebnis: Spezifikation committet, danach Implementierung von H1–H8 mit Tests (beide Bewertungsvarianten, Vollvergleich aller 2 598 960 Hände, `calcWinProb`, HTTP-API, Web-Oberfläche).

## Prompt 4: „B.P.“ an der Tafel klären

> "B.P." means 3 Points... (-> VL) probably means like in the Vorlesung. The last row on the blackboard in the image is worth 2 Points, so they would add up to 5 (3+2)

Ergebnis: Punkteverteilung in der Spezifikation festgehalten.

## Prompt 5: Dokumentation umformulieren

> rewrite the CLAUDE.md and README.md in a way where they look like requirements written by a human developer, not like an exercise

Ergebnis: `README.md` und `CLAUDE.md` als Projektspezifikation formuliert, Bezüge auf Folien/Tafel aus Code-Kommentaren entfernt.

## Prompt 6: Veröffentlichen

> merge it into main and push

## Prompt 7: Abgabe vorbereiten

> Geben Sie ausschließlich den GitHub-Link für die nachfolgende Aufgabe ab. Das GitHub-Repo hat die Prompts und die Beschreibung des Vergleichs zu enthalten.
>
> Suche nach informationen hierzu in den Übergebenen materialien

Ergebnis: diese Datei, die Beschreibung des Vergleichs in [`VERGLEICH.md`](VERGLEICH.md) und das Tafelbild in [`docs/`](docs/).
