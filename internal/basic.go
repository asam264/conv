package internal

import (
	"unsafe"

	"github.com/asam264/conv/internal/ptr"
)

type basicConverter struct {
	*convertType
	cvtOp ptr.CvtOp
}

func newBasicConverter(typ *convertType) converter {
	if cvtOp := ptr.GetCvtOp(typ.srcTyp, typ.dstTyp, typ.option.StrBytesZeroCopy); cvtOp != nil {
		return &basicConverter{convertType: typ, cvtOp: cvtOp}
	}
	return nil
}

func (g *basicConverter) convert(dPtr, sPtr unsafe.Pointer) bool {
	g.cvtOp(sPtr, dPtr)
	return true
}
