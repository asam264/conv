package conv_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/asam264/conv"
	"github.com/asam264/conv/constant"
	"github.com/asam264/conv/option"
)

type optionNestedSource struct {
	Keep string `json:"keep" db:"keep_db"`
	Skip string `json:"skip" db:"skip_db"`
}

type optionSource struct {
	Code   int                `json:"json_code" db:"db_code"`
	Nested optionNestedSource `json:"nested" db:"nested_db"`
}

func (s optionSource) Computed() string { return "computed" }

type optionTarget struct {
	Code    string `json:"json_code" db:"db_code"`
	Renamed string `json:"renamed" db:"renamed_db"`
	Nested  struct {
		Keep string `json:"keep" db:"keep_db"`
		Skip string `json:"skip" db:"skip_db"`
	} `json:"nested" db:"nested_db"`
	Computed string `json:"computed" conv:"Computed"`
}

func TestStructTagAndFieldOptions(t *testing.T) {
	t.Parallel()

	source := optionSource{Code: 12, Nested: optionNestedSource{Keep: "keep", Skip: "skip"}}
	got := mustConvert[optionTarget](t, source,
		option.TagName("db"),
		option.Alias("renamed_db", "db_code"),
		option.Banned("nested_db.skip_db"),
		option.WhiteList("db_code", "nested_db.keep_db", "Computed"),
	)
	if got.Code != "12" || got.Renamed != "12" || got.Nested.Keep != "keep" || got.Nested.Skip != "" || got.Computed != "computed" {
		t.Fatalf("tag, alias, nested filter conversion = %#v", got)
	}

	withoutMethods := mustConvert[optionTarget](t, source, option.IgnoreFunc())
	if withoutMethods.Computed != "" {
		t.Fatalf("IgnoreFunc should skip methods, got %#v", withoutMethods)
	}

	type plainSource struct{ Code int }
	type plainTarget struct{ Code string }
	if got := mustConvert[plainTarget](t, plainSource{Code: 3}, option.IgnoreTag()); got.Code != "3" {
		t.Fatalf("IgnoreTag conversion = %#v", got)
	}
}

func TestMapToStructAndTimeFailureBoundaries(t *testing.T) {
	t.Parallel()

	type target struct {
		Code int `json:"code"`
	}
	if _, err := conv.Convert[target](map[string]any{"code": "1"}); err == nil {
		t.Fatal("map to struct should remain unsupported")
	}

	var targetTime time.Time
	if err := conv.ConvertTo("not-a-time", &targetTime); err != nil {
		t.Fatalf("invalid time conversion returned error: %v", err)
	}
	if !targetTime.IsZero() {
		t.Fatalf("invalid time conversion = %v", targetTime)
	}

	threshold := time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local)
	before := threshold.Add(-time.Second)
	if got := mustConvert[string](t, before, option.MinUnixBy(threshold, constant.MinUnixTimeAny)); got == "" {
		t.Fatalf("time to string should ignore TimeAny-only threshold, got %q", got)
	}
	var dynamic any = "unchanged"
	if err := conv.ConvertTo(before, &dynamic, option.MinUnixBy(threshold, constant.MinUnixTimeAny)); err != nil {
		t.Fatalf("time to any returned error: %v", err)
	}
	if dynamic != "unchanged" {
		t.Fatalf("TimeAny threshold should skip assignment, got %#v", dynamic)
	}
}

func TestStructMapAnyAndConvertToOverwrite(t *testing.T) {
	t.Parallel()

	type source struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	got := mustConvert[map[string]any](t, source{Name: "Ada", Age: 37})
	if !reflect.DeepEqual(got, map[string]any{"name": "Ada", "age": 37}) {
		t.Fatalf("struct to map[string]any = %#v", got)
	}

	target := source{Name: "old", Age: 1}
	if err := conv.ConvertTo(source{Name: "new", Age: 2}, &target); err != nil {
		t.Fatalf("ConvertTo returned error: %v", err)
	}
	if target != (source{Name: "new", Age: 2}) {
		t.Fatalf("ConvertTo overwrite = %#v", target)
	}
}

func TestPublicConversionErrorAndFallbackAPIs(t *testing.T) {
	t.Parallel()

	var nilTarget *int
	if err := conv.ConvertTo(1, nilTarget); err == nil {
		t.Fatal("ConvertTo should reject nil destination")
	}
	if got := conv.OstrichConvert[int]("bad"); got != 0 {
		t.Fatalf("OstrichConvert fallback = %d", got)
	}
	if got, err := conv.Convert[any](map[string]int{"value": 1}); err != nil || !reflect.DeepEqual(got, map[string]int{"value": 1}) {
		t.Fatalf("Convert to any = %#v, %v", got, err)
	}
	if _, err := conv.TwoPhaseConv[int, struct{}]("value"); err == nil {
		t.Fatal("TwoPhaseConv should return an error when an intermediate conversion is unavailable")
	}
}
