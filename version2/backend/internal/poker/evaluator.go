package poker

// HandEvaluator bewertet 5 bis 7 Karten und liefert das vergleichbare
// Norvig-Tupel der besten daraus bildbaren Hand.
type HandEvaluator interface {
	Evaluate(cards []Card) HandValue
}

// Evaluator ist die Standardimplementierung von HandEvaluator. Er baut für
// jede Bewertung eine Hand (mit ihrem 2D-Array) auf und fragt deren Wert ab.
// Die Hand liegt dabei auf dem Stack, sodass kein Speicher angefordert wird –
// wichtig, weil die Equity-Berechnung millionenfach bewertet.
type Evaluator struct{}

// NewEvaluator erzeugt einen Evaluator.
func NewEvaluator() *Evaluator { return &Evaluator{} }

// Evaluate bewertet 5 bis 7 Karten. Die Karten werden nicht auf Duplikate
// geprüft (das erledigt der Aufrufer, z. B. equity.NewScenario). Bei einer
// falschen Anzahl Karten ist das Ergebnis NotValid.
func (e *Evaluator) Evaluate(cards []Card) HandValue {
	if len(cards) < MinHandSize || len(cards) > MaxHandSize {
		return HandValue{handVal: NotValid}
	}
	var h Hand
	h.init(cards)
	return h.Value()
}
