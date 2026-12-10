
# Texas Hold'em – Backend in Go

## Projektbeschreibung

Dieses Projekt implementiert ein einfaches Backend für Texas Hold'em in Go.

Das Ziel des Projekts ist der Vergleich von zwei verschiedenen Datenstrukturen zur Speicherung und Verarbeitung von Spielereinsätzen.

Es werden zwei Varianten implementiert:

- Variante 1: Ohne zweidimensionales Array.
- Variante 2: Mit zweidimensionalem Array.

Beide Implementierungen berechnen den minimalen Einsatz aller aktiven Spieler.

## Projektstruktur

```text
texas-holdem/
├── main.go
├── poker.go
├── poker_test.go
├── go.mod
├── README.md
└── PROMPTS.md
```

## Verwendete Technologien

- Go 1.27.3
- HTTP-Server
- JSON
- Unit-Tests
- Benchmark-Tests

## Implementierungen

### Variante 1 – Ohne zweidimensionales Array

Die Spieler werden in einem eindimensionalen Slice gespeichert:

```go
[]Player
```

Die Funktion `calcMinPot` durchläuft alle Spieler und ermittelt den minimalen Einsatz der aktiven Spieler.

### Variante 2 – Mit zweidimensionalem Array

Die Spieler werden in einem zweidimensionalen Slice gespeichert:

```go
[][]Player
```

Die Funktion `calcMinPotMatrix` verwendet verschachtelte Schleifen, um die Spielergruppen zu verarbeiten und den minimalen Einsatz zu ermitteln.

## API-Endpunkte

### Health Check

GET `/health`

Überprüft, ob der Backend-Server läuft.

### Minimalen Einsatz berechnen

POST `/api/min-pot`

Beispiel für eine Anfrage:

```json
{
  "players": [
    {"Name": "Player 1", "Bet": 100},
    {"Name": "Player 2", "Bet": 50},
    {"Name": "Player 3", "Bet": 200}
  ]
}
```

Erwartete Antwort:

```json
{
  "minPot": 50
}
```

## Projekt starten

Backend starten:

```bash
go run .
```

Der Server läuft anschließend unter:

```text
http://localhost:8080
```

## Tests ausführen

```bash
go test -v
```

## Benchmark

Die Performance beider Implementierungen kann mit folgendem Befehl verglichen werden:

```bash
go test -bench=. -benchmem
```

### Benchmark-Ergebnisse

Testumgebung:
- Prozessor: Apple M2 Pro
- Architektur: ARM64
- Betriebssystem: macOS

| Messwert | Variante 1 (1D) | Variante 2 (2D) |
|---|---:|---:|
| Ausführungszeit | 5.867 ns/op | 8.779 ns/op |
| Speicherverbrauch | 0 B/op | 0 B/op |
| Speicherallokationen | 0 | 0 |

## Vergleich der beiden Varianten

### Ausführungszeit

Die eindimensionale Implementierung war im durchgeführten Benchmark schneller.

Die zweidimensionale Implementierung benötigte mehr Zeit, da verschachtelte Schleifen verwendet werden.

### Speicherverbrauch

Beide Implementierungen verursachten während der Messung keine zusätzlichen Heap-Allokationen.

### Lesbarkeit und Datenstruktur

Die eindimensionale Implementierung ist einfacher, wenn alle Spieler in einer einzigen Liste gespeichert werden.

Die zweidimensionale Implementierung ermöglicht eine Gruppierung der Spielerdaten.

## Fazit

Im durchgeführten Benchmark zeigte die eindimensionale Implementierung eine bessere Performance.

Die zweidimensionale Implementierung bietet dagegen Vorteile, wenn die Spielerdaten logisch in Gruppen organisiert werden sollen.

Die Ergebnisse gelten nur für die getestete Datenmenge und die verwendete Testumgebung.

## Autor

Texas Hold'em – Backend in Go
