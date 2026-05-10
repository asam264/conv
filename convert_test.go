package conv_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/asam264/conv"
	"github.com/asam264/conv/constant"
	"github.com/asam264/conv/internal"
	"github.com/asam264/conv/option"
)

type embeddedSource struct {
	ID   int    `json:"id"`
	Note string `json:"note"`
}

type nestedSource struct {
	Code string `json:"code"`
}

type sourceProfile struct {
	*embeddedSource
	Name        string                 `json:"name"`
	Age         int                    `json:"age"`
	Skip        string                 `json:"skip"`
	Private     string                 `json:"private"`
	private     string                 `json:"private_value"`
	Nested      nestedSource           `json:"nested"`
	Lazy        func() (int, bool)     `json:"lazy"`
	Broken      func() (string, error) `json:"broken"`
	IgnoredFunc func(string) string    `json:"ignored_func"`
}

func (s *sourceProfile) Greeting() string {
	return "hello " + s.Name
}

func (s *sourceProfile) Hidden() (string, bool) {
	return "hidden", false
}

type nestedTarget struct {
	Code int `json:"code"`
}

type targetProfile struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Age          string       `json:"age"`
	Private      string       `json:"private"`
	PrivateValue string       `json:"private_value"`
	Nested       nestedTarget `json:"nested"`
	Lazy         string       `json:"lazy"`
	Broken       string       `json:"broken"`
	IgnoredFunc  string       `json:"ignored_func"`
	Greeting     string       `json:"greeting" conv:"Greeting"`
	Hidden       string       `json:"hidden" conv:"Hidden"`
	Renamed      string       `json:"renamed"`
	Skip         string       `json:"skip"`
}

type sameTypeNode struct {
	Name string
	Next *sameTypeNode
}

type stringerValue struct {
	value string
}

func (s *stringerValue) String() string {
	return "stringer:" + s.value
}

type jsonValue struct {
	Value string `json:"value"`
}

func (j *jsonValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"custom": j.Value})
}

type serialPayload struct {
	Name string `json:"name"`
}

type upperStringConverter struct{}

func (upperStringConverter) Is(dstTyp, srcTyp reflect.Type) bool {
	return dstTyp.Kind() == reflect.String && srcTyp.Kind() == reflect.String
}

func (upperStringConverter) Converter() func(unsafe.Pointer, unsafe.Pointer) {
	return func(dPtr, sPtr unsafe.Pointer) {
		*(*string)(dPtr) = strings.ToUpper(*(*string)(sPtr))
	}
}

func (upperStringConverter) Key() string {
	return "upperStringConverter"
}

type rejectNegativeConverter struct{}

func (rejectNegativeConverter) Is(dstTyp, srcTyp reflect.Type) bool {
	return dstTyp.Kind() == reflect.String && srcTyp.Kind() == reflect.Int
}

func (rejectNegativeConverter) Converter() func(unsafe.Pointer, unsafe.Pointer) bool {
	return func(dPtr, sPtr unsafe.Pointer) bool {
		if *(*int)(sPtr) < 0 {
			return false
		}
		*(*string)(dPtr) = "ok"
		return true
	}
}

func (rejectNegativeConverter) Key() string {
	return "rejectNegativeConverter"
}

type localTime time.Time

func (localTime) GetFormat() string {
	return "2006/01/02"
}

func TestBasicScalarPointerAndAnyConversions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "string to numerics and bool",
			run: func(t *testing.T) {
				gotInt := mustConvert[int](t, "42")
				gotFloat := mustConvert[float64](t, "42.5")
				gotBool := mustConvert[bool](t, "true")
				if gotInt != 42 || gotFloat != 42.5 || !gotBool {
					t.Fatalf("unexpected scalar conversions: int=%d float=%v bool=%v", gotInt, gotFloat, gotBool)
				}
			},
		},
		{
			name: "numeric and bool to string",
			run: func(t *testing.T) {
				if got := mustConvert[string](t, int64(-7)); got != "-7" {
					t.Fatalf("int64 to string = %q", got)
				}
				if got := mustConvert[string](t, true); got != "true" {
					t.Fatalf("bool to string = %q", got)
				}
			},
		},
		{
			name: "pointers and nil pointer policy",
			run: func(t *testing.T) {
				src := 17
				gotPtr := mustConvert[*string](t, &src)
				if gotPtr == nil || *gotPtr != "17" {
					t.Fatalf("*int to *string = %#v", gotPtr)
				}
				gotValue := mustConvert[int64](t, gotPtr)
				if gotValue != 17 {
					t.Fatalf("*string to int64 = %d", gotValue)
				}
				var nilInt *int
				if got := mustConvert[*string](t, nilInt); got == nil || *got != "" {
					t.Fatalf("nil *int to *string should allocate zero value with current top-level pointer handling, got %#v", got)
				}
				if got := mustConvert[int](t, nilInt); got != 0 {
					t.Fatalf("nil *int to int = %d", got)
				}
			},
		},
		{
			name: "multi level pointers",
			run: func(t *testing.T) {
				src := 9
				p1 := &src
				p2 := &p1
				got := mustConvert[**string](t, p2)
				if got == nil || *got == nil || **got != "9" {
					t.Fatalf("**int to **string = %#v", got)
				}
			},
		},
		{
			name: "any as source and destination",
			run: func(t *testing.T) {
				var dynamic any = 33.8
				if got := mustConvert[int](t, dynamic); got != 33 {
					t.Fatalf("any(float64) to int = %d", got)
				}
				gotAny := mustConvert[any](t, &dynamic)
				ptr, ok := gotAny.(*any)
				if !ok || ptr == nil || *ptr != dynamic {
					t.Fatalf("&any to any should preserve source pointer depth, got %#v", gotAny)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.run(t)
		})
	}
}

func TestStringBytesRuneAndZeroCopyOptions(t *testing.T) {
	t.Parallel()

	bytes := []byte("abc")
	zeroCopy := mustConvert[string](t, bytes, option.StrBytesZeroCopy())
	bytes[0] = 'z'
	if zeroCopy != "zbc" {
		t.Fatalf("default []byte to string should use zero-copy view, got %q", zeroCopy)
	}

	bytes = []byte("abc")
	copied := mustConvert[string](t, bytes, option.StrBytesZeroCopy(false))
	bytes[0] = 'z'
	if copied != "abc" {
		t.Fatalf("copy []byte to string changed after source mutation: %q", copied)
	}

	gotBytes := mustConvert[[]byte](t, "hello", option.StrBytesZeroCopy(false))
	if string(gotBytes) != "hello" {
		t.Fatalf("string to []byte = %q", string(gotBytes))
	}
	gotRunes := mustConvert[[]rune](t, "你好")
	if string(gotRunes) != "你好" {
		t.Fatalf("string to []rune = %q", string(gotRunes))
	}
}

func TestStructConversionTagsMethodsAnonymousAndOptions(t *testing.T) {
	t.Parallel()

	src := sourceProfile{
		embeddedSource: &embeddedSource{ID: 1001, Note: "note"},
		Name:           "Ada",
		Age:            37,
		Skip:           "skip-me",
		Private:        "exported",
		private:        "secret",
		Nested:         nestedSource{Code: "404"},
		Lazy:           func() (int, bool) { return 88, true },
		Broken:         func() (string, error) { return "should-not-copy", errors.New("boom") },
		IgnoredFunc:    func(string) string { return "wrong signature" },
	}

	got := mustConvert[targetProfile](t, src,
		option.Banned("skip"),
		option.Alias("renamed", "note"),
		option.WhiteList("id", "name", "age", "private", "nested.code", "lazy", "broken", "Greeting", "Hidden", "note", "skip"),
	)

	if got.ID != "1001" || got.Name != "Ada" || got.Age != "37" || got.Private != "exported" {
		t.Fatalf("basic tagged fields not converted: %#v", got)
	}
	if got.Nested.Code != 404 {
		t.Fatalf("nested field converted with nested option = %#v", got.Nested)
	}
	if got.Lazy != "88" {
		t.Fatalf("func field with bool guard = %q", got.Lazy)
	}
	if got.Broken != "" || got.Hidden != "" || got.IgnoredFunc != "" || got.Skip != "" {
		t.Fatalf("guarded, ignored, or banned fields should stay zero: %#v", got)
	}
	if got.Greeting != "hello Ada" || got.Renamed != "note" {
		t.Fatalf("method or alias conversion failed: %#v", got)
	}
	if got.PrivateValue != "" {
		t.Fatalf("unexported source field should be ignored by default, got %q", got.PrivateValue)
	}
}

func TestAnonymousPointerDestinationIsAllocatedAndNilSourceIsSkipped(t *testing.T) {
	t.Parallel()

	type dstEmbedded struct {
		ID string `json:"id"`
	}
	type dst struct {
		*dstEmbedded
		Name string `json:"name"`
	}

	got := mustConvert[dst](t, sourceProfile{
		embeddedSource: &embeddedSource{ID: 12},
		Name:           "allocated",
	})
	if got.dstEmbedded == nil || got.ID != "12" || got.Name != "allocated" {
		t.Fatalf("anonymous pointer destination should be allocated: %#v", got)
	}

	got = mustConvert[dst](t, sourceProfile{Name: "nil source"})
	if got.dstEmbedded != nil || got.Name != "nil source" {
		t.Fatalf("nil anonymous source should skip embedded destination: %#v", got)
	}
}

func TestStructToMapIncludesPrivateAndSkipsEmpty(t *testing.T) {
	t.Parallel()

	src := sourceProfile{
		embeddedSource: &embeddedSource{ID: 7},
		Name:           "Map",
		Age:            0,
		private:        "secret",
		Nested:         nestedSource{Code: "5"},
	}

	got := mustConvert[map[string]string](t, src, option.IncludePrivateFields(), option.IgnoreEmptyFields())
	want := map[string]string{
		"id":            "7",
		"name":          "Map",
		"private_value": "secret",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("struct to map mismatch\nwant: %#v\n got: %#v", want, got)
	}
}

func TestSliceMapAndSameTypeMemoryCopy(t *testing.T) {
	t.Parallel()

	gotSlice := mustConvert[[]string](t, []int{1, 2, 3})
	if !reflect.DeepEqual(gotSlice, []string{"1", "2", "3"}) {
		t.Fatalf("[]int to []string = %#v", gotSlice)
	}

	gotMap := mustConvert[map[string]int](t, map[int]string{1: "10", 2: "20"})
	if !reflect.DeepEqual(gotMap, map[string]int{"1": 10, "2": 20}) {
		t.Fatalf("map[int]string to map[string]int = %#v", gotMap)
	}

	node := sameTypeNode{Name: "root"}
	node.Next = &node
	gotNode := mustConvert[sameTypeNode](t, node)
	if gotNode.Name != "root" || gotNode.Next != &node {
		t.Fatalf("same type conversion should shallow-copy pointer fields: %#v", gotNode)
	}
}

func TestTimeConversionWrapperAndMinUnix(t *testing.T) {
	t.Parallel()

	conv.RegisterTimeWrapper[localTime]()

	ts := time.Date(2024, 5, 6, 7, 8, 9, 0, time.Local)
	if got := mustConvert[string](t, ts, option.TimeFormat(time.RFC3339)); got != ts.Format(time.RFC3339) {
		t.Fatalf("time to string with option format = %q", got)
	}

	parsed := mustConvert[time.Time](t, "2024-05-06 07:08:09")
	if !parsed.Equal(ts) {
		t.Fatalf("string to time = %v, want %v", parsed, ts)
	}

	wrapped := localTime(ts)
	if got := mustConvert[string](t, wrapped); got != "2024/05/06" {
		t.Fatalf("registered time wrapper format = %q", got)
	}

	if got := mustConvert[string](t, ts.Add(-time.Hour), option.MinUnixBy(ts)); got != "" {
		t.Fatalf("MinUnix should reject older time, got %q", got)
	}

	var anyValue any
	err := conv.ConvertTo(ts.Add(-time.Hour), &anyValue, option.MinUnixBy(ts, constant.MinUnixTimeAny))
	if err != nil {
		t.Fatalf("time to any with MinUnix returned error: %v", err)
	}
	if anyValue != nil {
		t.Fatalf("time to any below MinUnix should be skipped, got %#v", anyValue)
	}
}

func TestStringerMarshalSerializeAndNilPolicy(t *testing.T) {
	t.Parallel()

	if got := mustConvert[string](t, stringerValue{value: "x"}, option.UseStrings()); got != "stringer:x" {
		t.Fatalf("UseStrings = %q", got)
	}
	if got := mustConvert[string](t, jsonValue{Value: "y"}, option.UseMarshal()); got != `{"custom":"y"}` {
		t.Fatalf("UseMarshal = %q", got)
	}
	if got := mustConvert[string](t, serialPayload{Name: "z"}, option.SerializeToString()); got != `{"name":"z"}` {
		t.Fatalf("SerializeToString = %q", got)
	}

	type nilPolicySource struct {
		Payload *serialPayload `json:"payload"`
	}
	type nilPolicyTarget struct {
		Payload string `json:"payload"`
	}

	ignored := nilPolicyTarget{Payload: "unchanged"}
	if err := conv.ConvertTo(nilPolicySource{}, &ignored, option.SerializeToString()); err != nil {
		t.Fatalf("SerializeToString nil field with ignore policy returned error: %v", err)
	}
	if ignored.Payload != "unchanged" {
		t.Fatalf("nil field should be ignored by default, got %q", ignored.Payload)
	}

	zeroed := nilPolicyTarget{Payload: "unchanged"}
	if err := conv.ConvertTo(nilPolicySource{}, &zeroed,
		option.SerializeToString(),
		option.NilValuePolicy(constant.NilValuePolicyZero),
	); err != nil {
		t.Fatalf("SerializeToString nil field with zero policy returned error: %v", err)
	}
	if zeroed.Payload != `{"name":""}` {
		t.Fatalf("nil field with zero policy = %q", zeroed.Payload)
	}
}

func TestCustomConvertersAndTwoPhaseOptions(t *testing.T) {
	t.Parallel()

	got := mustConvert[string](t, "abc", option.CustomConverter(upperStringConverter{}))
	if got != "ABC" {
		t.Fatalf("custom converter = %q", got)
	}

	type stageOne struct {
		Code int `json:"code"`
	}
	type stageTwo struct {
		Code string `json:"code"`
	}
	type final struct {
		Label string `json:"label"`
	}

	out := conv.OstrichTwoPhaseConvert[final, stageTwo](stageOne{Code: 5},
		option.Phase(),
		option.Phase(),
		option.Alias("label", "code"),
	)
	if out.Label != "5" {
		t.Fatalf("two phase conversion with phase options = %#v", out)
	}

	var rejected string
	err := conv.ConvertTo(-1, &rejected, option.CustomConverterV2(rejectNegativeConverter{}))
	if err != nil {
		t.Fatalf("custom V2 rejecting converter returned error: %v", err)
	}
	if rejected != "" {
		t.Fatalf("custom V2 false return should leave target field zero, got %q", rejected)
	}
}

func TestConverterRejectsInvalidRuntimeInputs(t *testing.T) {
	t.Parallel()

	c, err := conv.NewConverter[int, string]()
	if err != nil {
		t.Fatalf("NewConverter returned error: %v", err)
	}

	var dst int
	src := "11"
	if err := c.Convert(&dst, &src); err != nil {
		t.Fatalf("converter convert returned error: %v", err)
	}
	if dst != 11 {
		t.Fatalf("converter result = %d", dst)
	}

	if err := c.Convert(dst, &src); err == nil {
		t.Fatal("expected error for non-pointer destination")
	}
	var wrongSrc int
	if err := c.Convert(&dst, &wrongSrc); err == nil {
		t.Fatal("expected error for wrong source type")
	}
}

func mustConvert[To, From any](t *testing.T, from From, opts ...option.Option) To {
	t.Helper()
	got, err := conv.Convert[To](from, opts...)
	if err != nil {
		t.Fatalf("Convert[%T](%#v) returned error: %v", got, from, err)
	}
	return got
}

var _ internal.CustomConverter = upperStringConverter{}
var _ internal.CustomConverterV2 = rejectNegativeConverter{}
