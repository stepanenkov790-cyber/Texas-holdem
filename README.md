# Texas Hold'em – Backend in Go

## Varianten

- **Variante 1:** `calcWinProb` verwendet einen eindimensionalen Slice `[]Card`.
- **Variante 2:** `calcWinProbMatrix` organisiert das Kartendeck als zweidimensionale Matrix `[4][13]Card`.

Beide Funktionen berechnen die geschätzte Gewinnwahrscheinlichkeit des Spielers anhand einer Monte-Carlo-Simulation. Die Anzahl der Spieler umfasst den Hero-Spieler.

## Karte

`Rank` liegt zwischen 2 und 14 (Ass = 14). `Suit` ist `S`, `H`, `D` oder `C`.

## API

- `GET /health`
- `POST /api/win-prob`

Beispiel:

```json
{
  "playerCards": [
    {"rank": 14, "suit": "S"},
    {"rank": 14, "suit": "H"}
  ],
  "talon": [],
  "noOfPlayers": 3
}
```

Antwort:

```json
{"winProbability": 0.72}
```

Der Zahlenwert ist beispielhaft; das tatsächliche Ergebnis wird berechnet.

## Starten und testen

```bash
go run .
go test -v
go test -bench=. -benchmem
```

## Vergleich

Beide Varianten verwenden denselben Seed und dieselbe Anzahl von Simulationen. Dadurch sind die Ergebnisse direkt vergleichbar. Die 1D-Variante verwendet eine lineare Kartenliste. Die 2D-Variante organisiert Karten nach Farbe und Rang in einer Matrix. Die Benchmark-Werte sind abhängig von Hardware und Go-Version und müssen auf dem Zielgerät gemessen werden.
