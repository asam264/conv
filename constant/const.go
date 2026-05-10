package constant

import (
	"github.com/asam264/conv/internal"
)

const (
	MinUnixTimeString = internal.MinUnixTimeString
	MinUnixStringTime = internal.MinUnixStringTime
	MinUnixTimeAny    = internal.MinUnixTimeAny
)

const DefaultMinUnixScene = internal.DefaultMinUnixScene

func MinUnixScene(scene ...internal.MinUnixSceneType) (res internal.MinUnixSceneType) {
	for _, v := range scene {
		res |= v
	}
	return
}

type NilValuePolicy = internal.NilValuePolicy

const (
	NilValuePolicyIgnore = internal.NilValuePolicyIgnore
	NilValuePolicyZero   = internal.NilValuePolicyZero
)
