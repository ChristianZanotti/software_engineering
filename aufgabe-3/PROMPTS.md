# Prompts

## Repository vorbereiten

> Das Repository enthält bereits ein abgeschlossenes Projekt. Verschiebe es in einen Unterordner (`aufgabe-1/`),
> ohne die Git-Historie zu verlieren, und stelle sicher, dass dessen Tests danach weiterhin laufen.
> Das neue Projekt bekommt einen eigenen Ordner. Wenn etwas unklar ist, frag nach, bevor du etwas änderst.

## Spezifikation erstellen

**Eingaben:** Transkript der Anforderungsskizze und ein Fachkonzept zur
Handbewertung (Aufzähltyp `HandVal`, Zähltabelle `cardsCalculator[5][14]`, Prüfmethoden `isPoker`, `isFlush`,
`isStraight`, Beispielhände).

> Erstelle daraus eine `README.md` als Spezifikation: Glossar, Anforderungen mit IDs (`H1` …) und prüfbaren
> Akzeptanzkriterien, Schnellstart, Abschnitt „Umsetzungsstatus“. Erstelle eine `CLAUDE.md` mit Stack,
> Ordnerstruktur, Konventionen und dem SDD-Workflow.
>
> Noch nichts implementieren. Liste alle Annahmen und offenen Punkte am Ende der Spezifikation auf.

## Offene Punkte klären

> Antworten auf die offenen Punkte, bitte in die Spezifikation übernehmen:
> 1. **„Vergleich“:** beides: Hand gegen Hand (inkl. Kicker, beste 5 aus 7 Karten) **und** die beiden
>    Bewertungsvarianten gegeneinander.
> 2. **Unentschieden** in `calcWinProb`: Ein Split mit k Spielern zählt als 1/k Sieg.
> 3. **Frontend:** klein, eigener Ordner, spricht nur über die HTTP-API mit dem Backend.
> 4. **Gewichtung:** Die Bewertungsvarianten mit Vergleich machen 3 von 5 Teilen aus, `calcWinProb` 2 von 5;
>    die Variante mit 2-dim. Array folgt dem Fachkonzept.
>
> Schreib die Entscheidungen mit Begründung in einen Abschnitt „Entscheidungen“.

## Spezifikation freigeben und implementieren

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

## Verifizieren

> Prüfe die Umsetzung gegen die Spezifikation:
> - Vollvergleich: beide Bewertungsvarianten über alle 2 598 960 Hände, Häufigkeiten gegen die bekannten Werte
> - Benchmarks beider Varianten, auch innerhalb von `calcWinProb`
> - Plausibilitätswerte von `calcWinProb` gegen bekannte Referenzwerte 
> - API end-to-end mit echten Requests, Frontend mindestens per Syntaxprüfung
>
> Trage den Umsetzungsstatus je ID mit Datei und Tests in die README ein.

## Dokumentation

> Beschreibe den Vergleich der beiden Bewertungsvarianten in einer eigenen Datei `VERGLEICH.md`: wie die
> Varianten funktionieren, wie verglichen wurde, Messwerte, Bewertung nach Korrektheit, Laufzeit, Speicher,
> Lesbarkeit, Erweiterbarkeit und Testbarkeit, Fazit. Verlinke sie aus der README. 
> Leg die Prompts in `PROMPTS.md` ab.

## Release

> Merge den Feature-Branch in `main` zusammen und pushe.
