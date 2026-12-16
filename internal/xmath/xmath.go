// Package xmath は、標準ライブラリにない小さな計算で、いくつかの package が使うもの
package xmath

// FloorDiv は a / b を負の方へ切り捨てる（Go の / は 0 の方へ切り捨てるので、負の数で 1 ずれる）
func FloorDiv[T int32 | int64](a, b T) T {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
