# Texas Hold'em – Gewinnwahrscheinlichkeit

Eine App, die bei Texas Hold'em die **Gewinnwahrscheinlichkeit (Equity)** berechnet.
Sie ist in ein **Backend (Go, objektorientiert)** und ein **Frontend (Dart/Flutter)** aufgeteilt.
Bisher ist **nur das Backend** umgesetzt, und zwar in zwei Varianten, die sich in der
**Bewertung einer Hand** unterscheiden.

```
┌───────────────────────┐   HTTP/JSON    ┌──────────────────────────────────────┐
│  Flutter-Frontend     │ ─────────────► │  Go-Backend                          │
│  (noch geplant)       │ ◄───────────── │  api ──► equity ──► poker            │
└───────────────────────┘                └──────────────────────────────────────┘
```

## Inhalt des Ordners

| Pfad | Inhalt |
|---|---|
| [`version1/`](version1) | Backend mit **Bitmasken-Evaluator** (ein Bit pro Rang, Handwert als `uint32`) |
| [`version2/`](version2) | Backend nach den Folien: **2D-Array `cardsCalculator[5][14]`**, `HandVal`, Norvig-Tupel, `calcWinProb` |
| [`comparison.md`](comparison.md) | Vergleich beider Varianten: Gemeinsamkeiten, Unterschiede, Vor- und Nachteile, Laufzeiten |
| [`texas_holdem_hand_evaluation.pdf`](texas_holdem_hand_evaluation.pdf) | Folien zur Handbewertung (Grundlage von version2) |
| [`prompts.md`](prompts.md) | Aufgabenstellungen |

Jede Version enthält:

| Datei | Inhalt |
|---|---|
| `PLAN.md` | Planung: Anforderungen, Architektur, API-Vertrag, Tests, Plan für das Flutter-Frontend |
| `backend/README.md` | Starten, Testen, Beispielanfragen |
| `backend/cmd/server` | Einstiegspunkt des HTTP-Servers |
| `backend/internal/poker` | Domänenmodell: Karten, Deck, Handbewertung |
| `backend/internal/equity` | Equity-Berechnung: exakt, Monte Carlo, Auto |
| `backend/internal/api` | REST-API (JSON) |
| `backend/internal/Tests` | ausführliche Black-Box-Tests |

## Die beiden Versionen im Überblick

| | version1 | version2 |
|---|---|---|
| Bewertung einer Hand | Bitmasken (`counts`, `suitMasks`, `rankMask`) | 2D-Array wie in den Folien (Zeilen = Farben, Spalten = Ränge, plus Summen) |
| Ergebnis | eine Zahl, z. B. `0x6DA000` | Norvig-Tupel, z. B. `<6, 13, 10>` |
| Kategorien | `HandCategory` (9) | `HandVal` (10 + `NotValid`, inkl. Royal Flush) |
| Objekt „Hand“ | – | `Hand` mit `HandVal()` (lazy, wie `getHandVal()` der Folien) |
| Bewertung von 7 Karten | ≈ 64 ns | ≈ 155 ns |
| Zusätzlich | – | `calcWinProb(playerCards, talon, nrOfPlayers)` für das Frontend |
| Tests | `poker` in `internal/Tests`, `equity`/`api` in ihren Paketen | **alle** Tests in `internal/Tests`, inkl. aller 133.784.560 Hände mit 7 Karten gegen Folie 4 |

Beide Versionen liefern für jede Hand dieselbe Bewertung. Ausführlich verglichen werden sie in [`comparison.md`](comparison.md).

## Voraussetzungen

- Go **1.22** oder neuer (entwickelt mit Go 1.27.3)
- keine externen Abhängigkeiten, nur die Standardbibliothek

## Schnellstart

Server starten (Beispiel version2; für version1 entsprechend `version1\backend`):

```powershell
cd version2\backend
```

```powershell
go run ./cmd/server -addr :8080
```

Tests ausführen:

```powershell
go test ./...
```

```powershell
go test -short ./...
```

`-short` überspringt die langsamen Vollständigkeitstests (alle 2,6 Mio. Hände mit 5 Karten bzw. 133 Mio. mit 7 Karten).

## REST-API

| Methode | Pfad | Zweck | v1 | v2 |
|---|---|---|:-:|:-:|
| GET  | `/api/v1/health`   | Lebenszeichen | ✓ | ✓ |
| POST | `/api/v1/equity`   | Win/Tie/Lose/Equity aller Spieler (bekannte oder unbekannte Hände, Board, tote Karten) | ✓ | ✓ |
| POST | `/api/v1/evaluate` | Bewertung von 5–7 Karten inkl. bester 5 Karten (v2 zusätzlich Tupel und 2D-Array) | ✓ | ✓ |
| POST | `/api/v1/winprob`  | `calcWinProb(playerCards, talon, nrOfPlayers)` → Wert zwischen 0 und 1 | – | ✓ |

Beispiel (version2):

```powershell
$body = '{"playerCards":["As","Ks"],"talon":["2c","7d","Js"],"nrOfPlayers":3}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/winprob -ContentType 'application/json' -Body $body
```

```json
{ "winProbability": 0.378, "win": 0.372, "tie": 0.011, "method": "montecarlo", "samples": 200000, "durationMs": 43 }
```

**Kartenschreibweise:** Rang `2`–`9`, `T` oder `10`, `J`, `Q`, `K`, `A`, dazu die Farbe
`c` (Kreuz), `d` (Karo), `h` (Herz), `s` (Pik), z. B. `As`, `Td`, `10h`. Groß- und Kleinschreibung ist egal.

## Wie gerechnet wird

1. **Handbewertung (`poker`):** Aus 5–7 Karten wird die beste 5-Karten-Hand bestimmt, ohne die
   21 Kombinationen durchzuprobieren. Gezählt wird, wie oft jeder Rang und jede Farbe vorkommt,
   und daraus wird die Kategorie abgelesen.
2. **Equity (`equity`):** Alle fehlenden Karten (Board und unbekannte Gegner) werden
   - **exakt** aufgezählt, wenn es höchstens 2 Mio. Möglichkeiten gibt, oder sonst
   - per **Monte Carlo** mit 200.000 Zufallsdurchläufen auf allen CPU-Kernen simuliert.

   Ein geteilter Pot zählt anteilig.
3. **API (`api`):** JSON rein, JSON raus, mit CORS für Flutter Web und einem Timeout pro Anfrage.

## Stand

- ✅ Backend version1 (Bitmasken) mit Tests
- ✅ Backend version2 (2D-Array nach den Folien) mit Tests und `calcWinProb`
- ✅ Vergleich der beiden Varianten
- ⏳ Flutter-Frontend (Plan in `PLAN.md` der jeweiligen Version)
