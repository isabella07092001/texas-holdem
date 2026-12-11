# Texas Hold'em Equity – Backend (Go)

Architektur, Algorithmen und API-Vertrag stehen in [`../PLAN.md`](../PLAN.md).

## Starten

```powershell
go run ./cmd/server -addr :8080
```

Optionen: `-addr` (Standard `:8080` bzw. Umgebungsvariable `PORT`), `-timeout` (max. Rechenzeit pro Anfrage, Standard `15s`).

## Testen

```powershell
go test ./...
go test -short ./...                      # ohne die langsamen Vollständigkeitstests
go test -bench . -run XXX ./internal/...  # Benchmarks
```

## Beispielanfrage (PowerShell)

```powershell
$body = '{"players":[{"cards":["As","Ks"]},{"cards":["Qh","Qd"]},{"cards":[]}],"board":["2c","7d","Js"]}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/equity -ContentType 'application/json' -Body $body
```

## Endpunkte

| Methode | Pfad               | Zweck                                         |
|---------|--------------------|-----------------------------------------------|
| GET     | `/api/v1/health`   | Lebenszeichen                                  |
| POST    | `/api/v1/equity`   | Win/Tie/Lose/Equity + Handverteilung je Spieler |
| POST    | `/api/v1/evaluate` | Bewertung von 5–7 Karten inkl. bester 5 Karten  |
