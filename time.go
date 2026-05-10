package conv

import (
	"fmt"
	"time"

	"github.com/asam264/conv/constant"
	"github.com/asam264/conv/internal"
	"github.com/asam264/conv/internal/generics/gptr"
)

var timeType = internal.ReflectType[time.Time]()

func RegisterTimeWrapper[T any]() {
	if rt := internal.ReflectType[T](); !rt.ConvertibleTo(timeType) {
		panic(fmt.Errorf("generic type [%s] should be convertible to time.Time", rt.String()))
	}
	internal.TimeWrappers = append(internal.TimeWrappers, &internal.TimeWrapper[T]{})
}

func SetTimeFormat(format string) {
	internal.TimeFormat = format
}

func SetMinUnix(unix int64) {
	internal.MinUnix = &unix
}

func SetMinUnixBy(t time.Time) {
	internal.MinUnix = gptr.Of(t.Unix())
}

func SetMinUnixScene(scene ...internal.MinUnixSceneType) {
	internal.MinUnixScene = constant.MinUnixScene(scene...)
}
