package gvalue

import "testing"

func TestValueHelpers(t *testing.T) {
	var p *int
	if !IsNil(p) || IsNil(0) || !IsNotNil(0) {
		t.Fatal("nil判断错误")
	}
	var values []int
	if !IsNil(values) || IsNotNil(values) {
		t.Fatal("nil切片判断错误")
	}
	if !IsZeroAny([]int(nil)) || IsZeroAny([]int{}) {
		t.Fatal("零值判断错误")
	}
	if got := Coalesce("", "conv", "next"); got != "conv" {
		t.Fatalf("Coalesce() = %q", got)
	}
	if If(true, 1, 2) != 1 || Min(3, 2) != 2 || Max(3, 2) != 3 {
		t.Fatal("选择或比较错误")
	}
	if Clamp(6, 1, 5) != 5 || !Between(3, 1, 3) {
		t.Fatal("范围判断错误")
	}
}

func TestTryAs(t *testing.T) {
	if got, ok := TryAsInt64("12.5"); !ok || got != 12 {
		t.Fatalf("TryAsInt64() = %d, %t", got, ok)
	}
	if _, ok := TryAsInt64("bad"); ok {
		t.Fatal("非法整数转换成功")
	}
	if got, ok := TryAsFloat64(true); !ok || got != 1 {
		t.Fatalf("TryAsFloat64() = %v, %t", got, ok)
	}
	if got, ok := TryAsBool("false"); !ok || got {
		t.Fatalf("TryAsBool() = %t, %t", got, ok)
	}
	if got, ok := TryAsString(int64(42)); !ok || got != "42" {
		t.Fatalf("TryAsString() = %q, %t", got, ok)
	}
}
