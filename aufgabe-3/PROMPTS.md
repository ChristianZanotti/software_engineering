# Prompts

Das Projekt wurde mit Claude Code (Claude Opus 5.5) nach **Spec-Driven Development (SDD)** entwickelt:

| Datei | Rolle |
|---|---|
| `README.md` | **Spezifikation**: was das System können muss, Anforderungen `H1`–`H8` mit Akzeptanzkriterien |
| `CLAUDE.md` | **Arbeitsanweisung**: wie entwickelt wird (Stack, Struktur, Konventionen, Workflow) |
| Tests `TestHx_…` | **Nachweis**: jede Anforderung ist über ihre ID im Testnamen abgesichert |

Ablauf: Spezifikation schreiben → offene Punkte klären → Spezifikation freigeben → gegen die IDs implementieren
→ verifizieren → Status und Ergebnisse in die Dokumentation zurückschreiben. Code wird erst geschrieben, wenn
die Spezifikation steht; ändert sich eine Anforderung, wird zuerst die README angepasst.

Die Prompts sind nach diesen Phasen geordnet.

---

## Phase 0: Repository vorbereiten

> Das Repository enthält bereits ein abgeschlossenes Projekt. Verschiebe es in einen Unterordner (`aufgabe-1/`),
> ohne die Git-Historie zu verlieren, und stelle sicher, dass dessen Tests danach weiterhin laufen.
> Das neue Projekt bekommt einen eigenen Ordner. Wir arbeiten wieder nach Spec-Driven Development wie im
> vorherigen Projekt. Wenn etwas unklar ist, frag nach, bevor du etwas änderst.

## Phase 1: Spezifikation erstellen

**Eingaben:** Anforderungsskizze [`docs/tafelbild.jpg`](docs/tafelbild.jpg) und ein Fachkonzept zur
Handbewertung (Aufzähltyp `HandVal`, Zähltabelle `cardsCalculator[5][14]`, Prüfmethoden `isPoker`, `isFlush`,
`isStraight`, Beispielhände).

> Lies die Anforderungsskizze und das Fachkonzept sorgfältig und transkribiere zuerst den Text der Skizze.
> Erstelle daraus eine `README.md` als Spezifikation: Glossar, Anforderungen mit IDs (`H1` …) und prüfbaren
> Akzeptanzkriterien, Schnellstart, Abschnitt „Umsetzungsstatus“. Erstelle eine `CLAUDE.md` mit Stack,
> Ordnerstruktur, Konventionen und dem SDD-Workflow.
>
> Fachlicher Umfang:
> - Bewertung einer 5-Karten-Hand nach Texas-Hold'em-Regeln, in zwei Varianten: ohne und mit 2-dim. Array
>   (Zähltabelle wie im Fachkonzept), plus Vergleich
> - `calcWinProb(playerCards, talon, noOfPlayers)` → Gewinnwahrscheinlichkeit 0..1 als `float`
> - eine kleine Web-Oberfläche, die vom Backend getrennt ist
>
> Noch nichts implementieren. Liste alle Annahmen und offenen Punkte am Ende der Spezifikation auf.

## Phase 2: Offene Punkte klären

> Antworten auf die offenen Punkte, bitte in die Spezifikation übernehmen:
> 1. **Sprache:** Das Backend ist in Go, so steht es in der Skizze. Stack und Konventionen wie im vorherigen Projekt.
> 2. **„Vergleich“:** beides: Hand gegen Hand (inkl. Kicker, beste 5 aus 7 Karten) **und** die beiden
>    Bewertungsvarianten gegeneinander.
> 3. **Unentschieden** in `calcWinProb`: Ein Split mit k Spielern zählt als 1/k Sieg.
> 4. **Frontend:** klein, eigener Ordner, spricht nur über die HTTP-API mit dem Backend.
> 5. **Gewichtung:** Die Bewertungsvarianten mit Vergleich machen 3 von 5 Teilen aus, `calcWinProb` 2 von 5;
>    die Variante mit 2-dim. Array folgt dem Fachkonzept.
>
> Schreib die Entscheidungen mit Begründung in einen Abschnitt „Entscheidungen“.

## Phase 3: Spezifikation freigeben und implementieren

> Die Spezifikation ist freigegeben. Committe sie, dann implementiere die Anforderungen in dieser Reihenfolge:
> H1–H5 (Modell, beide Bewertungsvarianten, Handvergleich, Vergleich der Varianten), H6 (`calcWinProb`),
> H7 (HTTP-API), H8 (Frontend).
>
> Für jede Anforderung:
> - zuerst Tests schreiben, die die Akzeptanzkriterien abbilden; Testname mit ID (`TestH3_…`)
> - implementieren, bis die Tests grün sind
> - `gofmt -w .`, `go vet ./...`, `go test ./...` müssen sauber sein
> - Commit mit ID in der Message (`H6: calcWinProb per Monte-Carlo-Simulation`)
>
> Weicht etwas von der Spezifikation ab oder ist sie unvollständig, passe zuerst die README an und dann den Code.

## Phase 4: Verifizieren

> Prüfe die Umsetzung gegen die Spezifikation:
> - Vollvergleich: beide Bewertungsvarianten über alle 2 598 960 Hände, Häufigkeiten gegen die bekannten Werte
> - Benchmarks beider Varianten, auch innerhalb von `calcWinProb`
> - Plausibilitätswerte von `calcWinProb` gegen bekannte Referenzwerte (z. B. A♠ A♥ heads-up ≈ 85 %)
> - API end-to-end mit echten Requests, Frontend mindestens per Syntaxprüfung
>
> Trage den Umsetzungsstatus je ID mit Datei und Tests in die README ein.

## Phase 5: Dokumentation schärfen

> Formuliere `README.md` und `CLAUDE.md` so, dass sie wie Anforderungen eines Entwicklerteams lesen: keine Bezüge
> auf die Herkunft der Anforderungen, stattdessen Begründungen für die Entscheidungen. Code-Kommentare und
> Testnamen entsprechend angleichen; die Anforderungs-IDs bleiben stabil.

> Beschreibe den Vergleich der beiden Bewertungsvarianten in einer eigenen Datei `VERGLEICH.md`: wie die
> Varianten funktionieren, wie verglichen wurde, Messwerte, Bewertung nach Korrektheit, Laufzeit, Speicher,
> Lesbarkeit, Erweiterbarkeit und Testbarkeit, Fazit. Verlinke sie aus der README. Leg die Prompts in `PROMPTS.md` ab.

## Phase 6: Release

> Führe den Feature-Branch in `main` zusammen und pushe.
