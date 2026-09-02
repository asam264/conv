package gslice

import (
	"sort"

	"github.com/asam264/conv/internal/generics/gvalue"
)

// Map 将指定切片进行一次映射
func Map[S ~[]F, T, F any](s S, f func(F) T) []T {
	if s == nil {
		return nil
	}
	res := make([]T, 0, len(s))
	for _, v := range s {
		res = append(res, f(v))
	}
	return res
}

// MapIndex 将指定切片按索引进行映射
func MapIndex[S ~[]F, T, F any](s S, f func(int, F) T) []T {
	if s == nil {
		return nil
	}
	res := make([]T, 0, len(s))
	for i, v := range s {
		res = append(res, f(i, v))
	}
	return res
}

// First 获取第一个符合过滤条件的元素
// filter 过滤条件，不传时尝试返回第一项
func First[S ~[]T, T any](s S, f ...func(T) bool) (v T, ok bool) {
	if len(f) == 0 {
		if len(s) == 0 {
			return
		}
		return s[0], true
	}
	fn := f[0]
	for _, v = range s {
		if fn(v) {
			return v, true
		}
	}
	return
}

// FirstOr 获取第一个符合过滤条件的元素，没有符合的元素时返回指定值
// filter 过滤条件，不传时尝试返回第一项
func FirstOr[S ~[]T, T any](s S, or T, f ...func(T) bool) T {
	if v, ok := First(s, f...); ok {
		return v
	}
	return or
}

// FirstOrZero 获取第一个符合过滤条件的元素，没有符合的元素时返回对应类型的零值
// filter 过滤条件，不传时尝试返回第一项
func FirstOrZero[S ~[]T, T any](s S, f ...func(T) bool) T {
	v, _ := First(s, f...)
	return v
}

// Last 获取最后一个符合过滤条件的元素
// filter 过滤条件，不传时尝试返回最后一项
func Last[S ~[]T, T any](s S, f ...func(T) bool) (v T, ok bool) {
	if len(f) == 0 {
		if len(s) == 0 {
			return
		}
		return s[len(s)-1], true
	}
	fn := f[0]
	for i := len(s) - 1; i >= 0; i-- {
		if fn(s[i]) {
			return s[i], true
		}
	}
	return
}

// LastOr 获取最后一个符合过滤条件的元素，没有符合的元素时返回指定值
func LastOr[S ~[]T, T any](s S, or T, f ...func(T) bool) T {
	if v, ok := Last(s, f...); ok {
		return v
	}
	return or
}

// LastOrZero 获取最后一个符合过滤条件的元素，没有符合的元素时返回零值
func LastOrZero[S ~[]T, T any](s S, f ...func(T) bool) T {
	v, _ := Last(s, f...)
	return v
}

// Contains 判断切片是否包含v
func Contains[S ~[]T, T comparable](s S, v T) bool { return Index(s, v) >= 0 }

// Index 返回v在切片中的首个索引，不存在时返回-1
func Index[S ~[]T, T comparable](s S, v T) int {
	for i, vv := range s {
		if vv == v {
			return i
		}
	}
	return -1
}

// FindIndex 返回首个符合过滤条件的元素索引，不存在时返回-1
func FindIndex[S ~[]T, T any](s S, f func(T) bool) int {
	for i, v := range s {
		if f(v) {
			return i
		}
	}
	return -1
}

// Any 判断是否存在符合过滤条件的元素
func Any[S ~[]T, T any](s S, f func(T) bool) bool { return FindIndex(s, f) >= 0 }

// All 判断是否全部元素都符合过滤条件
func All[S ~[]T, T any](s S, f func(T) bool) bool {
	for _, v := range s {
		if !f(v) {
			return false
		}
	}
	return true
}

// None 判断是否不存在符合过滤条件的元素
func None[S ~[]T, T any](s S, f func(T) bool) bool { return !Any(s, f) }

// Count 统计符合过滤条件的元素数量
func Count[S ~[]T, T any](s S, f func(T) bool) int {
	var count int
	for _, v := range s {
		if f(v) {
			count++
		}
	}
	return count
}

// Filter 过滤不符合条件的元素
func Filter[S ~[]T, T any](s S, f func(T) bool) S {
	if s == nil {
		return nil
	}
	res := make(S, 0, len(s))
	for _, v := range s {
		if f(v) {
			res = append(res, v)
		}
	}
	return res
}

// FilterIndex 按索引过滤不符合条件的元素
func FilterIndex[S ~[]T, T any](s S, f func(int, T) bool) S {
	if s == nil {
		return nil
	}
	res := make(S, 0, len(s))
	for i, v := range s {
		if f(i, v) {
			res = append(res, v)
		}
	}
	return res
}

// Reject 过滤符合条件的元素
func Reject[S ~[]T, T any](s S, f func(T) bool) S {
	return Filter(s, func(v T) bool { return !f(v) })
}

// ForEach 对切片中的每个元素执行指定方法
func ForEach[S ~[]T, T any](s S, f func(T)) {
	for _, v := range s {
		f(v)
	}
}

// Reduce 将切片元素归约为一个值
func Reduce[S ~[]T, T, R any](s S, initial R, f func(R, T) R) R {
	for _, v := range s {
		initial = f(initial, v)
	}
	return initial
}

// FlatMap 将切片映射后展开
func FlatMap[S ~[]F, T, F any](s S, f func(F) []T) []T {
	if s == nil {
		return nil
	}
	res := make([]T, 0, len(s))
	for _, v := range s {
		res = append(res, f(v)...)
	}
	return res
}

// Or 对bool切片取或
func Or[S ~[]T, T ~bool](s S) bool {
	for _, v := range s {
		if v {
			return true
		}
	}
	return false
}

// Sum 返回和
func Sum[S ~[]T, T gvalue.Number](s S) (sum T) {
	for _, v := range s {
		sum += v
	}
	return
}

// Sort 对切片排序
func Sort[S ~[]T, T gvalue.Ordered](s S) S {
	for i := (len(s) - 1) / 2; i >= 0; i-- {
		siftDown(s, i)
	}
	for i := len(s) - 1; i >= 1; i-- {
		s[0], s[i] = s[i], s[0]
		siftDown(s[:i], 0)
	}
	return s
}

// SortFunc 使用less对切片进行原地排序
func SortFunc[S ~[]T, T any](s S, less func(T, T) bool) S {
	sort.Slice(s, func(i, j int) bool { return less(s[i], s[j]) })
	return s
}

// SortBy 使用key对切片进行稳定的原地排序
func SortBy[S ~[]T, T any, K gvalue.Ordered](s S, key func(T) K) S {
	sort.SliceStable(s, func(i, j int) bool { return key(s[i]) < key(s[j]) })
	return s
}

// IsSorted 判断切片是否为升序
func IsSorted[S ~[]T, T gvalue.Ordered](s S) bool {
	for i := 1; i < len(s); i++ {
		if s[i] < s[i-1] {
			return false
		}
	}
	return true
}

// IsSortedFunc 使用less判断切片是否有序
func IsSortedFunc[S ~[]T, T any](s S, less func(T, T) bool) bool {
	for i := 1; i < len(s); i++ {
		if less(s[i], s[i-1]) {
			return false
		}
	}
	return true
}

func siftDown[S ~[]T, T gvalue.Ordered](s S, node int) {
	for {
		child := 2*node + 1
		if child >= len(s) {
			return
		}
		if child+1 < len(s) && s[child] < s[child+1] {
			child++
		}
		if s[node] >= s[child] {
			return
		}
		s[node], s[child] = s[child], s[node]
		node = child
	}
}

// Clone 复制切片
func Clone[S ~[]T, T any](s S) S {
	if s == nil {
		return nil
	}
	res := make(S, len(s))
	copy(res, s)
	return res
}

// Reverse 原地反转切片
func Reverse[S ~[]T, T any](s S) S {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	return s
}

// Reversed 返回反转后的切片副本
func Reversed[S ~[]T, T any](s S) S { return Reverse(Clone(s)) }

// Unique 对切片去重并保持原有顺序
func Unique[S ~[]T, T comparable](s S) S {
	if s == nil {
		return nil
	}
	seen := make(map[T]struct{}, len(s))
	res := make(S, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			res = append(res, v)
		}
	}
	return res
}

// UniqueBy 按key对切片去重并保持原有顺序
func UniqueBy[S ~[]T, T any, K comparable](s S, key func(T) K) S {
	if s == nil {
		return nil
	}
	seen := make(map[K]struct{}, len(s))
	res := make(S, 0, len(s))
	for _, v := range s {
		k := key(v)
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			res = append(res, v)
		}
	}
	return res
}

// Partition 将切片按过滤条件分为两组
func Partition[S ~[]T, T any](s S, f func(T) bool) (matched, unmatched S) {
	if s == nil {
		return nil, nil
	}
	matched = make(S, 0, len(s))
	unmatched = make(S, 0, len(s))
	for _, v := range s {
		if f(v) {
			matched = append(matched, v)
		} else {
			unmatched = append(unmatched, v)
		}
	}
	return
}

// GroupBy 按key对切片分组
func GroupBy[S ~[]T, T any, K comparable](s S, key func(T) K) map[K]S {
	if s == nil {
		return nil
	}
	res := make(map[K]S)
	for _, v := range s {
		k := key(v)
		res[k] = append(res[k], v)
	}
	return res
}

// KeyBy 按key将切片转为map，重复key保留最后一项
func KeyBy[S ~[]T, T any, K comparable](s S, key func(T) K) map[K]T {
	if s == nil {
		return nil
	}
	res := make(map[K]T, len(s))
	for _, v := range s {
		res[key(v)] = v
	}
	return res
}

// Intersect 返回s和other共有的元素并保持s的顺序
func Intersect[S ~[]T, T comparable](s, other S) S {
	if s == nil {
		return nil
	}
	seen := make(map[T]struct{}, len(other))
	for _, v := range other {
		seen[v] = struct{}{}
	}
	res := make(S, 0, len(s))
	added := make(map[T]struct{}, len(s))
	for _, v := range s {
		if _, ok := seen[v]; ok {
			if _, ok := added[v]; !ok {
				added[v] = struct{}{}
				res = append(res, v)
			}
		}
	}
	return res
}

// Difference 返回s中不存在于other的元素并保持s的顺序
func Difference[S ~[]T, T comparable](s, other S) S {
	if s == nil {
		return nil
	}
	seen := make(map[T]struct{}, len(other))
	for _, v := range other {
		seen[v] = struct{}{}
	}
	res := make(S, 0, len(s))
	added := make(map[T]struct{}, len(s))
	for _, v := range s {
		if _, ok := seen[v]; !ok {
			if _, ok := added[v]; !ok {
				added[v] = struct{}{}
				res = append(res, v)
			}
		}
	}
	return res
}

// Union 合并两个切片并去重，保持首次出现顺序
func Union[S ~[]T, T comparable](s, other S) S { return Unique(Concat(s, other)) }

// Chunk 将切片按size拆分为多个副本，size小于等于0时返回nil
func Chunk[S ~[]T, T any](s S, size int) []S {
	if s == nil || size <= 0 {
		return nil
	}
	res := make([]S, 0, (len(s)+size-1)/size)
	for start := 0; start < len(s); start += size {
		end := start + size
		if end > len(s) {
			end = len(s)
		}
		res = append(res, Clone(s[start:end]))
	}
	return res
}

// Take 返回前n个元素的副本
func Take[S ~[]T, T any](s S, n int) S {
	if s == nil {
		return nil
	}
	if n <= 0 {
		return make(S, 0)
	}
	if n > len(s) {
		n = len(s)
	}
	return Clone(s[:n])
}

// Drop 返回跳过前n个元素后的副本
func Drop[S ~[]T, T any](s S, n int) S {
	if s == nil {
		return nil
	}
	if n <= 0 {
		return Clone(s)
	}
	if n >= len(s) {
		return make(S, 0)
	}
	return Clone(s[n:])
}

// Pair 表示一对元素
type Pair[A, B any] struct {
	First  A
	Second B
}

// Zip 将两个切片按较短长度组合为元素对
func Zip[S ~[]T, U ~[]V, T, V any](s S, other U) []Pair[T, V] {
	length := len(s)
	if len(other) < length {
		length = len(other)
	}
	if length == 0 {
		return nil
	}
	res := make([]Pair[T, V], length)
	for i := 0; i < length; i++ {
		res[i] = Pair[T, V]{First: s[i], Second: other[i]}
	}
	return res
}

// Flatten 将二维切片展开为一维切片
func Flatten[S ~[]T, SS ~[]S, T any](s SS) S {
	if s == nil {
		return nil
	}
	var length int
	for _, v := range s {
		length += len(v)
	}
	res := make(S, 0, length)
	for _, v := range s {
		res = append(res, v...)
	}
	return res
}

// Concat 合并多个切片并返回副本
func Concat[S ~[]T, T any](s ...S) S {
	var length int
	for _, v := range s {
		length += len(v)
	}
	if length == 0 {
		for _, v := range s {
			if v != nil {
				return make(S, 0)
			}
		}
		return nil
	}
	res := make(S, 0, length)
	for _, v := range s {
		res = append(res, v...)
	}
	return res
}
