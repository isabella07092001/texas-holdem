# Texas Hold'em Equity Calculator – Entwicklungsplan

## 1. Ziel

Eine App, die für eine Texas-Hold'em-Situation (Hole Cards der Spieler, bekannte
Boardkarten, ggf. tote Karten) die **Gewinn-, Split- und Verlustwahrscheinlichkeit**
(Equity) jedes Spielers berechnet.

* **Backend:** Go, objektorientiert (Typen mit Methoden, Interfaces, Kapselung,
  Strategy-Pattern für die Rechenverfahren), stellt eine JSON-REST-API bereit.
* **Frontend:** Dart/Flutter (Mobile, Desktop, Web), spricht ausschließlich über die
  REST-API mit dem Backend. *(Wird in einem späteren Schritt umgesetzt.)*

```
┌───────────────────────┐   HTTP/JSON    ┌──────────────────────────────────────┐
│  Flutter-Frontend     │ ─────────────► │  Go-Backend                          │
│  - Kartenauswahl      │                │  api  ──► equity ──► poker           │
│  - Ergebnisanzeige    │ ◄───────────── │  (HTTP)  (Rechner)   (Domänenmodell) │
└───────────────────────┘                └──────────────────────────────────────┘
```

## 2. Fachliche Anforderungen

| Nr. | Anforderung |
|-----|-------------|
| F1  | 2–10 Spieler; je Spieler 2 bekannte Hole Cards **oder** unbekannte (zufällige) Hand |
| F2  | Board mit 0–5 bekannten Karten (Preflop, Flop, Turn, River) |
| F3  | Optionale tote Karten (bereits abgeworfen / gesehen) |
| F4  | Ergebnis je Spieler: Win %, Tie %, Lose %, Equity % (Split-Anteile anteilig) |
| F5  | Verteilung der erreichten Handkategorie je Spieler (z. B. 23 % Flush) |
| F6  | Exakte Berechnung, wenn die Zahl der Möglichkeiten klein genug ist, sonst Monte-Carlo-Simulation |
| F7  | Validierung: doppelte Karten, ungültige Kartenbezeichnung, zu viele Karten → verständliche Fehlermeldung |
| F8  | Bewertung einer einzelnen Hand (5–7 Karten) inkl. bester 5-Karten-Kombination |

Nicht-funktional: Antwortzeit typischerweise < 1 s, Berechnung abbrechbar (Timeout),
gute Testabdeckung des Hand-Evaluators.

## 3. Backend (Go) – Architektur

```
backend/
├── cmd/server/main.go          Einstiegspunkt, Konfiguration, Graceful Shutdown
└── internal/
    ├── poker/                  Domänenmodell (keine Abhängigkeiten)
    │   ├── card.go             Rank, Suit, Card (Parsen, JSON)
    │   ├── cardset.go          CardSet (Bitmenge über 52 Karten)
    │   ├── deck.go             Deck (Erzeugen, Entfernen, Mischen)
    │   ├── hand.go             HandCategory, HandValue (vergleichbarer Handwert)
    │   └── evaluator.go        HandEvaluator-Interface + Evaluator (5–7 Karten)
    ├── equity/                 Anwendungslogik
    │   ├── scenario.go         Scenario (validierte Spielsituation), Player
    │   ├── result.go           Result / PlayerResult, interner tally (Zähler)
    │   ├── calculator.go       Calculator-Interface (Strategy)
    │   ├── exact.go            ExactCalculator (vollständige Enumeration)
    │   ├── montecarlo.go       MonteCarloCalculator (parallel, Goroutinen)
    │   └── auto.go             AutoCalculator (wählt Strategie anhand Aufwand)
    ├── api/                    HTTP-Schicht
    │   ├── dto.go              Request-/Response-Objekte
    │   ├── server.go           Server (Routing, Handler)
    │   └── middleware.go       CORS, Logging, Recovery
    └── Tests/                  Black-Box-Tests für poker (nur öffentliche API)
        ├── helpers_test.go     Hilfsfunktionen (Zufallshände, Kombinationen, …)
        ├── card_test.go        Suit, Rank, Card, Parsen, Index, JSON
        ├── cardset_test.go     CardSet
        ├── deck_test.go        Deck (Erzeugen, Entfernen, Mischen, Ziehen)
        ├── hand_test.go        HandCategory, HandValue (inkl. Bit-Aufbau)
        └── evaluator_test.go   Kategorien, Vergleiche, BestHand, Vollständigkeit
```

Die Tests für `equity` und `api` liegen weiterhin direkt in ihren Paketen
(`equity_test.go`, `server_test.go`).

### Objektorientierte Umsetzung in Go

* **Kapselung:** Felder sind unexportiert (`Card{rank, suit}`, `Scenario{...}`), Zugriff nur
  über Methoden; Objekte werden über Konstruktoren (`NewScenario`, `ParseCard`, …) erzeugt,
  die Invarianten prüfen.
* **Abstraktion / Polymorphie:** `poker.HandEvaluator` und `equity.Calculator` sind Interfaces.
  `ExactCalculator`, `MonteCarloCalculator` und `AutoCalculator` sind austauschbare
  Strategien (Strategy-Pattern); der `AutoCalculator` delegiert an die beiden anderen
  (Komposition statt Vererbung).
* **Dependency Injection:** Der `api.Server` bekommt seinen `Calculator` und `HandEvaluator`
  von außen – im Test kann man Stubs einsetzen.

### Algorithmen

* **Hand-Evaluator:** Bitmasken je Farbe und Rang; erkennt in einem Durchlauf die beste
  5-Karten-Hand aus 5–7 Karten. Ergebnis ist ein `HandValue` (uint32):
  `Kategorie << 20 | 5 × 4 Bit Ränge` → zwei Hände lassen sich per `<` vergleichen.
* **Exakte Berechnung:** Enumeriert alle Kombinationen aus fehlenden Boardkarten und Händen
  unbekannter Spieler. Beispiel: Heads-up Preflop mit bekannten Händen = C(48,5) = 1 712 304 Boards.
* **Monte Carlo:** Zieht zufällige Vervollständigungen (partieller Fisher-Yates-Shuffle), verteilt
  auf alle CPU-Kerne, Ergebnisse werden zusammengeführt. Standard: 200 000 Durchläufe
  (Fehler der Equity ≈ ±0,2 %-Punkte).
* **Auto:** exakt, wenn ≤ 2 000 000 Möglichkeiten, sonst Monte Carlo.

### REST-API (Vertrag für das Frontend)

Kartenschreibweise: Rang `2–9, T (oder 10), J, Q, K, A` + Farbe `c, d, h, s`, z. B. `As`, `Td`, `10h`.

`GET /api/v1/health` → `{"status":"ok"}`

`POST /api/v1/equity`
```json
{
  "players": [ {"cards": ["As", "Ks"]}, {"cards": ["Qh", "Qd"]}, {"cards": []} ],
  "board":   ["2c", "7d", "Js"],
  "dead":    [],
  "method":  "auto",          // "auto" | "exact" | "montecarlo" (optional)
  "iterations": 200000        // nur Monte Carlo (optional)
}
```
Antwort:
```json
{
  "method": "exact",
  "samples": 893970,
  "durationMs": 210,
  "players": [
    { "cards": ["As","Ks"], "win": 0.260, "tie": 0.002, "lose": 0.738, "equity": 0.261,
      "handDistribution": { "High Card": 0.36, "One Pair": 0.48, "...": 0.0 } }
  ]
}
```
Fehler: HTTP 400 `{"error": "duplicate card: As"}`.

`POST /api/v1/evaluate` – `{"cards": ["As","Ks","Qs","Js","Ts","2d","3c"]}` →
`{"category": "Straight Flush", "value": 8388608, "bestFive": ["As","Ks","Qs","Js","Ts"]}`

## 4. Frontend (Flutter) – Plan für später

* **Architektur:** Feature-orientiert, `Provider`/`Riverpod` für den Zustand,
  `http`-Client in einer `EquityRepository`-Klasse (kapselt die REST-API),
  Modellklassen (`PlayingCard`, `PlayerHand`, `EquityResult`) mit `fromJson`/`toJson`.
* **Screens / Widgets:**
  1. *Tisch-Ansicht:* Board-Slots (5), Spieler-Slots (2–10), Button „Spieler hinzufügen“.
  2. *Kartenwähler:* 4 × 13-Raster; bereits vergebene Karten ausgegraut (verhindert Duplikate).
  3. *Ergebnis:* je Spieler Balken für Win/Tie/Lose, Equity-Prozent, aufklappbare
     Handkategorie-Verteilung; Anzeige der Methode (exakt / Monte Carlo).
  4. *Einstellungen:* Backend-URL, Monte-Carlo-Iterationen.
* **Ablauf:** Bei jeder Kartenänderung (debounced) `POST /api/v1/equity` → Ergebnis anzeigen,
  Ladeindikator, Fehlermeldungen aus `error` als SnackBar.
* **Tests:** Unit-Tests für Modelle/Repository (Mock-HTTP), Widget-Tests für Kartenwähler.

## 5. Vorgehen / Meilensteine

1. ✅ Domänenmodell + Hand-Evaluator inkl. Tests
2. ✅ Equity-Rechner (exakt, Monte Carlo, Auto) inkl. Tests gegen bekannte Werte
3. ✅ REST-API + Server inkl. Handler-Tests
4. ⏳ Flutter-Frontend (Modelle, Repository, UI)
5. ⏳ Integration, ggf. Dockerfile für das Backend, Deployment
