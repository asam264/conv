package gslice

import (
	"reflect"
	"testing"
)

func TestQueryAndTransform(t *testing.T) {
	values := []int{1, 2, 3, 2}
	if got, ok := First(values, func(v int) bool { return v%2 == 0 }); !ok || got != 2 {
		t.Fatal("First错误")
	}
	if got, ok := Last(values, func(v int) bool { return v%2 == 0 }); !ok || got != 2 {
		t.Fatal("Last错误")
	}
	if !Contains(values, 3) || Index(values, 2) != 1 || FindIndex(values, func(v int) bool { return v > 2 }) != 2 {
		t.Fatal("查询错误")
	}
	if !Any(values, func(v int) bool { return v == 3 }) || !All(values, func(v int) bool { return v > 0 }) || !None(values, func(v int) bool { return v < 0 }) {
		t.Fatal("条件判断错误")
	}
	if Count(values, func(v int) bool { return v == 2 }) != 2 {
		t.Fatal("统计错误")
	}
	if got := Filter(values, func(v int) bool { return v%2 == 1 }); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Fatalf("Filter() = %v", got)
	}
	if got := Reject(values, func(v int) bool { return v == 2 }); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Fatalf("Reject() = %v", got)
	}
	if got := Map(values, func(v int) string { return string(rune('0' + v)) }); !reflect.DeepEqual(got, []string{"1", "2", "3", "2"}) {
		t.Fatalf("Map() = %v", got)
	}
	if got := Reduce(values, 0, func(sum, v int) int { return sum + v }); got != 8 {
		t.Fatalf("Reduce() = %d", got)
	}
}

func TestCollectionAndOrder(t *testing.T) {
	values := []int{3, 1, 2, 1}
	if got := Unique(values); !reflect.DeepEqual(got, []int{3, 1, 2}) {
		t.Fatalf("Unique() = %v", got)
	}
	matched, unmatched := Partition(values, func(v int) bool { return v%2 == 1 })
	if !reflect.DeepEqual(matched, []int{3, 1, 1}) || !reflect.DeepEqual(unmatched, []int{2}) {
		t.Fatal("Partition错误")
	}
	if got := GroupBy(values, func(v int) string { return string(rune('0' + v%2)) }); !reflect.DeepEqual(got["1"], []int{3, 1, 1}) {
		t.Fatal("GroupBy错误")
	}
	if got := KeyBy(values, func(v int) int { return v }); got[1] != 1 || len(got) != 3 {
		t.Fatal("KeyBy错误")
	}
	if got := Intersect(values, []int{1, 4, 3}); !reflect.DeepEqual(got, []int{3, 1}) {
		t.Fatalf("Intersect() = %v", got)
	}
	if got := Difference(values, []int{1}); !reflect.DeepEqual(got, []int{3, 2}) {
		t.Fatalf("Difference() = %v", got)
	}
	if got := Difference([]int{1, 1, 2}, []int{2}); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("Difference() = %v", got)
	}
	if got := Union([]int{1, 2}, []int{2, 3}); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Union() = %v", got)
	}
	Sort(values)
	if !reflect.DeepEqual(values, []int{1, 1, 2, 3}) || !IsSorted(values) {
		t.Fatal("Sort错误")
	}
	if got := Reversed(values); !reflect.DeepEqual(got, []int{3, 2, 1, 1}) || values[0] != 1 {
		t.Fatal("Reversed错误")
	}
}

func TestSliceComposition(t *testing.T) {
	values := []int{1, 2, 3, 4, 5}
	chunks := Chunk(values, 2)
	if !reflect.DeepEqual(chunks, [][]int{{1, 2}, {3, 4}, {5}}) {
		t.Fatalf("Chunk() = %v", chunks)
	}
	if got := Take(values, 2); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("Take() = %v", got)
	}
	if got := Drop(values, 3); !reflect.DeepEqual(got, []int{4, 5}) {
		t.Fatalf("Drop() = %v", got)
	}
	if got := Zip([]int{1, 2}, []string{"a"}); !reflect.DeepEqual(got, []Pair[int, string]{{First: 1, Second: "a"}}) {
		t.Fatalf("Zip() = %v", got)
	}
	if got := Flatten([][]int{{1, 2}, {3}}); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Flatten() = %v", got)
	}
	if got := Concat([]int{1}, []int{2, 3}); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Concat() = %v", got)
	}
}
