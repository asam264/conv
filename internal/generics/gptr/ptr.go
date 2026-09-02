package gptr

// Zero 返回指定类型零值的指针
func Zero[T any]() *T {
	var t T
	return &t
}

// Of 取址
// 注意: 此方法主要用于对未定义变量的值进行一次取址。
// 如果已定义变量，调用方法时会进行一次值拷贝，返回地址为拷贝后的数据的地址。
// 请根据实际需求判断是否符合预期，如不符合预期，请使用取址符 &
func Of[T any](v T) *T { return &v }

// Deref 返回p指向的值，p为nil时返回零值
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// DerefOr 返回p指向的值，p为nil时返回or
func DerefOr[T any](p *T, or T) T {
	if p == nil {
		return or
	}
	return *p
}

// Clone 复制指针及其直接指向的值
func Clone[T any](p *T) *T {
	if p == nil {
		return nil
	}
	return Of(*p)
}

// Equal 判断两个指针指向的值是否相等
func Equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
