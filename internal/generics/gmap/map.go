package gmap

// Contains 判断map中是否存在指定key
func Contains[K comparable, V any](m map[K]V, k K) bool {
	_, ok := m[k]
	return ok
}

// Keys 返回map中的全部key
func Keys[K comparable, V any](m map[K]V) []K {
	if m == nil {
		return nil
	}
	res := make([]K, 0, len(m))
	for k := range m {
		res = append(res, k)
	}
	return res
}

// Values 返回map中的全部value
func Values[K comparable, V any](m map[K]V) []V {
	if m == nil {
		return nil
	}
	res := make([]V, 0, len(m))
	for _, v := range m {
		res = append(res, v)
	}
	return res
}

// GetOr 获取指定key的value，不存在时返回or
func GetOr[K comparable, V any](m map[K]V, k K, or V) V {
	if v, ok := m[k]; ok {
		return v
	}
	return or
}

// GetOrZero 获取指定key的value，不存在时返回零值
func GetOrZero[K comparable, V any](m map[K]V, k K) (v V) { return m[k] }

// MapValues 将指定map内的value进行一次映射
func MapValues[K comparable, V1, V2 any](m map[K]V1, f func(V1) V2) map[K]V2 {
	if m == nil {
		return nil
	}
	res := make(map[K]V2, len(m))
	for k, v := range m {
		res[k] = f(v)
	}
	return res
}

// Filter 过滤不符合条件的key-value
func Filter[K comparable, V any](m map[K]V, f func(K, V) bool) map[K]V {
	if m == nil {
		return nil
	}
	res := make(map[K]V, len(m))
	for k, v := range m {
		if f(k, v) {
			res[k] = v
		}
	}
	return res
}

// Merge 合并多个map，重复key保留最后一个值
func Merge[K comparable, V any](m ...map[K]V) map[K]V {
	var length int
	for _, v := range m {
		length += len(v)
	}
	if length == 0 {
		for _, v := range m {
			if v != nil {
				return make(map[K]V)
			}
		}
		return nil
	}
	res := make(map[K]V, length)
	for _, v := range m {
		for k, vv := range v {
			res[k] = vv
		}
	}
	return res
}

// Equal 判断两个map是否相等
func Equal[K comparable, V comparable](a, b map[K]V) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if vv, ok := b[k]; !ok || vv != v {
			return false
		}
	}
	return true
}

// DeleteFunc 删除符合条件的key-value
func DeleteFunc[K comparable, V any](m map[K]V, f func(K, V) bool) {
	for k, v := range m {
		if f(k, v) {
			delete(m, k)
		}
	}
}

// Clone 复制map(浅复制)
func Clone[K comparable, V any](m map[K]V) map[K]V {
	if m == nil {
		return nil
	}
	return cloneWithoutNilCheck(m)
}

// CloneBy 复制map, value采用自定义方法复制（是否是深复制取决去方法内部逻辑）
func CloneBy[K comparable, V any](m map[K]V, f func(V) V) map[K]V {
	if m == nil {
		return nil
	}
	return MapValues(m, f)
}

func cloneWithoutNilCheck[K comparable, V any](m map[K]V) map[K]V {
	res := make(map[K]V, len(m))
	for k, v := range m {
		res[k] = v
	}
	return res
}
