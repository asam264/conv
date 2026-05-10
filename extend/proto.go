package convextend

import (
	"sync"

	"github.com/asam264/conv/internal"
)

var (
	convProtoOnce  sync.Once
	ProtoConverter []internal.CustomConverterV2
)

func ConvProto(custom ...internal.CustomConverterV2) {
	convProtoOnce.Do(func() {
		internal.ConvProto = true
		internal.ProtoConverter = append(custom, ProtoConverter...)
	})
}
