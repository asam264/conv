package conv_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/asam264/conv"
	convextend "github.com/asam264/conv/extend"
	"github.com/asam264/conv/model"
	"github.com/asam264/conv/option"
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

	if got := mustConvert[string](t, []int64{4, 5, 6}, option.CustomConverterV2(convextend.Int64s2String().Sep("|"))); got != "4|5|6" {
		t.Fatalf("Int64s2String = %q", got)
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
}
