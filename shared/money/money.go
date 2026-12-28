// Package money is a deliberate Shared Kernel: a generic value object
// with no domain-specific meaning, safe to reuse across bounded contexts
// (unlike Product, Order, etc which differ per context).
package money

import "fmt"

// Money stores amount in the currency's smallest unit (minor unit),
// e.g. cents for USD, sen for currencies that have it. Avoids float64
// rounding errors (0.1 + 0.2 != 0.3).
type Money struct {
	Amount   int64 // minor unit
	Currency string
}

func New(amount int64, currency string) Money {
	return Money{Amount: amount, Currency: currency}
}

func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("currency mismatch: %s vs %s", m.Currency, other.Currency)
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

func (m Money) Multiply(qty int64) Money {
	return Money{Amount: m.Amount * qty, Currency: m.Currency}
}

func (m Money) String() string {
	return fmt.Sprintf("%d %s", m.Amount, m.Currency)
}

// Split divides m into n parts as evenly as possible. Integer division
// drops the remainder (e.g. 1000/3 = 333, remainder 1), so that
// remainder is handed out 1 unit at a time to the first parts —
// sum(parts) always equals m.Amount exactly, no cent lost or invented.
func (m Money) Split(n int) ([]Money, error) {
	if n <= 0 {
		return nil, fmt.Errorf("split count must be positive, got %d", n)
	}
	base := m.Amount / int64(n)
	remainder := m.Amount % int64(n)

	parts := make([]Money, n)
	for i := range parts {
		amount := base
		if int64(i) < remainder {
			amount++
		}
		parts[i] = Money{Amount: amount, Currency: m.Currency}
	}
	return parts, nil
}
