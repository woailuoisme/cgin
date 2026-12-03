package testutil_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"cgin/pkg/money"
	"cgin/test/testutil"
)

type sampleOrder struct {
	ID        string
	Amount    money.Money
	Rate      decimal.Decimal
	CreatedAt time.Time
}

func TestCmpHelpers(t *testing.T) {
	t.Parallel()

	t.Run("handles Money and Decimal semantic equality across scales", func(t *testing.T) {
		want := sampleOrder{
			ID:     "ord_1",
			Amount: money.MustNew(decimal.RequireFromString("100.5"), money.CNY),
			Rate:   decimal.RequireFromString("7.2"),
		}
		got := sampleOrder{
			ID:     "ord_1",
			Amount: money.MustNew(decimal.RequireFromString("100.50"), money.CNY),
			Rate:   decimal.RequireFromString("7.200"),
		}

		testutil.RequireEqual(t, want, got)
		assert.True(t, testutil.Equal(want, got))
		assert.Empty(t, testutil.Diff(want, got))
	})

	t.Run("supports cmpopts passthrough such as IgnoreFields", func(t *testing.T) {
		want := sampleOrder{
			ID:        "ord_1",
			Amount:    money.MustNew(decimal.NewFromInt(50), money.USD),
			Rate:      decimal.NewFromInt(1),
			CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		}
		got := sampleOrder{
			ID:        "ord_1",
			Amount:    money.MustNew(decimal.NewFromInt(50), money.USD),
			Rate:      decimal.NewFromInt(1),
			CreatedAt: time.Now().UTC(),
		}

		assert.NotEmpty(t, testutil.Diff(want, got))
		assert.True(t, testutil.AssertEqual(t, want, got, cmpopts.IgnoreFields(sampleOrder{}, "CreatedAt")))
	})

	t.Run("reports structured diff on mismatch", func(t *testing.T) {
		want := sampleOrder{
			ID:     "ord_1",
			Amount: money.MustNew(decimal.NewFromInt(100), money.CNY),
		}
		got := sampleOrder{
			ID:     "ord_1",
			Amount: money.MustNew(decimal.NewFromInt(200), money.CNY),
		}

		diff := testutil.Diff(want, got)
		assert.NotEmpty(t, diff)
		assert.False(t, testutil.Equal(want, got))
	})
}
