
# Prompts – Texas Hold'em

In dieser Datei werden die verwendeten Prompts zur Entwicklung und zum Vergleich der beiden Go-Implementierungen dokumentiert.

## Prompt 1 – Projektaufbau

Erstelle ein einfaches Backend für Texas Hold'em in Go.

Verwende einen klaren, strukturierten und verständlichen Code.

Trenne die Backend-Logik vom HTTP-Server.

## Prompt 2 – Variante 1

Implementiere die Funktion `calcMinPot` in Go ohne Verwendung eines zweidimensionalen Arrays.

Speichere alle Spieler in einem eindimensionalen Slice.

Ermittle den minimalen Einsatz aller aktiven Spieler.

Gefaltete Spieler sollen ignoriert werden.

Berücksichtige ungültige Eingabewerte.

## Prompt 3 – Variante 2

Implementiere die Funktion `calcMinPotMatrix` in Go unter Verwendung eines zweidimensionalen Slices.

Speichere die Spieler in Gruppen.

Verwende verschachtelte Schleifen, um den minimalen Einsatz aller aktiven Spieler zu ermitteln.

Berücksichtige leere Eingaben und negative Einsätze.

## Prompt 4 – Unit-Tests

Erstelle Unit-Tests für beide Implementierungen.

Teste folgende Fälle:

- Normale Spielereinsätze.
- Gefaltete Spieler.
- Leere Spielerliste.
- Negative Einsätze.
- Leere zweidimensionale Arrays.

## Prompt 5 – Performance-Vergleich

Erstelle Go-Benchmark-Tests für beide Implementierungen.

Vergleiche folgende Werte:

- Ausführungszeit (ns/op).
- Speicherverbrauch (B/op).
- Anzahl der Speicherallokationen (allocs/op).

Verwende in beiden Benchmarks dieselbe Anzahl von Spielern.

## Prompt 6 – Dokumentation

Erstelle eine README-Datei mit folgenden Inhalten:

- Projektstruktur.
- Beschreibung beider Implementierungen.
- API-Endpunkte.
- Unit-Tests.
- Benchmark-Ergebnisse.
- Vergleich und Fazit.
