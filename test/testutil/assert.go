package testutil

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/shopspring/decimal"

	"cgin/pkg/money"
)

// DefaultCmpOptions 返回项目通用的 go-cmp 比较选项：
// - money.Money 使用语义相等比较（Equal），避免内部未导出字段与 scale 差异触发误报；
// - decimal.Decimal 使用数值相等比较（Equal），避免 100.0 与 100.00 的指数表示差异。
func DefaultCmpOptions() []cmp.Option {
	return []cmp.Option{
		cmp.Comparer(func(a, b money.Money) bool {
			return a.Equal(b)
		}),
		cmp.Comparer(func(a, b decimal.Decimal) bool {
			return a.Equal(b)
		}),
	}
}

func mergeCmpOptions(opts []cmp.Option) []cmp.Option {
	defaults := DefaultCmpOptions()
	merged := make([]cmp.Option, 0, len(defaults)+len(opts))
	merged = append(merged, defaults...)
	merged = append(merged, opts...)
	return merged
}

// Diff 使用项目默认比较器与附加选项对比 want 与 got，相等时返回空字符串，
// 否则返回 (-want +got) 格式的结构化差异报告。
func Diff[T any](want, got T, opts ...cmp.Option) string {
	return cmp.Diff(want, got, mergeCmpOptions(opts)...)
}

// Equal 报告 want 与 got 在项目默认比较器与附加选项下是否相等。
func Equal[T any](want, got T, opts ...cmp.Option) bool {
	return cmp.Equal(want, got, mergeCmpOptions(opts)...)
}

// AssertEqual 使用 go-cmp 对比 want 与 got；不一致时通过 tb.Errorf 输出结构化差异并返回 false。
func AssertEqual[T any](tb testing.TB, want, got T, opts ...cmp.Option) bool {
	tb.Helper()
	if diff := Diff(want, got, opts...); diff != "" {
		tb.Errorf("mismatch (-want +got):\n%s", diff)
		return false
	}
	return true
}

// RequireEqual 使用 go-cmp 对比 want 与 got；不一致时立即通过 tb.Fatalf 中止当前测试。
func RequireEqual[T any](tb testing.TB, want, got T, opts ...cmp.Option) {
	tb.Helper()
	if diff := Diff(want, got, opts...); diff != "" {
		tb.Fatalf("mismatch (-want +got):\n%s", diff)
	}
}
