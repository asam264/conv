package set

import (
	"encoding/json"

	"github.com/asam264/conv/internal/generics/gmap"
	"github.com/asam264/conv/internal/generics/gvalue"
)

const initSize = 1 << 5

// Set 集合
// 注意: 非线程安全
type Set[T comparable] struct {
	m map[T]struct{}
	s []T
}

// New 初始化集合，可传入初始化元素
func New[T comparable](v ...T) *Set[T] {
	m := make(map[T]struct{}, gvalue.Valid(len(v), initSize))
	s := make([]T, 0, len(m))
	for _, vv := range v {
		if _, ok := m[vv]; !ok {
			m[vv] = struct{}{}
			s = append(s, vv)
		}
	}
	return &Set[T]{m: m, s: s}
}

// Clone 复制当前集合
func (s *Set[T]) Clone() *Set[T] {
	if s == nil {
		return nil
	}
	ns := &Set[T]{
		m: make(map[T]struct{}, len(s.m)),
		s: make([]T, len(s.s)),
	}
	copy(ns.s, s.s)
	for _, v := range s.s {
		ns.m[v] = struct{}{}
	}
	return ns
}

// ForEach 对集合中的所有元素执行指定方法
func (s *Set[T]) ForEach(f func(T)) {
	if s == nil {
		return
	}
	for _, v := range s.s {
		f(v)
	}
}

// Add 添加元素，返回是否添加成功
func (s *Set[T]) Add(v T) bool {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	return s.add(v)
}

func (s *Set[T]) add(v T) bool {
	_, ok := s.m[v]
	if !ok {
		s.m[v] = struct{}{}
		s.s = append(s.s, v)
	}
	return !ok
}

// AddN 批量添加元素
func (s *Set[T]) AddN(v ...T) *Set[T] {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	for _, vv := range v {
		s.add(vv)
	}
	return s
}

// Remove 删除元素，返回是否删除成功
func (s *Set[T]) Remove(v T) bool {
	if s == nil || s.m == nil {
		return false
	}
	if _, ok := s.m[v]; !ok {
		return false
	}
	delete(s.m, v)
	for i, vv := range s.s {
		if vv == v {
			copy(s.s[i:], s.s[i+1:])
			s.s[len(s.s)-1] = gvalue.Zero[T]()
			s.s = s.s[:len(s.s)-1]
			break
		}
	}
	return true
}

// RemoveN 批量删除元素
func (s *Set[T]) RemoveN(v ...T) *Set[T] {
	if s == nil {
		return nil
	}
	for _, vv := range v {
		s.Remove(vv)
	}
	return s
}

// Len 获取集合长度，为nil时返回0
func (s *Set[T]) Len() int {
	if s == nil {
		return 0
	}
	return len(s.s)
}

// Empty 判断集合是否为空，为nil时返回true
func (s *Set[T]) Empty() bool { return s.Len() == 0 }

// Contains 是否包含元素
func (s *Set[T]) Contains(v T) bool {
	if s == nil {
		return false
	}
	return gmap.Contains(s.m, v)
}

// Values 返回按插入顺序排列的元素副本
func (s *Set[T]) Values() []T {
	if s == nil {
		return nil
	}
	res := make([]T, len(s.s))
	copy(res, s.s)
	return res
}

// Clear 清空集合
func (s *Set[T]) Clear() {
	if s == nil {
		return
	}
	s.m = make(map[T]struct{})
	s.s = make([]T, 0)
}

// Equals 判断两个集合是否拥有相同元素
func (s *Set[T]) Equals(other *Set[T]) bool {
	if s.Len() != other.Len() {
		return false
	}
	if s == nil {
		return true
	}
	for _, v := range s.s {
		if !other.Contains(v) {
			return false
		}
	}
	return true
}

// Union 返回两个集合的并集并保持首次插入顺序
func Union[T comparable](a, b *Set[T]) *Set[T] {
	res := New[T]()
	if a != nil {
		res.AddN(a.s...)
	}
	if b != nil {
		res.AddN(b.s...)
	}
	return res
}

// Intersect 返回两个集合的交集并保持a的插入顺序
func Intersect[T comparable](a, b *Set[T]) *Set[T] {
	res := New[T]()
	if a == nil || b == nil {
		return res
	}
	for _, v := range a.s {
		if b.Contains(v) {
			res.Add(v)
		}
	}
	return res
}

// Difference 返回a中不存在于b的元素并保持a的插入顺序
func Difference[T comparable](a, b *Set[T]) *Set[T] {
	res := New[T]()
	if a == nil {
		return res
	}
	for _, v := range a.s {
		if b == nil || !b.Contains(v) {
			res.Add(v)
		}
	}
	return res
}

func (s *Set[T]) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s.s)
}

// UnmarshalJSON 从数组反序列化集合
func (s *Set[T]) UnmarshalJSON(data []byte) error {
	var values []T
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	s.m = make(map[T]struct{}, len(values))
	s.s = make([]T, 0, len(values))
	s.AddN(values...)
	return nil
}
