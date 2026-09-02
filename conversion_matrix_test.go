package conv_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/asam264/conv"
)

func TestNumericSourceConversionMatrix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		run  func(*testing.T)
	}{
		{"int", func(t *testing.T) { assertUnitNumericSource(t, int(1)) }},
		{"uint", func(t *testing.T) { assertUnitNumericSource(t, uint(1)) }},
		{"int8", func(t *testing.T) { assertUnitNumericSource(t, int8(1)) }},
		{"uint8", func(t *testing.T) { assertUnitNumericSource(t, uint8(1)) }},
		{"int16", func(t *testing.T) { assertUnitNumericSource(t, int16(1)) }},
		{"uint16", func(t *testing.T) { assertUnitNumericSource(t, uint16(1)) }},
		{"int32", func(t *testing.T) { assertUnitNumericSource(t, int32(1)) }},
		{"uint32", func(t *testing.T) { assertUnitNumericSource(t, uint32(1)) }},
		{"int64", func(t *testing.T) { assertUnitNumericSource(t, int64(1)) }},
		{"uint64", func(t *testing.T) { assertUnitNumericSource(t, uint64(1)) }},
		{"float32", func(t *testing.T) { assertUnitNumericSource(t, float32(1)) }},
		{"float64", func(t *testing.T) { assertUnitNumericSource(t, float64(1)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func assertUnitNumericSource[From any](t *testing.T, from From) {
	t.Helper()
	if got := mustConvert[int](t, from); got != 1 {
		t.Fatalf("to int = %d", got)
	}
	if got := mustConvert[uint](t, from); got != 1 {
		t.Fatalf("to uint = %d", got)
	}
	if got := mustConvert[int8](t, from); got != 1 {
		t.Fatalf("to int8 = %d", got)
	}
	if got := mustConvert[uint8](t, from); got != 1 {
		t.Fatalf("to uint8 = %d", got)
	}
	if got := mustConvert[int16](t, from); got != 1 {
		t.Fatalf("to int16 = %d", got)
	}
	if got := mustConvert[uint16](t, from); got != 1 {
		t.Fatalf("to uint16 = %d", got)
	}
	if got := mustConvert[int32](t, from); got != 1 {
		t.Fatalf("to int32 = %d", got)
	}
	if got := mustConvert[uint32](t, from); got != 1 {
		t.Fatalf("to uint32 = %d", got)
	}
	if got := mustConvert[int64](t, from); got != 1 {
		t.Fatalf("to int64 = %d", got)
	}
	if got := mustConvert[uint64](t, from); got != 1 {
		t.Fatalf("to uint64 = %d", got)
	}
	if got := mustConvert[uintptr](t, from); got != 1 {
		t.Fatalf("to uintptr = %d", got)
	}
	if got := mustConvert[float32](t, from); got != 1 {
		t.Fatalf("to float32 = %v", got)
	}
	if got := mustConvert[float64](t, from); got != 1 {
		t.Fatalf("to float64 = %v", got)
	}
	if got := mustConvert[string](t, from); got != "1" {
		t.Fatalf("to string = %q", got)
	}
	if got := mustConvert[bool](t, from); !got {
		t.Fatal("to bool = false")
	}
}

func TestBoolStringComplexAndNamedConversions(t *testing.T) {
	t.Parallel()

	assertTrueBoolTargets(t)
	assertUnitStringTargets(t)
	assertUnitUintptrTargets(t)

	complexSource := complex64(1.5 + 2i)
	if got := mustConvert[complex64](t, complexSource); got != complexSource {
		t.Fatalf("complex64 to complex64 = %v", got)
	}
	if got := mustConvert[complex128](t, complexSource); got != complex128(complexSource) {
		t.Fatalf("complex64 to complex128 = %v", got)
	}
	if got := mustConvert[string](t, complexSource); got != "(1.5+2i)" {
		t.Fatalf("complex64 to string = %q", got)
	}
	if got := mustConvert[complex64](t, complex128(1.5+2i)); got != complexSource {
		t.Fatalf("complex128 to complex64 = %v", got)
	}

	type score int64
	type label string
	if got := mustConvert[score](t, label("42")); got != score(42) {
		t.Fatalf("named string to named int = %d", got)
	}
	if got := mustConvert[label](t, score(42)); got != label("42") {
		t.Fatalf("named int to named string = %q", got)
	}
	assertUnitNumericSource(t, score(1))
}

func TestAnyAndInterfaceContainerConversions(t *testing.T) {
	t.Parallel()

	for _, value := range []any{int(1), uint(1), int8(1), uint8(1), int16(1), uint16(1), int32(1), uint32(1), int64(1), uint64(1), float32(1), float64(1), "1"} {
		assertAnyUnitTargets(t, value)
	}
	assertAnyBoolTargets(t, true)

	for _, value := range []any{true, int8(1), uint16(1), int32(1), uint64(1), float32(1), float64(1), "1"} {
		if got := mustConvertAny[int64](t, value); got != 1 {
			t.Fatalf("any(%T) to int64 = %d", value, got)
		}
		if got := mustConvertAny[string](t, value); got == "" {
			t.Fatalf("any(%T) to string is empty", value)
		}
	}

	value := 7
	var pointerValue any = &value
	if got := mustConvertAny[int](t, pointerValue); got != 7 {
		t.Fatalf("any(*int) to int = %d", got)
	}

	ints := []int{1, 2, 3}
	gotAnySlice := mustConvert[[]any](t, ints)
	if !reflect.DeepEqual(gotAnySlice, []any{1, 2, 3}) {
		t.Fatalf("[]int to []any = %#v", gotAnySlice)
	}
	gotInts := mustConvert[[]int](t, []any{"1", int64(2), float64(3)})
	if !reflect.DeepEqual(gotInts, []int{1, 2, 3}) {
		t.Fatalf("[]any to []int = %#v", gotInts)
	}

	stringMap := map[string]int{"one": 1, "two": 2}
	gotAnyMap := mustConvert[map[string]any](t, stringMap)
	if !reflect.DeepEqual(gotAnyMap, map[string]any{"one": 1, "two": 2}) {
		t.Fatalf("map[string]int to map[string]any = %#v", gotAnyMap)
	}
	gotIntMap := mustConvert[map[string]int](t, map[string]any{"one": "1", "two": float64(2)})
	if !reflect.DeepEqual(gotIntMap, stringMap) {
		t.Fatalf("map[string]any to map[string]int = %#v", gotIntMap)
	}

	var source any = []int{4, 5}
	gotAny := mustConvert[any](t, source)
	if !reflect.DeepEqual(gotAny, source) {
		t.Fatalf("any to any = %#v", gotAny)
	}
}

func assertTrueBoolTargets(t *testing.T) {
	t.Helper()
	if got := mustConvert[int](t, true); got != 1 {
		t.Fatalf("bool to int = %d", got)
	}
	if got := mustConvert[uint](t, true); got != 1 {
		t.Fatalf("bool to uint = %d", got)
	}
	if got := mustConvert[int8](t, true); got != 1 {
		t.Fatalf("bool to int8 = %d", got)
	}
	if got := mustConvert[uint8](t, true); got != 1 {
		t.Fatalf("bool to uint8 = %d", got)
	}
	if got := mustConvert[int16](t, true); got != 1 {
		t.Fatalf("bool to int16 = %d", got)
	}
	if got := mustConvert[uint16](t, true); got != 1 {
		t.Fatalf("bool to uint16 = %d", got)
	}
	if got := mustConvert[int32](t, true); got != 1 {
		t.Fatalf("bool to int32 = %d", got)
	}
	if got := mustConvert[uint32](t, true); got != 1 {
		t.Fatalf("bool to uint32 = %d", got)
	}
	if got := mustConvert[int64](t, true); got != 1 {
		t.Fatalf("bool to int64 = %d", got)
	}
	if got := mustConvert[uint64](t, true); got != 1 {
		t.Fatalf("bool to uint64 = %d", got)
	}
	if got := mustConvert[float32](t, true); got != 1 {
		t.Fatalf("bool to float32 = %v", got)
	}
	if got := mustConvert[float64](t, true); got != 1 {
		t.Fatalf("bool to float64 = %v", got)
	}
	if got := mustConvert[string](t, true); got != "true" {
		t.Fatalf("bool to string = %q", got)
	}
	if got := mustConvert[bool](t, true); !got {
		t.Fatal("bool to bool = false")
	}
}

func assertUnitStringTargets(t *testing.T) {
	t.Helper()
	from := "1"
	if got := mustConvert[int](t, from); got != 1 {
		t.Fatalf("string to int = %d", got)
	}
	if got := mustConvert[uint](t, from); got != 1 {
		t.Fatalf("string to uint = %d", got)
	}
	if got := mustConvert[int8](t, from); got != 1 {
		t.Fatalf("string to int8 = %d", got)
	}
	if got := mustConvert[uint8](t, from); got != 1 {
		t.Fatalf("string to uint8 = %d", got)
	}
	if got := mustConvert[int16](t, from); got != 1 {
		t.Fatalf("string to int16 = %d", got)
	}
	if got := mustConvert[uint16](t, from); got != 1 {
		t.Fatalf("string to uint16 = %d", got)
	}
	if got := mustConvert[int32](t, from); got != 1 {
		t.Fatalf("string to int32 = %d", got)
	}
	if got := mustConvert[uint32](t, from); got != 1 {
		t.Fatalf("string to uint32 = %d", got)
	}
	if got := mustConvert[int64](t, from); got != 1 {
		t.Fatalf("string to int64 = %d", got)
	}
	if got := mustConvert[uint64](t, from); got != 1 {
		t.Fatalf("string to uint64 = %d", got)
	}
	if got := mustConvert[float32](t, from); got != 1 {
		t.Fatalf("string to float32 = %v", got)
	}
	if got := mustConvert[float64](t, from); got != 1 {
		t.Fatalf("string to float64 = %v", got)
	}
	if got := mustConvert[bool](t, from); !got {
		t.Fatal("string to bool = false")
	}
}

func assertUnitUintptrTargets(t *testing.T) {
	t.Helper()
	from := uintptr(1)
	if got := mustConvert[int](t, from); got != 1 {
		t.Fatalf("uintptr to int = %d", got)
	}
	if got := mustConvert[uint](t, from); got != 1 {
		t.Fatalf("uintptr to uint = %d", got)
	}
	if got := mustConvert[int8](t, from); got != 1 {
		t.Fatalf("uintptr to int8 = %d", got)
	}
	if got := mustConvert[uint8](t, from); got != 1 {
		t.Fatalf("uintptr to uint8 = %d", got)
	}
	if got := mustConvert[int16](t, from); got != 1 {
		t.Fatalf("uintptr to int16 = %d", got)
	}
	if got := mustConvert[uint16](t, from); got != 1 {
		t.Fatalf("uintptr to uint16 = %d", got)
	}
	if got := mustConvert[int32](t, from); got != 1 {
		t.Fatalf("uintptr to int32 = %d", got)
	}
	if got := mustConvert[uint32](t, from); got != 1 {
		t.Fatalf("uintptr to uint32 = %d", got)
	}
	if got := mustConvert[int64](t, from); got != 1 {
		t.Fatalf("uintptr to int64 = %d", got)
	}
	if got := mustConvert[uint64](t, from); got != 1 {
		t.Fatalf("uintptr to uint64 = %d", got)
	}
	if got := mustConvert[float32](t, from); got != 1 {
		t.Fatalf("uintptr to float32 = %v", got)
	}
	if got := mustConvert[float64](t, from); got != 1 {
		t.Fatalf("uintptr to float64 = %v", got)
	}
	if got := mustConvert[uintptr](t, from); got != 1 {
		t.Fatalf("uintptr to uintptr = %d", got)
	}
	if got := mustConvert[string](t, from); got != "1" {
		t.Fatalf("uintptr to string = %q", got)
	}
}

func assertAnyUnitTargets(t *testing.T, from any) {
	t.Helper()
	if got := mustConvertAny[bool](t, from); !got {
		t.Fatal("any to bool = false")
	}
	if got := mustConvertAny[int](t, from); got != 1 {
		t.Fatalf("any to int = %d", got)
	}
	if got := mustConvertAny[uint](t, from); got != 1 {
		t.Fatalf("any to uint = %d", got)
	}
	if got := mustConvertAny[int8](t, from); got != 1 {
		t.Fatalf("any to int8 = %d", got)
	}
	if got := mustConvertAny[uint8](t, from); got != 1 {
		t.Fatalf("any to uint8 = %d", got)
	}
	if got := mustConvertAny[int16](t, from); got != 1 {
		t.Fatalf("any to int16 = %d", got)
	}
	if got := mustConvertAny[uint16](t, from); got != 1 {
		t.Fatalf("any to uint16 = %d", got)
	}
	if got := mustConvertAny[int32](t, from); got != 1 {
		t.Fatalf("any to int32 = %d", got)
	}
	if got := mustConvertAny[uint32](t, from); got != 1 {
		t.Fatalf("any to uint32 = %d", got)
	}
	if got := mustConvertAny[int64](t, from); got != 1 {
		t.Fatalf("any to int64 = %d", got)
	}
	if got := mustConvertAny[uint64](t, from); got != 1 {
		t.Fatalf("any to uint64 = %d", got)
	}
	if got := mustConvertAny[float32](t, from); got != 1 {
		t.Fatalf("any to float32 = %v", got)
	}
	if got := mustConvertAny[float64](t, from); got != 1 {
		t.Fatalf("any to float64 = %v", got)
	}
	if got := mustConvertAny[string](t, from); got != "1" {
		t.Fatalf("any to string = %q", got)
	}
}

func assertAnyBoolTargets(t *testing.T, from any) {
	t.Helper()
	if got := mustConvertAny[bool](t, from); !got {
		t.Fatal("any(bool) to bool = false")
	}
	if got := mustConvertAny[int](t, from); got != 1 {
		t.Fatalf("any(bool) to int = %d", got)
	}
	if got := mustConvertAny[uint](t, from); got != 1 {
		t.Fatalf("any(bool) to uint = %d", got)
	}
	if got := mustConvertAny[int8](t, from); got != 1 {
		t.Fatalf("any(bool) to int8 = %d", got)
	}
	if got := mustConvertAny[uint8](t, from); got != 1 {
		t.Fatalf("any(bool) to uint8 = %d", got)
	}
	if got := mustConvertAny[int16](t, from); got != 1 {
		t.Fatalf("any(bool) to int16 = %d", got)
	}
	if got := mustConvertAny[uint16](t, from); got != 1 {
		t.Fatalf("any(bool) to uint16 = %d", got)
	}
	if got := mustConvertAny[int32](t, from); got != 1 {
		t.Fatalf("any(bool) to int32 = %d", got)
	}
	if got := mustConvertAny[uint32](t, from); got != 1 {
		t.Fatalf("any(bool) to uint32 = %d", got)
	}
	if got := mustConvertAny[int64](t, from); got != 1 {
		t.Fatalf("any(bool) to int64 = %d", got)
	}
	if got := mustConvertAny[uint64](t, from); got != 1 {
		t.Fatalf("any(bool) to uint64 = %d", got)
	}
	if got := mustConvertAny[float32](t, from); got != 1 {
		t.Fatalf("any(bool) to float32 = %v", got)
	}
	if got := mustConvertAny[float64](t, from); got != 1 {
		t.Fatalf("any(bool) to float64 = %v", got)
	}
	if got := mustConvertAny[string](t, from); got != "true" {
		t.Fatalf("any(bool) to string = %q", got)
	}
}

func mustConvertAny[To any](t *testing.T, from any) To {
	t.Helper()
	var got To
	c, err := conv.NewConverterOf(got, &from)
	if err != nil {
		t.Fatalf("NewConverterOf[%T, any] returned error: %v", got, err)
	}
	if err := c.Convert(&got, &from); err != nil {
		t.Fatalf("any(%T) to %T returned error: %v", from, got, err)
	}
	return got
}

func TestCompositeAndUnsupportedTypeConversions(t *testing.T) {
	t.Parallel()

	type sourceSlice []string
	type targetSlice []int
	if got := mustConvert[targetSlice](t, sourceSlice{"1", "2"}); !reflect.DeepEqual(got, targetSlice{1, 2}) {
		t.Fatalf("named slice conversion = %#v", got)
	}

	type sourceMap map[int]string
	type targetMap map[string]int
	if got := mustConvert[targetMap](t, sourceMap{1: "10"}); !reflect.DeepEqual(got, targetMap{"1": 10}) {
		t.Fatalf("named map conversion = %#v", got)
	}

	if _, err := conv.Convert[[2]string]([2]int{1, 2}); err == nil {
		t.Fatal("array conversion should be unsupported")
	}
	if _, err := conv.NewConverter[chan int, chan int](); err == nil {
		t.Fatal("channel conversion should be unsupported")
	}
	type callback func()
	if _, err := conv.NewConverter[callback, callback](); err == nil {
		t.Fatal("function conversion should be unsupported")
	}
}

func TestNilAndFailureConversionScenarios(t *testing.T) {
	t.Parallel()

	var nilSlice []int
	if got := mustConvert[[]string](t, nilSlice); got == nil || len(got) != 0 {
		t.Fatalf("nil []int to []string = %#v", got)
	}
	var nilMap map[int]string
	if got := mustConvert[map[string]int](t, nilMap); got == nil || len(got) != 0 {
		t.Fatalf("nil map[int]string to map[string]int = %#v", got)
	}

	value := 1
	pointers := []*int{&value, nil}
	if got := mustConvert[[]string](t, pointers); !reflect.DeepEqual(got, []string{"1", ""}) {
		t.Fatalf("nil slice element conversion = %#v", got)
	}
	if got := mustConvert[[]*string](t, pointers); got[0] == nil || *got[0] != "1" || got[1] != nil {
		t.Fatalf("nil pointer slice element conversion = %#v", got)
	}

	if got := mustConvert[int](t, "not-a-number"); got != 0 {
		t.Fatalf("invalid string to int = %d", got)
	}
	if got := mustConvert[bool](t, "not-a-bool"); got {
		t.Fatal("invalid string to bool = true")
	}
	if got := mustConvert[uint8](t, int16(257)); got != 1 {
		t.Fatalf("integer narrowing = %d", got)
	}
	if got := mustConvert[int](t, float64(1.9)); got != 1 {
		t.Fatalf("float truncation = %d", got)
	}
}

func TestSameTypeCollectionCopySemantics(t *testing.T) {
	t.Parallel()

	slice := []int{1, 2}
	sliceCopy := mustConvert[[]int](t, slice)
	slice[0] = 9
	if !reflect.DeepEqual(sliceCopy, []int{1, 2}) {
		t.Fatalf("same-type slice should copy elements, got %#v", sliceCopy)
	}

	value := 1
	mapSource := map[string]*int{"value": &value}
	mapCopy := mustConvert[map[string]*int](t, mapSource)
	value = 9
	if mapCopy["value"] == nil || mapCopy["value"] == mapSource["value"] || *mapCopy["value"] != 1 {
		t.Fatalf("same-type map should rebuild pointer values, got %#v", mapCopy)
	}
}

func TestInterfacePrototypeAndZeroTimeScenarios(t *testing.T) {
	t.Parallel()

	var nilSource any
	var target int = 9
	if err := conv.ConvertTo(nilSource, &target); err == nil {
		t.Fatal("nil any ConvertTo should reject an unknown source type")
	}
	if target != 9 {
		t.Fatalf("nil any should preserve target, got %d", target)
	}

	value := any("12")
	c, err := conv.NewConverterOf(int(0), &value)
	if err != nil {
		t.Fatalf("NewConverterOf(int, *any) returned error: %v", err)
	}
	var number int
	if err := c.Convert(&number, &value); err != nil {
		t.Fatalf("interface converter returned error: %v", err)
	}
	if number != 12 {
		t.Fatalf("interface converter result = %d", number)
	}
	if err := c.Convert(&number, value); err == nil {
		t.Fatal("interface converter should require source pointer")
	}

	zeroUnix := mustConvert[time.Time](t, "1970-01-01 00:00:00")
	if zeroUnix.Location() != time.UTC || !zeroUnix.Equal(time.Unix(0, 0).UTC()) {
		t.Fatalf("zero unix should use UTC, got %v", zeroUnix)
	}
	zeroTime := mustConvert[time.Time](t, "0001-01-01 00:00:00")
	if zeroTime.Location() != time.UTC || !zeroTime.IsZero() {
		t.Fatalf("zero time should use UTC, got %v", zeroTime)
	}
}
