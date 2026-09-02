package gvalue

import (
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
)

// IsNil 判断v是否为nil
func IsNil[T any](v T) bool {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return true
	}
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

// IsNotNil 判断v是否不为nil
func IsNotNil[T any](v T) bool { return !IsNil(v) }

func Zero[T any]() (v T) { return }

func IsZero[T comparable](v T) bool { return v == Zero[T]() }

// IsZeroAny 判断v是否为零值，支持不可比较类型
func IsZeroAny[T any](v T) bool {
	rv := reflect.ValueOf(v)
	return !rv.IsValid() || rv.IsZero()
}

// Valid 当v为零值时，返回指定值，否则返回v
func Valid[T comparable](v, or T) T {
	// 不能用choose.If 会循环依赖
	if IsZero(v) {
		return or
	}
	return v
}

// Coalesce 返回第一个非零值
func Coalesce[T any](v ...T) T {
	for _, vv := range v {
		if !IsZeroAny(vv) {
			return vv
		}
	}
	return Zero[T]()
}

// If 根据condition返回a或b
func If[T any](condition bool, a, b T) T {
	if condition {
		return a
	}
	return b
}

func In[T comparable](v T, s ...T) bool {
	for _, vv := range s {
		if v == vv {
			return true
		}
	}
	return false
}

func NotIn[T comparable](v T, s ...T) bool {
	for _, vv := range s {
		if v == vv {
			return false
		}
	}
	return true
}

// Min 返回a和b中的较小值
func Min[T Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// Max 返回a和b中的较大值
func Max[T Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Clamp 将v限制在min和max之间，min应小于等于max
func Clamp[T Ordered](v, min, max T) T {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// Between 判断v是否在min和max之间，包含边界且min应小于等于max
func Between[T Ordered](v, min, max T) bool { return min <= v && v <= max }

// Safe 当v为nil时，基于反射初始化v并返回，反之返回v
// 注意: 当v为nil且类型为接口并且无附带实现类型时，无法初始化，将直接返回
func Safe[T any](v T) T {
	vt := reflect.TypeOf(v)
	if vt == nil {
		return v
	}

	result, _ := safeInitItem(reflect.ValueOf(v), vt)
	return result.Interface().(T)
}

func safeInitItem(v reflect.Value, t reflect.Type) (reflect.Value, bool) {
	switch v.Kind() {
	case reflect.Ptr:
		if v.IsNil() {
			newPtr := reflect.New(t.Elem())
			elemValue, _ := safeInitItem(reflect.New(t.Elem()).Elem(), t.Elem())
			newPtr.Elem().Set(elemValue)
			return newPtr, true
		}
		elemValue, nilElem := safeInitItem(v.Elem(), t.Elem())
		v.Elem().Set(elemValue)
		return v, nilElem
	case reflect.Map:
		if v.IsNil() {
			return reflect.MakeMap(t), true
		}
		return v, false
	case reflect.Slice:
		if v.IsNil() {
			return reflect.MakeSlice(t, 0, 0), true
		}
		return v, false
	case reflect.Chan:
		if v.IsNil() {
			return reflect.MakeChan(t, 0), true
		}
		return v, false
	case reflect.Interface:
		if v.IsNil() {
			return reflect.Zero(t), true
		}
		elemValue := v.Elem()
		initializedElem, nilItem := safeInitItem(elemValue, elemValue.Type())
		return initializedElem.Convert(t), nilItem
	}
	return v, false
}

// ReflectPathType 在ReflectType的输入上增加pkg路径前缀
// 主要用于区分不同路径下相同包名和类型名称的问题
func ReflectPathType[T any](v ...T) string {
	var t T
	// 如果v是接口类型且指定实现类型，不对t赋值的话会打印接口类型而非实现类型
	if len(v) > 0 {
		t = v[0]
	}
	rt := reflect.TypeOf(t)
	if rt == nil || rt.Kind() == reflect.Pointer {
		rt = reflect.TypeOf(&t).Elem()
	}
	return fmt.Sprintf("%s.%s", rt.PkgPath(), rt.String())
}

func AsInt64[T any](t T) int64 {
	if IsNil(t) {
		return 0
	}
	rv := reflect.ValueOf(t)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return 0
		}
		rv = rv.Elem()
	}
	switch v := rv.Interface().(type) {
	case int:
		return int64(v)
	case int8:
		return int64(v)
	case int16:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case uint:
		return int64(v)
	case uint8:
		return int64(v)
	case uint16:
		return int64(v)
	case uint32:
		return int64(v)
	case uint64:
		return int64(v)
	case float32:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return int64(f)
		}
	case bool:
		if v {
			return 1
		}
		return 0
	}
	if rv.CanInt() {
		return rv.Int()
	}
	if rv.CanUint() {
		return int64(rv.Uint())
	}
	return 0
}

// TryAsInt64 将v转换为int64，失败时返回false
func TryAsInt64[T any](v T) (int64, bool) {
	rv, ok := indirectValue(v)
	if !ok {
		return 0, false
	}
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u := rv.Uint()
		if u > uint64(^uint64(0)>>1) {
			return 0, false
		}
		return int64(u), true
	case reflect.Float32, reflect.Float64:
		f := rv.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) || f >= float64(1<<63) || f < -float64(1<<63) {
			return 0, false
		}
		return int64(f), true
	case reflect.String:
		if res, err := strconv.ParseInt(rv.String(), 10, 64); err == nil {
			return res, true
		}
		if res, err := strconv.ParseFloat(rv.String(), 64); err == nil && res >= -float64(1<<63) && res < float64(1<<63) {
			return int64(res), true
		}
	case reflect.Bool:
		if rv.Bool() {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func AsFloat64[T any](t T) float64 {
	if IsNil(t) {
		return 0
	}
	rv := reflect.ValueOf(t)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return 0.0
		}
		rv = rv.Elem()
	}
	switch v := rv.Interface().(type) {
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	case float32:
		return float64(v)
	case float64:
		return v
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	case bool:
		if v {
			return 1.0
		}
		return 0.0
	}
	if rv.CanFloat() {
		return rv.Float()
	}
	if rv.CanInt() {
		return float64(rv.Int())
	}
	if rv.CanUint() {
		return float64(rv.Uint())
	}
	return 0.0
}

// TryAsFloat64 将v转换为float64，失败时返回false
func TryAsFloat64[T any](v T) (float64, bool) {
	rv, ok := indirectValue(v)
	if !ok {
		return 0, false
	}
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(rv.Uint()), true
	case reflect.Float32, reflect.Float64:
		return rv.Float(), true
	case reflect.String:
		res, err := strconv.ParseFloat(rv.String(), 64)
		return res, err == nil
	case reflect.Bool:
		if rv.Bool() {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

// AsBool 将v转换为bool，失败时返回false
func AsBool[T any](v T) bool {
	res, _ := TryAsBool(v)
	return res
}

// TryAsBool 将v转换为bool，失败时返回false
func TryAsBool[T any](v T) (bool, bool) {
	rv, ok := indirectValue(v)
	if !ok {
		return false, false
	}
	switch rv.Kind() {
	case reflect.Bool:
		return rv.Bool(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() != 0, true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() != 0, true
	case reflect.Float32, reflect.Float64:
		return rv.Float() != 0, true
	case reflect.String:
		res, err := strconv.ParseBool(rv.String())
		return res, err == nil
	}
	return false, false
}

func AsString[T any](t T) string {
	if IsNil(t) {
		return ""
	}
	rv := reflect.ValueOf(t)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return ""
		}
		rv = rv.Elem()
	}
	switch v := rv.Interface().(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint:
		return strconv.FormatUint(uint64(v), 10)
	case uint8:
		return strconv.FormatUint(uint64(v), 10)
	case uint16:
		return strconv.FormatUint(uint64(v), 10)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case []byte:
		return string(v)
	case []rune:
		return string(v)
	case fmt.Stringer:
		return v.String()
	case io.Reader:
		bs, _ := io.ReadAll(v)
		return string(bs)
	default:
		if rv.Kind() == reflect.String {
			return rv.String()
		}
		return fmt.Sprint(t)
	}
}

// TryAsString 将v转换为string，v为nil时返回false
func TryAsString[T any](v T) (string, bool) {
	if IsNil(v) {
		return "", false
	}
	return AsString(v), true
}

func TypeConv[To, From any](v From) (t To, ok bool) {
	t, ok = any(v).(To)
	return
}

func TypeAs[To, From any]() (To, bool) {
	return TypeConv[To](Zero[From]())
}

func indirectValue[T any](v T) (reflect.Value, bool) {
	rv := reflect.ValueOf(v)
	for rv.IsValid() && (rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface) {
		if rv.IsNil() {
			return reflect.Value{}, false
		}
		rv = rv.Elem()
	}
	return rv, rv.IsValid()
}
