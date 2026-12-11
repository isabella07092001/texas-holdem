# Texas Hold'em Equity – Backend (Go), Version 2

Version 2 bewertet Hände wie in den Folien *texas_holdem_hand_evaluation.pdf*:
mit dem zweidimensionalen Array `cardsCalculator[5][14]` (Zeilen = Farben + Summe,
Spalten = Ränge + Summe), dem Aufzähltyp `HandVal` und dem Norvig-Tupel.
Planung, Abweichungen von den Folien und API-Vertrag stehen in [`../PLAN.md`](../PLAN.md).

## Starten

```powershell
go run ./cmd/server -addr :8080
```

Optionen: `-addr` (Standard `:8080` bzw. Umgebungsvariable `PORT`), `-timeout` (max. Rechenzeit pro Anfrage, Standard `15s`).

## Testen

Alle Tests liegen in `internal/Tests` (Black-Box-Tests für poker, equity und api).

```powershell
go test ./internal/Tests/                        # alles, inkl. aller 133.784.560 Hände mit 7 Karten (Folie 4)
go test -short ./internal/Tests/                 # ohne die langsamen Vollständigkeitstests
go test -v -run Calculator ./internal/Tests/     # nur die Tests zum 2D-Array
go test -bench . -run XXX ./internal/Tests/      # Benchmarks
```

## Beispielanfragen (PowerShell)

```powershell
$body = '{"cards":["Kc","Kh","Ks","10c","Ts"]}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/evaluate -ContentType 'application/json' -Body $body
```

```powershell
$body = '{"players":[{"cards":["As","Ks"]},{"cards":["Qh","Qd"]},{"cards":[]}],"board":["2c","7d","Js"]}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/equity -ContentType 'application/json' -Body $body
```

## Endpunkte

| Methode | Pfad               | Zweck                                                              |
|---------|--------------------|--------------------------------------------------------------------|
| GET     | `/api/v1/health`   | Lebenszeichen                                                      |
| POST    | `/api/v1/equity`   | Win/Tie/Lose/Equity + Verteilung der HandVals je Spieler           |
| POST    | `/api/v1/evaluate` | `handVal`, Norvig-`tuple`, `bestFive` und das 2D-Array `cardsCalculator` |
| POST    | `/api/v1/winprob`  | **`calcWinProb(playerCards, talon, nrOfPlayers)`** → `winProbability` zwischen 0 und 1 |

## Gewinnwahrscheinlichkeit für das Frontend (PowerShell)

```powershell
$body = '{"playerCards":["As","Ks"],"talon":["2c","7d","Js"],"nrOfPlayers":3}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/winprob -ContentType 'application/json' -Body $body
```
