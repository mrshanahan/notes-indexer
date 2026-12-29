package util

func Map[T any, S any](xs []T, f func(T) S) []S {
	ys := make([]S, len(xs))
	for i, x := range xs {
		ys[i] = f(x)
	}
	return ys
}

func MinBy[T any](xs []T, f func(T, T) int) *T {
	var min *T
	for i, x := range xs {
		if min == nil || f(x, *min) < 0 {
			min = &xs[i]
		}
	}
	return min
}

func MaxBy[T any](xs []T, f func(T, T) int) *T {
	var max *T
	for i, x := range xs {
		if max == nil || f(x, *max) > 0 {
			max = &xs[i]
		}
	}
	return max
}

func Except[T comparable](xs []T, rm T) []T {
	ys := make([]T, len(xs))
	for _, x := range xs {
		if x != rm {
			ys = append(ys, x)
		}
	}
	return ys
}

func All[T any](xs []T, f func(T) bool) bool {
	for _, x := range xs {
		if !f(x) {
			return false
		}
	}
	return true
}

func Sum[T any](xs []T, f func(T) int) int {
	sum := 0
	for _, x := range xs {
		sum += f(x)
	}
	return sum
}
