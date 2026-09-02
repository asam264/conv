package set

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSetHelpers(t *testing.T) {
	s := New(1, 2, 1)
	if !reflect.DeepEqual(s.Values(), []int{1, 2}) || !s.Remove(1) || s.Remove(3) {
		t.Fatal("删除或顺序错误")
	}
	s.AddN(3, 1)
	if !reflect.DeepEqual(s.Values(), []int{2, 3, 1}) {
		t.Fatal("批量添加错误")
	}
	if !(Union(s, New(1, 4)).Equals(New(2, 3, 1, 4))) {
		t.Fatal("并集错误")
	}
	if !(Intersect(s, New(1, 3, 4)).Equals(New(3, 1))) {
		t.Fatal("交集错误")
	}
	if !(Difference(s, New(3)).Equals(New(2, 1))) {
		t.Fatal("差集错误")
	}
	s.Clear()
	if !s.Empty() {
		t.Fatal("清空错误")
	}
}

func TestSetJSON(t *testing.T) {
	var s Set[int]
	if err := json.Unmarshal([]byte("[2,1,2]"), &s); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.Values(), []int{2, 1}) {
		t.Fatal("反序列化错误")
	}
}
