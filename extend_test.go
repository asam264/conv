package conv_test

import (
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/asam264/conv"
	convextend "github.com/asam264/conv/extend"
	"github.com/asam264/conv/model"
	"github.com/asam264/conv/option"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestExtendSliceConverters(t *testing.T) {
	t.Parallel()

	gotStrings := mustConvert[[]string](t, "a|b|c", option.CustomConverterV2(convextend.String2Strings().Sep("|")))
	if !reflect.DeepEqual(gotStrings, []string{"a", "b", "c"}) {
		t.Fatalf("String2Strings = %#v", gotStrings)
	}

	gotEmpty := mustConvert[[]string](t, "", option.CustomConverterV2(convextend.String2Strings().SplitStrategy(convextend.EmptySplit)))
	if gotEmpty == nil || len(gotEmpty) != 0 {
		t.Fatalf("String2Strings EmptySplit = %#v", gotEmpty)
	}

	gotNil := []string{"unchanged"}
	if err := conv.ConvertTo("", &gotNil, option.CustomConverterV2(convextend.String2Strings().SplitStrategy(convextend.NilSplit))); err != nil {
		t.Fatalf("String2Strings NilSplit returned error: %v", err)
	}
	if !reflect.DeepEqual(gotNil, []string{"unchanged"}) {
		t.Fatalf("String2Strings NilSplit should skip assignment, got %#v", gotNil)
	}

	gotInts := mustConvert[[]int](t, "1,bad,3", option.CustomConverterV2(convextend.String2Ints()))
	if !reflect.DeepEqual(gotInts, []int{1, 3}) {
		t.Fatalf("String2Ints should ignore unparseable items, got %#v", gotInts)
	}
	gotInt64s := mustConvert[[]int64](t, "4,bad,6", option.CustomConverterV2(convextend.String2Int64s()))
	if !reflect.DeepEqual(gotInt64s, []int64{4, 6}) {
		t.Fatalf("String2Int64s should ignore unparseable items, got %#v", gotInt64s)
	}

	if got := mustConvert[string](t, []int64{4, 5, 6}, option.CustomConverterV2(convextend.Int64s2String().Sep("|"))); got != "4|5|6" {
		t.Fatalf("Int64s2String = %q", got)
	}
	if got := mustConvert[string](t, []int{4, 5, 6}, option.CustomConverterV2(convextend.Ints2String().Sep("|"))); got != "4|5|6" {
		t.Fatalf("Ints2String = %q", got)
	}
	if got := mustConvert[string](t, []string{"x", "y"}, option.CustomConverterV2(convextend.Strings2String().Sep("/"))); got != "x/y" {
		t.Fatalf("Strings2String = %q", got)
	}
}

func TestExtendMapKVPConverters(t *testing.T) {
	t.Parallel()

	src := map[string]int{"b": 2, "a": 1}
	pairs := mustConvert[[]model.KeyValuePair[string, int]](t, src,
		option.CustomConverterV2(convextend.Map2KVP[string, int](model.NewKeyValuePair[string, int]())),
	)
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Key < pairs[j].Key })
	if !reflect.DeepEqual(pairs, []model.KeyValuePair[string, int]{{Key: "a", Value: 1}, {Key: "b", Value: 2}}) {
		t.Fatalf("Map2KVP = %#v", pairs)
	}

	back := mustConvert[map[string]int](t, pairs,
		option.CustomConverterV2(convextend.KVP2Map[string, int](model.NewKeyValuePair[string, int]())),
	)
	if !reflect.DeepEqual(back, src) {
		t.Fatalf("KVP2Map = %#v", back)
	}
}

func TestExtendProtoWrapperConverters(t *testing.T) {
	t.Parallel()

	gotStringValue := mustConvert[*wrapperspb.StringValue](t, "proto", option.ConvProto())
	if gotStringValue == nil || gotStringValue.GetValue() != "proto" {
		t.Fatalf("string to StringValue = %#v", gotStringValue)
	}
	if got := mustConvert[string](t, gotStringValue, option.ConvProto()); got != "proto" {
		t.Fatalf("StringValue to string = %q", got)
	}

	gotBoolValue := mustConvert[*wrapperspb.BoolValue](t, true, option.ConvProto())
	if gotBoolValue == nil || !gotBoolValue.GetValue() {
		t.Fatalf("bool to BoolValue = %#v", gotBoolValue)
	}
	if got := mustConvert[bool](t, gotBoolValue, option.ConvProto()); !got {
		t.Fatal("BoolValue to bool = false")
	}

	gotBytesValue := mustConvert[*wrapperspb.BytesValue](t, []byte("bytes"), option.ConvProto())
	if gotBytesValue == nil || string(gotBytesValue.GetValue()) != "bytes" {
		t.Fatalf("[]byte to BytesValue = %#v", gotBytesValue)
	}
	if got := mustConvert[[]byte](t, gotBytesValue, option.ConvProto()); string(got) != "bytes" {
		t.Fatalf("BytesValue to []byte = %q", string(got))
	}

	if got := mustConvert[*wrapperspb.DoubleValue](t, 1.25, option.ConvProto()); got == nil || got.GetValue() != 1.25 {
		t.Fatalf("float64 to DoubleValue = %#v", got)
	} else if back := mustConvert[float64](t, got, option.ConvProto()); back != 1.25 {
		t.Fatalf("DoubleValue to float64 = %v", back)
	}
	if got := mustConvert[*wrapperspb.FloatValue](t, float32(1.25), option.ConvProto()); got == nil || got.GetValue() != 1.25 {
		t.Fatalf("float32 to FloatValue = %#v", got)
	} else if back := mustConvert[float32](t, got, option.ConvProto()); back != 1.25 {
		t.Fatalf("FloatValue to float32 = %v", back)
	}
	if got := mustConvert[*wrapperspb.Int32Value](t, int32(-12), option.ConvProto()); got == nil || got.GetValue() != -12 {
		t.Fatalf("int32 to Int32Value = %#v", got)
	} else if back := mustConvert[int32](t, got, option.ConvProto()); back != -12 {
		t.Fatalf("Int32Value to int32 = %d", back)
	}
	if got := mustConvert[*wrapperspb.Int64Value](t, int64(-120), option.ConvProto()); got == nil || got.GetValue() != -120 {
		t.Fatalf("int64 to Int64Value = %#v", got)
	} else if back := mustConvert[int64](t, got, option.ConvProto()); back != -120 {
		t.Fatalf("Int64Value to int64 = %d", back)
	}
	if got := mustConvert[*wrapperspb.UInt32Value](t, uint32(12), option.ConvProto()); got == nil || got.GetValue() != 12 {
		t.Fatalf("uint32 to UInt32Value = %#v", got)
	} else if back := mustConvert[uint32](t, got, option.ConvProto()); back != 12 {
		t.Fatalf("UInt32Value to uint32 = %d", back)
	}
	if got := mustConvert[*wrapperspb.UInt64Value](t, uint64(120), option.ConvProto()); got == nil || got.GetValue() != 120 {
		t.Fatalf("uint64 to UInt64Value = %#v", got)
	} else if back := mustConvert[uint64](t, got, option.ConvProto()); back != 120 {
		t.Fatalf("UInt64Value to uint64 = %d", back)
	}
}

func TestExtendProtoDynamicTimestampAndDurationConverters(t *testing.T) {
	t.Parallel()

	listSource := []any{"text", true, float64(3)}
	list := mustConvert[*structpb.ListValue](t, listSource, option.ConvProto())
	if list == nil {
		t.Fatal("[]any to ListValue = nil")
	}
	if got := mustConvert[[]any](t, list, option.ConvProto()); !reflect.DeepEqual(got, listSource) {
		t.Fatalf("ListValue to []any = %#v", got)
	}

	mapSource := map[string]any{"enabled": true, "count": float64(2)}
	protoStruct := mustConvert[*structpb.Struct](t, mapSource, option.ConvProto())
	if protoStruct == nil {
		t.Fatal("map[string]any to Struct = nil")
	}
	if got := mustConvert[map[string]any](t, protoStruct, option.ConvProto()); !reflect.DeepEqual(got, mapSource) {
		t.Fatalf("Struct to map[string]any = %#v", got)
	}

	var valueSource any = "value"
	anyToValue, err := conv.NewConverterOf(structpb.Value{}, &valueSource, option.ConvProto())
	if err != nil {
		t.Fatalf("NewConverterOf(structpb.Value, *any) returned error: %v", err)
	}
	var protoValue structpb.Value
	if err := anyToValue.Convert(&protoValue, &valueSource); err != nil {
		t.Fatalf("any to Value returned error: %v", err)
	}
	if protoValue.GetStringValue() != "value" {
		t.Fatalf("any to Value = %#v", protoValue)
	}
	valueToAny, err := conv.NewConverterOf((*any)(nil), structpb.Value{}, option.ConvProto())
	if err != nil {
		t.Fatalf("NewConverterOf(*any, structpb.Value) returned error: %v", err)
	}
	var got any
	if err := valueToAny.Convert(&got, &protoValue); err != nil {
		t.Fatalf("Value to any returned error: %v", err)
	}
	if got != "value" {
		t.Fatalf("Value to any = %#v", got)
	}

	timeSource := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	timestamp := mustConvert[*timestamppb.Timestamp](t, timeSource, option.ConvProto())
	if timestamp == nil || !timestamp.AsTime().Equal(timeSource) {
		t.Fatalf("time.Time to Timestamp = %#v", timestamp)
	}
	if got := mustConvert[time.Time](t, timestamp, option.ConvProto()); !got.Equal(timeSource) {
		t.Fatalf("Timestamp to time.Time = %v", got)
	}

	durationSource := 3*time.Hour + 2*time.Minute + time.Second
	duration := mustConvert[*durationpb.Duration](t, durationSource, option.ConvProto())
	if duration == nil || duration.AsDuration() != durationSource {
		t.Fatalf("time.Duration to Duration = %#v", duration)
	}
	if got := mustConvert[time.Duration](t, duration, option.ConvProto()); got != durationSource {
		t.Fatalf("Duration to time.Duration = %v", got)
	}
}
