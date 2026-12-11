# Texas Hold'em Equity Calculator – Version 2 – Entwicklungsplan

Version 2 baut auf den Folien **„Bewertung einer Hand nach Texas Hold'em Regeln“**
(`../texas_holdem_hand_evaluation.pdf`) auf. Der wesentliche Unterschied zu Version 1:
Eine Hand wird mit dem **zweidimensionalen Array `cardsCalculator[5][14]`** aus den
Folien bewertet (statt mit Bitmasken), und die Klassen `Hand`, `Card` und der
Aufzähltyp `HandVal` folgen dem Modell der Folien.

## 1. Ziel

Eine App, die für eine Texas-Hold'em-Situation (Hole Cards der Spieler, bekannte
Boardkarten, ggf. tote Karten) die **Gewinn-, Split- und Verlustwahrscheinlichkeit**
(Equity) jedes Spielers berechnet.

* **Backend:** Go, objektorientiert (Typen mit Methoden, Kapselung, Interfaces,
  Strategy-Pattern), JSON-REST-API.
* **Frontend:** Dart/Flutter, spricht nur über die REST-API mit dem Backend.
  *(Wird später umgesetzt.)*

```
┌───────────────────────┐   HTTP/JSON    ┌──────────────────────────────────────┐
│  Flutter-Frontend     │ ─────────────► │  Go-Backend                          │
│  - Kartenauswahl      │                │  api  ──► equity ──► poker           │
│  - Ergebnisanzeige    │ ◄───────────── │  (HTTP)  (Rechner)   (Hand, 2D-Array)│
└───────────────────────┘                └──────────────────────────────────────┘
```

## 2. Fachliche Anforderungen

| Nr. | Anforderung |
|-----|-------------|
| F1  | 2–10 Spieler; je Spieler 2 bekannte Hole Cards **oder** unbekannte Hand |
| F2  | Board mit 0–5 bekannten Karten |
| F3  | Optionale tote Karten |
| F4  | Ergebnis je Spieler: Win %, Tie %, Lose %, Equity % |
| F5  | Verteilung der erreichten Hand (`HandVal`) je Spieler, inkl. Royal Flush |
| F6  | Exakte Berechnung, wenn machbar, sonst Monte-Carlo-Simulation |
| F7  | Validierung mit verständlichen Fehlermeldungen |
| F8  | Bewertung einer einzelnen Hand (5–7 Karten): `HandVal`, Norvig-Tupel, beste 5 Karten **und das 2D-Array** (zur Anzeige im Frontend, z. B. als Lernhilfe) |

## 3. Umsetzung der Folien

### 3.1 Datenmodell (Folien 5–7)

| Folie | Go-Umsetzung |
|---|---|
| `enum Suit` (CLUB, DIAMOND, HEART, SPADE) | `type Suit uint8` mit `Club`, `Diamond`, `Heart`, `Spade` |
| Ranks 2–14 (Norvig, Folie 2) | `type Rank uint8` mit `Two` (2) … `Ace` (14) |
| `class Card { suit, rank, display() }` | `type Card struct{ suit; rank }` mit `Display()` → `"A♠"` |
| `enum HandVal { HIGHCARD … ROYALFLUSH, NOTVALID }` | `type HandVal uint8` mit `HighCard` … `RoyalFlush`, `NotValid` |
| `class Hand { cards; handVal = NOTVALID; getHandVal() }` | `type Hand struct` mit `cards`, `handVal` (startet mit `NotValid`), `HandVal()` berechnet beim ersten Aufruf |
| Norvig-Tupel `<7, 14, 12>` (Folie 3) | `type HandValue struct{ handVal; ranks [5]Rank }`, `Tuple()` → `[7 14 12]`, `Compare()` vergleicht lexikografisch |

### 3.2 Das zweidimensionale Array (Folien 8–11)

```
             2   3   4   5   6   7   8   9  10   J   Q   K   A │  Σ
   C [0]   [0,0] …                                     [0,12] │ [0,13]  ← Karten je Farbe
   D [1]                                                      │ [1,13]
   H [2]                                                      │ [2,13]
   S [3]                                                      │ [3,13]
   ───────────────────────────────────────────────────────────┼───────
   Σ [4]   [4,0] …                                     [4,12] │ [4,13]  ← Gesamtzahl
           ↑ Karten je Rang
```

`type CardsCalculator [5][14]int` – Zeile = Farbe, Spalte = Rang − 2.
Zeile 4 enthält die **Spaltensummen** (wie oft jeder Rang vorkommt),
Spalte 13 die **Zeilensummen** (wie viele Karten jeder Farbe).

Bewertungsmethoden wie auf den Folien:

* `isPoker()` – eine Spaltensumme `[4][col] == 4` (Folie 14)
* `isFlush()` – eine Zeilensumme `[row][13] >= 5` (Folie 16)
* `isStraight()` – Zeile 4 als Ziffernfolge, das Ass zusätzlich vorne, Suche nach `"11111"` (Folie 18)
* `isStraightFlush()` / `isRoyalFlush()` – dieselbe Suche in der Zeile der Flush-Farbe (Folie 19)
* Full House, Drilling, Paare – Spaltensummen 3 und 2 (Folien 11–12)

### 3.3 Anpassungen für 7 Karten

Die Methoden auf den Folien gehen von **5 Karten** aus. Bei Texas Hold'em bewertet man
**7 Karten** (2 eigene + 5 Board). Zwei Prüfungen werden deshalb verallgemeinert:

| Folie | Problem bei 7 Karten | Version 2 |
|---|---|---|
| `isFlush`: `[row][13] == 5` | 6 oder 7 Karten einer Farbe wären kein Flush | `>= 5` |
| `isStraight`: Spaltensummen als Text, `contains("11111")` | Straße mit Paar darin ergibt z. B. `"12111"` | Ziffer `1`, wenn der Rang **vorkommt** (Summe > 0), sonst `0`; die **letzte** Fundstelle ist die höchste Straße |

Für 5 Karten ergeben beide Varianten dasselbe Ergebnis.

Kleine Fehler auf den Folien (nicht übernommen): Folie 10 nennt in Zeile Σ die Zelle
unter J `[4, 0]` statt `[4, 9]`; Folie 19 zeigt bei S eine Zeilensumme 5, obwohl alle
Karten Kreuz sind; die Folien verwenden die Namen `handCalculator` und `cardsCalculator`
für dasselbe Array.

## 4. Backend (Go) – Architektur

```
backend/
├── cmd/server/main.go          Einstiegspunkt, Konfiguration, Graceful Shutdown
└── internal/
    ├── poker/                  Domänenmodell
    │   ├── card.go             Suit, Rank, Card (Parsen, Display, JSON)
    │   ├── cardset.go          CardSet (Menge von Karten, Duplikatprüfung)
    │   ├── deck.go             Deck
    │   ├── handval.go          HandVal (Aufzähltyp der Folien)
    │   ├── handvalue.go        HandValue (Norvig-Tupel, vergleichbar)
    │   ├── calculator.go       CardsCalculator – das 2D-Array [5][14]
    │   ├── hand.go             Hand – Bewertung mit isPoker, isFlush, isStraight …
    │   └── evaluator.go        HandEvaluator-Interface + Evaluator (nutzt Hand)
    ├── equity/                 Equity-Berechnung (exakt, Monte Carlo, Auto)
    │   └── winprob.go          WinProbCalculator – calcWinProb(playerCards, talon, nrOfPlayers)
    ├── api/                    REST-API (winprob.go: Endpunkt für calcWinProb)
    └── Tests/                  ausführliche Black-Box-Tests aller Pakete
```

OOP-Prinzipien: **Kapselung** (private Felder, Konstruktoren mit Prüfung),
**Polymorphie** (`HandEvaluator`, `Calculator`), **Strategy** (exakt / Monte Carlo / auto),
**Komposition** (`AutoCalculator`), **Dependency Injection** (`api.Server`).

## 5. REST-API

Kartenschreibweise: `As`, `Td`, `10h`, `kc` (Rang 2–9, T/10, J, Q, K, A + Farbe c, d, h, s).

| Methode | Pfad | Zweck |
|---|---|---|
| GET  | `/api/v1/health`   | Lebenszeichen |
| POST | `/api/v1/equity`   | Equity aller Spieler |
| POST | `/api/v1/evaluate` | Bewertung einer Hand inkl. 2D-Array |
| POST | `/api/v1/winprob`  | **`calcWinProb(playerCards, talon, nrOfPlayers)`** – Gewinnwahrscheinlichkeit 0 … 1 |

### 5.1 Schnittstelle für das Frontend: `calcWinProb`

`POST /api/v1/winprob`
```json
{ "playerCards": ["As","Ks"], "talon": ["2c","7d","Js"], "nrOfPlayers": 3 }
```
Antwort:
```json
{ "winProbability": 0.378, "win": 0.372, "tie": 0.011,
  "method": "montecarlo", "samples": 200000, "durationMs": 43 }
```

* `playerCards`: genau 2 eigene Karten. `talon`: 0 (Pre-Flop), 3 (Flop), 4 (Turn) oder 5 (River)
  offene Karten. `nrOfPlayers`: 2–10, **einschließlich** des eigenen Spielers. Die Karten der
  Gegner sind unbekannt.
* `winProbability` ∈ [0, 1] ist die **Equity**: Ein Split-Pot zählt anteilig (½ bei zwei Spielern
  usw.). Damit ergibt sich bei n gleich starken Händen genau 1/n.
* Gerechnet wird mit dem Auto-Verfahren: exakt bis 2 Mio. Möglichkeiten, sonst Monte Carlo
  mit 200.000 Durchläufen (Abweichung etwa ±0,2 Prozentpunkte).
* Fehlerhafte Eingaben → HTTP 400 mit `{"error": "…"}`.

In Go: `equity.NewWinProbCalculator(engine).CalcWinProb(ctx, playerCards, talon, nrOfPlayers)`
liefert `(float64, error)`. `CalcWinProbDetailed` liefert zusätzlich `Win`, `Tie`, `Method`, `Samples`.

`POST /api/v1/equity`
```json
{ "players": [ {"cards": ["As","Ks"]}, {"cards": ["Qh","Qd"]}, {"cards": []} ],
  "board": ["2c","7d","Js"], "dead": [], "method": "auto", "iterations": 200000 }
```
Antwort je Spieler: `win`, `tie`, `lose`, `equity`, `handDistribution` (Schlüssel sind die
`HandVal`-Namen, z. B. `"Royal Flush"`, `"Poker"`), dazu `method`, `samples`, `durationMs`.

`POST /api/v1/evaluate` – `{"cards": ["As","Ah","Ad","Ac","Qh"]}` →
```json
{ "handVal": "Poker", "tuple": [7, 14, 12],
  "bestFive": ["As","Ah","Ad","Ac","Qh"],
  "cardsCalculator": [[0,…,1,1], [0,…,1,1], [0,…,1,0,1,2], [0,…,1,1], [0,…,1,0,4,5]] }
```

## 6. Tests (`internal/Tests`)

* Karten, Deck, CardSet, `HandVal`, `HandValue`
* **2D-Array**: Zellen, Zeilen- und Spaltensummen für die Beispielhände der Folien
* jede `HandVal`-Kategorie, Kicker, Sonderfälle (Wheel, 7-Karten-Fälle)
* Gegenprobe gegen Ausprobieren aller 5-Karten-Kombinationen
* alle 2.598.960 5-Karten-Hände (bekannte Häufigkeiten, 7.462 verschiedene Werte)
* **alle 133.784.560 7-Karten-Hände gegen die Tabelle auf Folie 4**
* Equity (bekannte Werte, exakt vs. Monte Carlo) und REST-API
* `calcWinProb`: sichere Siege (1), Split (1/n), AA heads-up ≈ 0,852, sinkt mit mehr Spielern,
  Übereinstimmung mit dem Equity-Rechner, ungültige Eingaben, Endpunkt `/api/v1/winprob`

## 7. Frontend (Flutter) – Plan für später

* `EquityRepository` (HTTP), Modelle `PlayingCard`, `PlayerHand`, `EquityResult`, `HandEvaluation`
* Screens: Tisch mit Board- und Spieler-Slots, Kartenwähler (4 × 13 Raster wie das 2D-Array),
  Ergebnis mit Balken je Spieler, **Ansicht des `cardsCalculator`-Arrays** für eine Hand
* Zustand mit Provider/Riverpod, Widget- und Unit-Tests

## 8. Meilensteine

1. ✅ Domänenmodell nach den Folien + 2D-Array-Bewertung
2. ✅ Equity-Rechner und REST-API
3. ✅ Ausführliche Tests in `internal/Tests`
4. ⏳ Flutter-Frontend
