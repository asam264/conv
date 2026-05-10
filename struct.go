package conv

import (
	"github.com/asam264/conv/internal"
)

func SetStructTageName(name string) {
	internal.TagName = name
}

func SetStructPriorityTagName(name string) {
	internal.PriorityTagName = name
}
