package savings

// Suggestion compares the value the owner typed with what the app has. The owner confirms which
// kind it was, because a number alone does not prove whether money came from yield or a deposit
// that was not recorded.
type Suggestion struct {
	// RecordedBalance is the balance of the box account in the app.
	RecordedBalance int64 `json:"recordedBalance"`
	// ExpectedValue is the recorded balance plus the yield estimated since then (equal to the
	// recorded balance while there is no estimate).
	ExpectedValue int64 `json:"expectedValue"`
	TypedValue    int64 `json:"typedValue"`
	// Difference is TypedValue - RecordedBalance: what a confirmation would record.
	Difference int64 `json:"difference"`
	// FromExpected is TypedValue - ExpectedValue.
	FromExpected int64 `json:"fromExpected"`
	// Kind is the suggested choice; Allowed lists every choice that fits the difference.
	Kind    string   `json:"kind"`
	Allowed []string `json:"allowed"`
	// Amount is the positive amount a confirmation would move.
	Amount int64 `json:"amount"`
}

// Suggest builds the suggestion for a typed value. More money than recorded suggests a yield (a
// deposit is the other choice); less money suggests a withdrawal; the same value needs nothing.
func Suggest(recorded, expected, typed int64) Suggestion {
	s := Suggestion{
		RecordedBalance: recorded,
		ExpectedValue:   expected,
		TypedValue:      typed,
		Difference:      typed - recorded,
		FromExpected:    typed - expected,
	}

	switch {
	case s.Difference > 0:
		s.Kind = CheckYield
		s.Allowed = []string{CheckYield, CheckDeposit}
		s.Amount = s.Difference
	case s.Difference < 0:
		s.Kind = CheckWithdrawal
		s.Allowed = []string{CheckWithdrawal}
		s.Amount = -s.Difference
	default:
		s.Kind = CheckNone
		s.Allowed = []string{CheckNone}
	}

	return s
}

// Allows reports whether kind is one of the allowed choices.
func (s Suggestion) Allows(kind string) bool {
	for _, k := range s.Allowed {
		if k == kind {
			return true
		}
	}

	return false
}
