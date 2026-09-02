package gptr

import "testing"

func TestPointerHelpers(t *testing.T) {
	if Deref[int](nil) != 0 || DerefOr[int](nil, 3) != 3 {
		t.Fatal("解引用默认值错误")
	}
	p := Of(4)
	clone := Clone(p)
	if !Equal(p, clone) || clone == p {
		t.Fatal("指针复制错误")
	}
	*clone = 5
	if *p != 4 || Equal(p, clone) {
		t.Fatal("指针复制不独立")
	}
}
