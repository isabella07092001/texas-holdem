# Vergleich: Bewertung einer Hand in version1 und version2

Beide Versionen beantworten dieselbe Frage: *Welche ist die beste 5-Karten-Hand, die sich
aus 5 bis 7 Karten bilden lässt, und wie stark ist sie im Vergleich zu anderen?*
Der Weg dorthin ist aber verschieden:

| | version1 | version2 |
|---|---|---|
| Idee | **Bitmasken**: ein Bit pro Rang | **2D-Array** `cardsCalculator[5][14]` aus den Folien |
| Dateien | `poker/evaluator.go`, `poker/hand.go` | `poker/calculator.go`, `poker/hand.go`, `poker/evaluator.go` |
| Ergebnis | `HandValue` = **eine Zahl** (`uint32`) | `HandValue` = **Norvig-Tupel** (`struct`) |
| Kategorien | `HandCategory`, 9 Werte (ohne Royal Flush) | `HandVal`, 10 Werte + `NotValid` (wie Folie 5) |
| Objekt „Hand“ | gibt es nicht, nur eine Funktion `Evaluate(cards)` | Klasse `Hand` mit `handVal`, `getHandVal()` (= `HandVal()`) |

---

## 1. Gemeinsamkeiten

1. **Gleicher Grundgedanke: zählen statt ausprobieren.**
   Keine der beiden Versionen probiert für die Bewertung die 21 Fünferkombinationen
   einer 7-Karten-Hand durch. Beide zählen in **einem** Durchlauf über die Karten,
   *wie oft jeder Rang* und *wie viele Karten jeder Farbe* vorkommen, und lesen die
   Kategorie daraus ab:

   | Frage | version1 | version2 |
   |---|---|---|
   | Wie oft kommt Rang r vor? | `counts[r]` | Spaltensumme `[4][r−2]` |
   | Wie viele Karten der Farbe s? | `OnesCount(suitMasks[s])` | Zeilensumme `[s][13]` |
   | Welche Ränge kommen überhaupt vor? | `rankMask` | Zeile 4, Einträge `> 0` |
   | Welche Ränge hat die Farbe s? | `suitMasks[s]` | Zeile `s` |

   Das 2D-Array aus version2 enthält also **dieselbe Information** wie
   `counts` + `suitMasks` + `rankMask` aus version1, nur anders aufgeschrieben.

2. **Gleiche Regeln für 7 Karten.**
   - Flush: *mindestens* 5 Karten einer Farbe (`>= 5`).
   - Straße: Es zählt nur, *ob* ein Rang vorkommt, nicht wie oft. Das Ass zählt zusätzlich als „1“ (Wheel A-2-3-4-5).
   - Full House: Drilling + (zweiter Drilling oder höchstes Paar), der höhere zählt.
   - Zwei Paare bei drei Paaren: Das dritte Paar kann Kicker sein.
   - Kicker: die höchsten übrigen Ränge, von A abwärts gesucht.

3. **Gleiche Rangfolge der Kategorien** (High Card … Straight Flush) und gleiche
   Kodierung der Ränge (2 … 14 nach Norvig, Ass = 14).

4. **Gleiche Schnittstelle nach außen.** Beide erfüllen
   `HandEvaluator { Evaluate(cards []Card) HandValue }`. Der Equity-Rechner
   (exakt, Monte Carlo, Auto) ist in beiden Versionen bis auf den Vergleich
   (`>` bzw. `Compare`) identisch.

5. **Gleiche Ergebnisse.** Beide bestehen dieselben Kontrollen: alle 2.598.960
   5-Karten-Hände mit den bekannten Häufigkeiten und 7.462 verschiedenen Werten.
   version2 prüft zusätzlich alle 133.784.560 7-Karten-Hände gegen Folie 4.
   Die Equity für AsKs vs. QhQd vs. ? auf 2c 7d Js ist in beiden Versionen 0,261.

6. **Keine Speicheranforderung pro Bewertung** (0 Allokationen): In beiden Versionen
   liegt alles auf dem Stack (Arrays fester Größe).

---

## 2. Unterschiede

### 2.1 Datenstruktur

**version1: Bitmasken**

```go
var counts    [15]uint8      // counts[r] = Anzahl Karten mit Rang r
var suitMasks [4]uint16      // Bit r gesetzt ⇔ Farbe s hat Rang r
var rankMask  uint16         // Bit r gesetzt ⇔ Rang r kommt vor
```

Beispiel K♣ K♥ K♠ 10♣ 10♠: `rankMask = 0010 0100 0000 0000` (Bits 10 und 13).

**version2: zweidimensionales Array (Folien 8–11)**

```
     2  3  4  5  6  7  8  9 10  J  Q  K  A |  Σ
C    0  0  0  0  0  0  0  0  1  0  0  1  0 |  2
D    0  0  0  0  0  0  0  0  0  0  0  0  0 |  0
H    0  0  0  0  0  0  0  0  0  0  0  1  0 |  1
S    0  0  0  0  0  0  0  0  1  0  0  1  0 |  2
     ---------------------------------------+---
Σ    0  0  0  0  0  0  0  0  2  0  0  3  0 |  5
```

Beim Einfügen einer Karte werden gleich drei Zellen erhöht: die Karte selbst,
die Spaltensumme (Zeile 4) und die Zeilensumme (Spalte 13), dazu die Gesamtsumme `[4][13]`.

### 2.2 Erkennung der Kategorien

| Kategorie | version1 | version2 |
|---|---|---|
| Flush | `bits.OnesCount16(m) >= 5` | `[row][13] >= 5` |
| Straße | Maske `0x1F << (high−4)` wird mit `&` geprüft, von A abwärts | Zeile als Ziffernfolge (`'1'`/`'0'`), Ass vorne, `LastIndex("11111")` |
| Poker | `counts[r] == 4` | `[4][col] == 4` |
| Drilling/Paar | `counts[r] == 3 / 2` | `[4][col] == 3 / 2` |
| Kicker | Maske ohne die Bits der Gruppe (`&^`), höchste Bits suchen | Zeile 4 von A abwärts, Gruppe überspringen |

**Reihenfolge der Prüfung:**

- **version1** ist auf Geschwindigkeit optimiert. Zuerst kommt der Flush, weil bei höchstens
  7 Karten ein Flush einen Vierling und ein Full House ausschließt. Dann werden in *einem*
  Durchlauf über `counts` alle Gruppen (Vierling, Drillinge, Paare) gesammelt. Danach folgt
  ein einziges `switch`.
- **version2** folgt den Folien. Es gibt eine eigene Methode pro Kategorie
  (`isRoyalFlush`, `isStraightFlush`, `isPoker`, `isFullHouse`, …), und sie werden von der
  stärksten zur schwächsten aufgerufen. Die erste, die zutrifft, gewinnt. Dabei wird das
  Array mehrmals gelesen (z. B. sucht `isFullHouse` und danach `evaluate` noch einmal den Drilling).

### 2.3 Darstellung des Ergebnisses

**version1: eine Zahl.** Kategorie und Ränge werden in ein `uint32` gepackt:

```
Kategorie<<20 | r1<<16 | r2<<12 | r3<<8 | r4<<4 | r5
Full House K über 10:  6<<20 | 13<<16 | 10<<12  =  0x6DA000
```

Zwei Hände vergleicht man mit `>` und `==`, also mit einem einzigen Maschinenbefehl.

**version2: das Norvig-Tupel als Objekt.**

```go
type HandValue struct { handVal HandVal; ranks [5]Rank }   // <6, 13, 10>
```

Verglichen wird mit `Compare`, zuerst `handVal`, dann Rang für Rang. `NotValid` ist
schwächer als jede gültige Hand. Das Tupel lässt sich direkt lesen (`"Full House <6, 13, 10>"`)
und als `[6,13,10]` an das Frontend schicken.

### 2.4 Objektorientierung

| | version1 | version2 |
|---|---|---|
| Hand als Objekt | nein, nur `[]Card` | `Hand` mit Karten, `cardsCalculator`, `handVal`, `value` |
| Zustand | zustandslos | `handVal` startet als `NotValid`, wird beim ersten `HandVal()` berechnet und gespeichert (*lazy evaluation*) |
| Royal Flush | Sonderfall eines Straight Flush (Höchstkarte A) | eigene Kategorie `RoyalFlush` |
| „Ungültig“ | Fehler über `error` (nur bei `BestHand`) | eigener Wert `NotValid` im Aufzähltyp |
| Beste 5 Karten | `Evaluator.BestHand`: 21 Kombinationen, beste behalten | `Hand.BestFive`: 21 Kombinationen, *erste* mit gleichem Wert wie die ganze Hand (Abbruch) |

### 2.5 Laufzeit (gemessen auf demselben Rechner, `go test -bench`)

| Messung | version1 | version2 | Faktor |
|---|---:|---:|---:|
| `Evaluate`, 5 Karten | ≈ 61 ns | ≈ 152 ns | ≈ 2,5× |
| `Evaluate`, 7 Karten | ≈ 64 ns | ≈ 155 ns | ≈ 2,4× |
| beste 5 Karten bestimmen | ≈ 2.050 ns (`BestHand`) | ≈ 950 ns (`BestFive`) | version2 ≈ 2× schneller |
| Equity AhAs vs. KhKs exakt (1.712.304 Boards) | ≈ 0,5 s | ≈ 0,7 s | ≈ 1,3× |
| alle 133.784.560 7-Karten-Hände, 6 Kerne | – | ≈ 6 s | – |

Gründe für den Unterschied bei `Evaluate`:

- 5 × 14 = 70 `int`-Zellen (560 Byte) müssen genullt und beschrieben werden, gegenüber etwa 40 Byte in version1.
- Für die Straße wird ein Byte-Puffer aufgebaut und durchsucht. version1 braucht dafür nur
  ein paar `&`-Operationen auf einer Zahl.
- Das Array wird in mehreren `is…`-Methoden mehrfach gelesen.
- Der Vergleich zweier Tupel ist eine Schleife, version1 vergleicht zwei Zahlen.

Bei der Equity ist der Abstand kleiner, weil dort auch das Aufzählen der Boards
und das Zählen der Ergebnisse Zeit kosten.

`BestFive` in version2 ist schneller, weil es abbricht, sobald eine Kombination den Wert der
ganzen Hand erreicht. Den kennt es aus der schnellen Gesamtbewertung. version1 bewertet
immer alle 21 Kombinationen. Für die Equity spielt das keine Rolle, denn `BestFive`
wird nur für die Anzeige gebraucht.

---

## 3. Vor- und Nachteile

### version1: Bitmasken

**Vorteile**

- **Schnell** (≈ 2,5× schneller pro Bewertung), weil Flush, Straße und Kicker mit wenigen
  Bitoperationen geprüft werden. Das zählt bei Monte Carlo und exakter Equity, wo
  Millionen Hände bewertet werden.
- **Kompakt**: Das Ergebnis ist eine Zahl. Vergleichen, Sortieren, Speichern und als Map-Schlüssel
  benutzen sind trivial.
- **Wenige Durchläufe**: einmal über die Karten, einmal über die Ränge.
- **Wenig Code** (eine Funktion von etwa 70 Zeilen).

**Nachteile**

- **Schwerer zu verstehen**: `1 << c.rank`, `&^`, `0x1F << (high−4)` und das Packen in
  4-Bit-Felder muss man erst einmal nachvollziehen (siehe die Fragen zu `suitMasks`, `<<` und `0x6DE000`).
- **Weit weg vom Fachmodell**: Es gibt kein Objekt „Hand“, keinen Royal Flush und keinen Zustand „ungültig“.
- **Ergebnis nicht direkt lesbar**: Der Wert `7200768` sagt einem Menschen nichts. Für die
  Anzeige muss man ihn erst wieder zerlegen.
- **Feste Grenzen** durch die Bitbreite: 4 Bit pro Rang und höchstens 5 Ränge im Wert.
  Ein anderes Spiel mit mehr Rängen erfordert ein neues Layout.

### version2: 2D-Array nach den Folien

**Vorteile**

- **Anschaulich und nachvollziehbar**: Die Tabelle lässt sich auf Papier ausfüllen.
  Jede Regel ist eine Frage an eine Zeile oder Spalte („Steht in Zeile Σ irgendwo eine 4?“).
  Der Code entspricht fast eins zu eins den Folien.
- **Objektorientiert**: `Hand` kapselt Karten, Tabelle und Bewertung. `HandVal()` berechnet
  den Wert nur einmal. Jede Kategorie hat ihre eigene, einzeln lesbare Methode.
- **Vollständiges Fachmodell**: Royal Flush als eigene Kategorie, `NotValid` für ungültige Hände.
- **Lesbares Ergebnis**: Das Norvig-Tupel `<6, 13, 10>` erklärt sich selbst und geht
  unverändert ans Frontend.
- **Gut für die Anzeige**: Die API liefert die Tabelle mit. Das Frontend kann sie direkt
  als Raster darstellen (4 × 13 wie ein Kartenwähler).
- **Leicht erweiterbar**: Eine neue Regel ist eine neue `is…`-Methode. Mehr Ränge oder Farben
  ändern nur die Größe des Arrays.

**Nachteile**

- **Langsamer** (≈ 2,5× pro Bewertung), siehe 2.5. Für eine App reicht das trotzdem bei Weitem:
  Eine exakte Equity-Berechnung dauert unter einer Sekunde.
- **Mehr Speicher pro Hand** (560 Byte Array statt ≈ 40 Byte).
- **Doppelte Arbeit**: Mehrere `is…`-Methoden durchsuchen dieselbe Zeile. Zum Beispiel sucht
  `isFullHouse` den Drilling, und `evaluate` sucht ihn danach noch einmal.
- **Die Folien gelten nur für 5 Karten.** Für Texas Hold'em (7 Karten) mussten sie angepasst
  werden: `>= 5` statt `== 5` beim Flush, `'1'`/`'0'` statt der Anzahl im Straßen-String
  und die *letzte* Fundstelle von `"11111"` für die höchste Straße. Wer die Folien wörtlich
  umsetzt, bekommt bei 7 Karten falsche Ergebnisse. Das zeigt der Sabotage-Test.
- **Redundante Daten**: Die Summen in Zeile 4 und Spalte 13 müssen bei jeder Änderung
  mitgepflegt werden. Das ist eine mögliche Fehlerquelle, wird aber durch die Kapselung in
  `Add` und einen eigenen Konsistenztest abgesichert.

---

## 4. Fazit

Beide Varianten sind **fachlich gleichwertig**: Sie liefern für jede der 133 Millionen
7-Karten-Hände dieselbe Kategorie und dieselbe Rangfolge. Beide beruhen auf der gleichen
Idee, nämlich Ränge und Farben zu *zählen*, statt Kombinationen auszuprobieren.

- **version1** ist die **technisch optimierte** Lösung: kompakte Zahlen, Bitoperationen,
  maximale Geschwindigkeit. Sie eignet sich, wenn sehr viele Hände bewertet werden müssen,
  z. B. für große Simulationen oder einen Server mit vielen Anfragen.
- **version2** ist die **didaktisch und objektorientiert klarere** Lösung: Sie bildet das
  Fachmodell der Folien ab (Hand, HandVal, Tabelle, Tupel), ist leichter zu lesen, zu testen
  und zu erklären und liefert dem Frontend mehr Informationen. Dafür ist sie etwa 2,5-mal langsamer.

Für diese App, eine Equity-Berechnung auf Knopfdruck, ist der Geschwindigkeitsunterschied
praktisch nicht spürbar (Bruchteile einer Sekunde). Deshalb überwiegen hier die Vorteile
der Lesbarkeit von version2.

Beide Ansätze lassen sich auch verbinden: Die `Hand`-Klasse mit Tupel und Tabelle für die
Anzeige, und darunter die Bitmasken als schnellen Evaluator. Dank der gemeinsamen
Schnittstelle `HandEvaluator` müsste dafür am Equity-Rechner nichts geändert werden.
