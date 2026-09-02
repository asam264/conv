package gmap

import "testing"

func TestMapHelpers(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	if !Contains(m, "a") || GetOr(m, "none", 3) != 3 || GetOrZero(m, "none") != 0 {
		t.Fatal("查询错误")
	}
	if len(Keys(m)) != 2 || len(Values(m)) != 2 {
		t.Fatal("key或value提取错误")
	}
	filtered := Filter(m, func(_ string, v int) bool { return v > 1 })
	if !Equal(filtered, map[string]int{"b": 2}) {
		t.Fatal("过滤错误")
	}
	merged := Merge(map[string]int{"a": 1}, map[string]int{"a": 2, "b": 3})
	if !Equal(merged, map[string]int{"a": 2, "b": 3}) {
		t.Fatal("合并错误")
	}
	DeleteFunc(merged, func(_ string, v int) bool { return v == 2 })
	if Contains(merged, "a") {
		t.Fatal("删除错误")
	}
}
