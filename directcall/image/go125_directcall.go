// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package image

import (
	q "image"

	"github.com/goplus/ixgo/reg"
	color "image/color"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("image", map[string]reg.DirectCallAdapter{
		"(*Alpha).AlphaAt":              method_ptr_Alpha_AlphaAt,
		"(*Alpha).At":                   method_ptr_Alpha_At,
		"(*Alpha).Bounds":               method_ptr_Alpha_Bounds,
		"(*Alpha).ColorModel":           method_ptr_Alpha_ColorModel,
		"(*Alpha).Opaque":               method_ptr_Alpha_Opaque,
		"(*Alpha).PixOffset":            method_ptr_Alpha_PixOffset,
		"(*Alpha).RGBA64At":             method_ptr_Alpha_RGBA64At,
		"(*Alpha).Set":                  method_ptr_Alpha_Set,
		"(*Alpha).SetAlpha":             method_ptr_Alpha_SetAlpha,
		"(*Alpha).SetRGBA64":            method_ptr_Alpha_SetRGBA64,
		"(*Alpha).SubImage":             method_ptr_Alpha_SubImage,
		"(*Alpha16).Alpha16At":          method_ptr_Alpha16_Alpha16At,
		"(*Alpha16).At":                 method_ptr_Alpha16_At,
		"(*Alpha16).Bounds":             method_ptr_Alpha16_Bounds,
		"(*Alpha16).ColorModel":         method_ptr_Alpha16_ColorModel,
		"(*Alpha16).Opaque":             method_ptr_Alpha16_Opaque,
		"(*Alpha16).PixOffset":          method_ptr_Alpha16_PixOffset,
		"(*Alpha16).RGBA64At":           method_ptr_Alpha16_RGBA64At,
		"(*Alpha16).Set":                method_ptr_Alpha16_Set,
		"(*Alpha16).SetAlpha16":         method_ptr_Alpha16_SetAlpha16,
		"(*Alpha16).SetRGBA64":          method_ptr_Alpha16_SetRGBA64,
		"(*Alpha16).SubImage":           method_ptr_Alpha16_SubImage,
		"(*CMYK).At":                    method_ptr_CMYK_At,
		"(*CMYK).Bounds":                method_ptr_CMYK_Bounds,
		"(*CMYK).CMYKAt":                method_ptr_CMYK_CMYKAt,
		"(*CMYK).ColorModel":            method_ptr_CMYK_ColorModel,
		"(*CMYK).Opaque":                method_ptr_CMYK_Opaque,
		"(*CMYK).PixOffset":             method_ptr_CMYK_PixOffset,
		"(*CMYK).RGBA64At":              method_ptr_CMYK_RGBA64At,
		"(*CMYK).Set":                   method_ptr_CMYK_Set,
		"(*CMYK).SetCMYK":               method_ptr_CMYK_SetCMYK,
		"(*CMYK).SetRGBA64":             method_ptr_CMYK_SetRGBA64,
		"(*CMYK).SubImage":              method_ptr_CMYK_SubImage,
		"(*Gray).At":                    method_ptr_Gray_At,
		"(*Gray).Bounds":                method_ptr_Gray_Bounds,
		"(*Gray).ColorModel":            method_ptr_Gray_ColorModel,
		"(*Gray).GrayAt":                method_ptr_Gray_GrayAt,
		"(*Gray).Opaque":                method_ptr_Gray_Opaque,
		"(*Gray).PixOffset":             method_ptr_Gray_PixOffset,
		"(*Gray).RGBA64At":              method_ptr_Gray_RGBA64At,
		"(*Gray).Set":                   method_ptr_Gray_Set,
		"(*Gray).SetGray":               method_ptr_Gray_SetGray,
		"(*Gray).SetRGBA64":             method_ptr_Gray_SetRGBA64,
		"(*Gray).SubImage":              method_ptr_Gray_SubImage,
		"(*Gray16).At":                  method_ptr_Gray16_At,
		"(*Gray16).Bounds":              method_ptr_Gray16_Bounds,
		"(*Gray16).ColorModel":          method_ptr_Gray16_ColorModel,
		"(*Gray16).Gray16At":            method_ptr_Gray16_Gray16At,
		"(*Gray16).Opaque":              method_ptr_Gray16_Opaque,
		"(*Gray16).PixOffset":           method_ptr_Gray16_PixOffset,
		"(*Gray16).RGBA64At":            method_ptr_Gray16_RGBA64At,
		"(*Gray16).Set":                 method_ptr_Gray16_Set,
		"(*Gray16).SetGray16":           method_ptr_Gray16_SetGray16,
		"(*Gray16).SetRGBA64":           method_ptr_Gray16_SetRGBA64,
		"(*Gray16).SubImage":            method_ptr_Gray16_SubImage,
		"(*NRGBA).At":                   method_ptr_NRGBA_At,
		"(*NRGBA).Bounds":               method_ptr_NRGBA_Bounds,
		"(*NRGBA).ColorModel":           method_ptr_NRGBA_ColorModel,
		"(*NRGBA).NRGBAAt":              method_ptr_NRGBA_NRGBAAt,
		"(*NRGBA).Opaque":               method_ptr_NRGBA_Opaque,
		"(*NRGBA).PixOffset":            method_ptr_NRGBA_PixOffset,
		"(*NRGBA).RGBA64At":             method_ptr_NRGBA_RGBA64At,
		"(*NRGBA).Set":                  method_ptr_NRGBA_Set,
		"(*NRGBA).SetNRGBA":             method_ptr_NRGBA_SetNRGBA,
		"(*NRGBA).SetRGBA64":            method_ptr_NRGBA_SetRGBA64,
		"(*NRGBA).SubImage":             method_ptr_NRGBA_SubImage,
		"(*NRGBA64).At":                 method_ptr_NRGBA64_At,
		"(*NRGBA64).Bounds":             method_ptr_NRGBA64_Bounds,
		"(*NRGBA64).ColorModel":         method_ptr_NRGBA64_ColorModel,
		"(*NRGBA64).NRGBA64At":          method_ptr_NRGBA64_NRGBA64At,
		"(*NRGBA64).Opaque":             method_ptr_NRGBA64_Opaque,
		"(*NRGBA64).PixOffset":          method_ptr_NRGBA64_PixOffset,
		"(*NRGBA64).RGBA64At":           method_ptr_NRGBA64_RGBA64At,
		"(*NRGBA64).Set":                method_ptr_NRGBA64_Set,
		"(*NRGBA64).SetNRGBA64":         method_ptr_NRGBA64_SetNRGBA64,
		"(*NRGBA64).SetRGBA64":          method_ptr_NRGBA64_SetRGBA64,
		"(*NRGBA64).SubImage":           method_ptr_NRGBA64_SubImage,
		"(*NYCbCrA).AOffset":            method_ptr_NYCbCrA_AOffset,
		"(*NYCbCrA).At":                 method_ptr_NYCbCrA_At,
		"(*NYCbCrA).ColorModel":         method_ptr_NYCbCrA_ColorModel,
		"(*NYCbCrA).NYCbCrAAt":          method_ptr_NYCbCrA_NYCbCrAAt,
		"(*NYCbCrA).Opaque":             method_ptr_NYCbCrA_Opaque,
		"(*NYCbCrA).RGBA64At":           method_ptr_NYCbCrA_RGBA64At,
		"(*NYCbCrA).SubImage":           method_ptr_NYCbCrA_SubImage,
		"(*Paletted).At":                method_ptr_Paletted_At,
		"(*Paletted).Bounds":            method_ptr_Paletted_Bounds,
		"(*Paletted).ColorIndexAt":      method_ptr_Paletted_ColorIndexAt,
		"(*Paletted).ColorModel":        method_ptr_Paletted_ColorModel,
		"(*Paletted).Opaque":            method_ptr_Paletted_Opaque,
		"(*Paletted).PixOffset":         method_ptr_Paletted_PixOffset,
		"(*Paletted).RGBA64At":          method_ptr_Paletted_RGBA64At,
		"(*Paletted).Set":               method_ptr_Paletted_Set,
		"(*Paletted).SetColorIndex":     method_ptr_Paletted_SetColorIndex,
		"(*Paletted).SetRGBA64":         method_ptr_Paletted_SetRGBA64,
		"(*Paletted).SubImage":          method_ptr_Paletted_SubImage,
		"(*Point).Add":                  method_ptr_Point_Add,
		"(*Point).Div":                  method_ptr_Point_Div,
		"(*Point).Eq":                   method_ptr_Point_Eq,
		"(*Point).In":                   method_ptr_Point_In,
		"(*Point).Mod":                  method_ptr_Point_Mod,
		"(*Point).Mul":                  method_ptr_Point_Mul,
		"(*Point).String":               method_ptr_Point_String,
		"(*Point).Sub":                  method_ptr_Point_Sub,
		"(*RGBA).At":                    method_ptr_RGBA_At,
		"(*RGBA).Bounds":                method_ptr_RGBA_Bounds,
		"(*RGBA).ColorModel":            method_ptr_RGBA_ColorModel,
		"(*RGBA).Opaque":                method_ptr_RGBA_Opaque,
		"(*RGBA).PixOffset":             method_ptr_RGBA_PixOffset,
		"(*RGBA).RGBA64At":              method_ptr_RGBA_RGBA64At,
		"(*RGBA).RGBAAt":                method_ptr_RGBA_RGBAAt,
		"(*RGBA).Set":                   method_ptr_RGBA_Set,
		"(*RGBA).SetRGBA":               method_ptr_RGBA_SetRGBA,
		"(*RGBA).SetRGBA64":             method_ptr_RGBA_SetRGBA64,
		"(*RGBA).SubImage":              method_ptr_RGBA_SubImage,
		"(*RGBA64).At":                  method_ptr_RGBA64_At,
		"(*RGBA64).Bounds":              method_ptr_RGBA64_Bounds,
		"(*RGBA64).ColorModel":          method_ptr_RGBA64_ColorModel,
		"(*RGBA64).Opaque":              method_ptr_RGBA64_Opaque,
		"(*RGBA64).PixOffset":           method_ptr_RGBA64_PixOffset,
		"(*RGBA64).RGBA64At":            method_ptr_RGBA64_RGBA64At,
		"(*RGBA64).Set":                 method_ptr_RGBA64_Set,
		"(*RGBA64).SetRGBA64":           method_ptr_RGBA64_SetRGBA64,
		"(*RGBA64).SubImage":            method_ptr_RGBA64_SubImage,
		"(*Rectangle).Add":              method_ptr_Rectangle_Add,
		"(*Rectangle).At":               method_ptr_Rectangle_At,
		"(*Rectangle).Bounds":           method_ptr_Rectangle_Bounds,
		"(*Rectangle).Canon":            method_ptr_Rectangle_Canon,
		"(*Rectangle).ColorModel":       method_ptr_Rectangle_ColorModel,
		"(*Rectangle).Dx":               method_ptr_Rectangle_Dx,
		"(*Rectangle).Dy":               method_ptr_Rectangle_Dy,
		"(*Rectangle).Empty":            method_ptr_Rectangle_Empty,
		"(*Rectangle).Eq":               method_ptr_Rectangle_Eq,
		"(*Rectangle).In":               method_ptr_Rectangle_In,
		"(*Rectangle).Inset":            method_ptr_Rectangle_Inset,
		"(*Rectangle).Intersect":        method_ptr_Rectangle_Intersect,
		"(*Rectangle).Overlaps":         method_ptr_Rectangle_Overlaps,
		"(*Rectangle).RGBA64At":         method_ptr_Rectangle_RGBA64At,
		"(*Rectangle).Size":             method_ptr_Rectangle_Size,
		"(*Rectangle).String":           method_ptr_Rectangle_String,
		"(*Rectangle).Sub":              method_ptr_Rectangle_Sub,
		"(*Rectangle).Union":            method_ptr_Rectangle_Union,
		"(*Uniform).At":                 method_ptr_Uniform_At,
		"(*Uniform).Bounds":             method_ptr_Uniform_Bounds,
		"(*Uniform).ColorModel":         method_ptr_Uniform_ColorModel,
		"(*Uniform).Convert":            method_ptr_Uniform_Convert,
		"(*Uniform).Opaque":             method_ptr_Uniform_Opaque,
		"(*Uniform).RGBA64At":           method_ptr_Uniform_RGBA64At,
		"(*YCbCr).At":                   method_ptr_YCbCr_At,
		"(*YCbCr).Bounds":               method_ptr_YCbCr_Bounds,
		"(*YCbCr).COffset":              method_ptr_YCbCr_COffset,
		"(*YCbCr).ColorModel":           method_ptr_YCbCr_ColorModel,
		"(*YCbCr).Opaque":               method_ptr_YCbCr_Opaque,
		"(*YCbCr).RGBA64At":             method_ptr_YCbCr_RGBA64At,
		"(*YCbCr).SubImage":             method_ptr_YCbCr_SubImage,
		"(*YCbCr).YCbCrAt":              method_ptr_YCbCr_YCbCrAt,
		"(*YCbCr).YOffset":              method_ptr_YCbCr_YOffset,
		"(*YCbCrSubsampleRatio).String": method_ptr_YCbCrSubsampleRatio_String,
		"(Point).Add":                   method_Point_Add,
		"(Point).Div":                   method_Point_Div,
		"(Point).Eq":                    method_Point_Eq,
		"(Point).In":                    method_Point_In,
		"(Point).Mod":                   method_Point_Mod,
		"(Point).Mul":                   method_Point_Mul,
		"(Point).String":                method_Point_String,
		"(Point).Sub":                   method_Point_Sub,
		"(Rectangle).Add":               method_Rectangle_Add,
		"(Rectangle).At":                method_Rectangle_At,
		"(Rectangle).Bounds":            method_Rectangle_Bounds,
		"(Rectangle).Canon":             method_Rectangle_Canon,
		"(Rectangle).ColorModel":        method_Rectangle_ColorModel,
		"(Rectangle).Dx":                method_Rectangle_Dx,
		"(Rectangle).Dy":                method_Rectangle_Dy,
		"(Rectangle).Empty":             method_Rectangle_Empty,
		"(Rectangle).Eq":                method_Rectangle_Eq,
		"(Rectangle).In":                method_Rectangle_In,
		"(Rectangle).Inset":             method_Rectangle_Inset,
		"(Rectangle).Intersect":         method_Rectangle_Intersect,
		"(Rectangle).Overlaps":          method_Rectangle_Overlaps,
		"(Rectangle).RGBA64At":          method_Rectangle_RGBA64At,
		"(Rectangle).Size":              method_Rectangle_Size,
		"(Rectangle).String":            method_Rectangle_String,
		"(Rectangle).Sub":               method_Rectangle_Sub,
		"(Rectangle).Union":             method_Rectangle_Union,
		"(YCbCrSubsampleRatio).String":  method_YCbCrSubsampleRatio_String,
		"NewAlpha":                      func_NewAlpha,
		"NewAlpha16":                    func_NewAlpha16,
		"NewCMYK":                       func_NewCMYK,
		"NewGray":                       func_NewGray,
		"NewGray16":                     func_NewGray16,
		"NewNRGBA":                      func_NewNRGBA,
		"NewNRGBA64":                    func_NewNRGBA64,
		"NewNYCbCrA":                    func_NewNYCbCrA,
		"NewPaletted":                   func_NewPaletted,
		"NewRGBA":                       func_NewRGBA,
		"NewRGBA64":                     func_NewRGBA64,
		"NewUniform":                    func_NewUniform,
		"NewYCbCr":                      func_NewYCbCr,
		"Pt":                            func_Pt,
		"Rect":                          func_Rect,
		"RegisterFormat":                func_RegisterFormat,
	})
}

func method_ptr_Alpha_AlphaAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).AlphaAt(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).At(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).Bounds(reg.DirectCallArg[*q.Alpha](ctx, 0)))
}

func method_ptr_Alpha_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).ColorModel(reg.DirectCallArg[*q.Alpha](ctx, 0)))
}

func method_ptr_Alpha_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).Opaque(reg.DirectCallArg[*q.Alpha](ctx, 0)))
}

func method_ptr_Alpha_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).PixOffset(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).RGBA64At(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha_Set(ctx reg.DirectCallContext) {
	(*q.Alpha).Set(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_Alpha_SetAlpha(ctx reg.DirectCallContext) {
	(*q.Alpha).SetAlpha(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Alpha](ctx, 3))
}

func method_ptr_Alpha_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.Alpha).SetRGBA64(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_Alpha_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha).SubImage(reg.DirectCallArg[*q.Alpha](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Alpha16_Alpha16At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).Alpha16At(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha16_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).At(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha16_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).Bounds(reg.DirectCallArg[*q.Alpha16](ctx, 0)))
}

func method_ptr_Alpha16_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).ColorModel(reg.DirectCallArg[*q.Alpha16](ctx, 0)))
}

func method_ptr_Alpha16_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).Opaque(reg.DirectCallArg[*q.Alpha16](ctx, 0)))
}

func method_ptr_Alpha16_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).PixOffset(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha16_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).RGBA64At(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Alpha16_Set(ctx reg.DirectCallContext) {
	(*q.Alpha16).Set(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_Alpha16_SetAlpha16(ctx reg.DirectCallContext) {
	(*q.Alpha16).SetAlpha16(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Alpha16](ctx, 3))
}

func method_ptr_Alpha16_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.Alpha16).SetRGBA64(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_Alpha16_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alpha16).SubImage(reg.DirectCallArg[*q.Alpha16](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_CMYK_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).At(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_CMYK_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).Bounds(reg.DirectCallArg[*q.CMYK](ctx, 0)))
}

func method_ptr_CMYK_CMYKAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).CMYKAt(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_CMYK_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).ColorModel(reg.DirectCallArg[*q.CMYK](ctx, 0)))
}

func method_ptr_CMYK_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).Opaque(reg.DirectCallArg[*q.CMYK](ctx, 0)))
}

func method_ptr_CMYK_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).PixOffset(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_CMYK_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).RGBA64At(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_CMYK_Set(ctx reg.DirectCallContext) {
	(*q.CMYK).Set(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_CMYK_SetCMYK(ctx reg.DirectCallContext) {
	(*q.CMYK).SetCMYK(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.CMYK](ctx, 3))
}

func method_ptr_CMYK_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.CMYK).SetRGBA64(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_CMYK_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CMYK).SubImage(reg.DirectCallArg[*q.CMYK](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Gray_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).At(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).Bounds(reg.DirectCallArg[*q.Gray](ctx, 0)))
}

func method_ptr_Gray_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).ColorModel(reg.DirectCallArg[*q.Gray](ctx, 0)))
}

func method_ptr_Gray_GrayAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).GrayAt(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).Opaque(reg.DirectCallArg[*q.Gray](ctx, 0)))
}

func method_ptr_Gray_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).PixOffset(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).RGBA64At(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray_Set(ctx reg.DirectCallContext) {
	(*q.Gray).Set(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_Gray_SetGray(ctx reg.DirectCallContext) {
	(*q.Gray).SetGray(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Gray](ctx, 3))
}

func method_ptr_Gray_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.Gray).SetRGBA64(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_Gray_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray).SubImage(reg.DirectCallArg[*q.Gray](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Gray16_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).At(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray16_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).Bounds(reg.DirectCallArg[*q.Gray16](ctx, 0)))
}

func method_ptr_Gray16_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).ColorModel(reg.DirectCallArg[*q.Gray16](ctx, 0)))
}

func method_ptr_Gray16_Gray16At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).Gray16At(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray16_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).Opaque(reg.DirectCallArg[*q.Gray16](ctx, 0)))
}

func method_ptr_Gray16_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).PixOffset(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray16_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).RGBA64At(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Gray16_Set(ctx reg.DirectCallContext) {
	(*q.Gray16).Set(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_Gray16_SetGray16(ctx reg.DirectCallContext) {
	(*q.Gray16).SetGray16(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Gray16](ctx, 3))
}

func method_ptr_Gray16_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.Gray16).SetRGBA64(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_Gray16_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Gray16).SubImage(reg.DirectCallArg[*q.Gray16](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_NRGBA_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).At(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).Bounds(reg.DirectCallArg[*q.NRGBA](ctx, 0)))
}

func method_ptr_NRGBA_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).ColorModel(reg.DirectCallArg[*q.NRGBA](ctx, 0)))
}

func method_ptr_NRGBA_NRGBAAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).NRGBAAt(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).Opaque(reg.DirectCallArg[*q.NRGBA](ctx, 0)))
}

func method_ptr_NRGBA_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).PixOffset(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).RGBA64At(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA_Set(ctx reg.DirectCallContext) {
	(*q.NRGBA).Set(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_NRGBA_SetNRGBA(ctx reg.DirectCallContext) {
	(*q.NRGBA).SetNRGBA(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.NRGBA](ctx, 3))
}

func method_ptr_NRGBA_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.NRGBA).SetRGBA64(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_NRGBA_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA).SubImage(reg.DirectCallArg[*q.NRGBA](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_NRGBA64_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).At(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA64_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).Bounds(reg.DirectCallArg[*q.NRGBA64](ctx, 0)))
}

func method_ptr_NRGBA64_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).ColorModel(reg.DirectCallArg[*q.NRGBA64](ctx, 0)))
}

func method_ptr_NRGBA64_NRGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).NRGBA64At(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA64_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).Opaque(reg.DirectCallArg[*q.NRGBA64](ctx, 0)))
}

func method_ptr_NRGBA64_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).PixOffset(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA64_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).RGBA64At(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NRGBA64_Set(ctx reg.DirectCallContext) {
	(*q.NRGBA64).Set(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_NRGBA64_SetNRGBA64(ctx reg.DirectCallContext) {
	(*q.NRGBA64).SetNRGBA64(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.NRGBA64](ctx, 3))
}

func method_ptr_NRGBA64_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.NRGBA64).SetRGBA64(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_NRGBA64_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NRGBA64).SubImage(reg.DirectCallArg[*q.NRGBA64](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_NYCbCrA_AOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NYCbCrA).AOffset(reg.DirectCallArg[*q.NYCbCrA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NYCbCrA_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NYCbCrA).At(reg.DirectCallArg[*q.NYCbCrA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NYCbCrA_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NYCbCrA).ColorModel(reg.DirectCallArg[*q.NYCbCrA](ctx, 0)))
}

func method_ptr_NYCbCrA_NYCbCrAAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NYCbCrA).NYCbCrAAt(reg.DirectCallArg[*q.NYCbCrA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NYCbCrA_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NYCbCrA).Opaque(reg.DirectCallArg[*q.NYCbCrA](ctx, 0)))
}

func method_ptr_NYCbCrA_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NYCbCrA).RGBA64At(reg.DirectCallArg[*q.NYCbCrA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_NYCbCrA_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NYCbCrA).SubImage(reg.DirectCallArg[*q.NYCbCrA](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func func_NewAlpha(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewAlpha(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewAlpha16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewAlpha16(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewCMYK(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCMYK(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewGray(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewGray(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewGray16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewGray16(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewNRGBA(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewNRGBA(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewNRGBA64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewNRGBA64(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewNYCbCrA(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewNYCbCrA(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.YCbCrSubsampleRatio](ctx, 1)))
}

func func_NewPaletted(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewPaletted(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[color.Palette](ctx, 1)))
}

func func_NewRGBA(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewRGBA(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewRGBA64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewRGBA64(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func func_NewUniform(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewUniform(reg.DirectCallArg[color.Color](ctx, 0)))
}

func func_NewYCbCr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewYCbCr(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.YCbCrSubsampleRatio](ctx, 1)))
}

func method_ptr_Paletted_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).At(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Paletted_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).Bounds(reg.DirectCallArg[*q.Paletted](ctx, 0)))
}

func method_ptr_Paletted_ColorIndexAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).ColorIndexAt(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Paletted_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).ColorModel(reg.DirectCallArg[*q.Paletted](ctx, 0)))
}

func method_ptr_Paletted_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).Opaque(reg.DirectCallArg[*q.Paletted](ctx, 0)))
}

func method_ptr_Paletted_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).PixOffset(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Paletted_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).RGBA64At(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Paletted_Set(ctx reg.DirectCallContext) {
	(*q.Paletted).Set(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_Paletted_SetColorIndex(ctx reg.DirectCallContext) {
	(*q.Paletted).SetColorIndex(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[uint8](ctx, 3))
}

func method_ptr_Paletted_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.Paletted).SetRGBA64(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_Paletted_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Paletted).SubImage(reg.DirectCallArg[*q.Paletted](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_Point_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.Add(reg.DirectCallArg[q.Point](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_ptr_Point_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).Add(reg.DirectCallArg[*q.Point](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_Point_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.Div(reg.DirectCallArg[q.Point](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Point_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).Div(reg.DirectCallArg[*q.Point](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_Point_Eq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.Eq(reg.DirectCallArg[q.Point](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_ptr_Point_Eq(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).Eq(reg.DirectCallArg[*q.Point](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_Point_In(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.In(reg.DirectCallArg[q.Point](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Point_In(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).In(reg.DirectCallArg[*q.Point](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_Point_Mod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.Mod(reg.DirectCallArg[q.Point](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Point_Mod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).Mod(reg.DirectCallArg[*q.Point](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_Point_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.Mul(reg.DirectCallArg[q.Point](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Point_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).Mul(reg.DirectCallArg[*q.Point](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_Point_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.String(reg.DirectCallArg[q.Point](ctx, 0)))
}

func method_ptr_Point_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).String(reg.DirectCallArg[*q.Point](ctx, 0)))
}

func method_Point_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Point.Sub(reg.DirectCallArg[q.Point](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_ptr_Point_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Point).Sub(reg.DirectCallArg[*q.Point](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func func_Pt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pt(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_RGBA_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).At(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_RGBA_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).Bounds(reg.DirectCallArg[*q.RGBA](ctx, 0)))
}

func method_ptr_RGBA_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).ColorModel(reg.DirectCallArg[*q.RGBA](ctx, 0)))
}

func method_ptr_RGBA_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).Opaque(reg.DirectCallArg[*q.RGBA](ctx, 0)))
}

func method_ptr_RGBA_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).PixOffset(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_RGBA_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).RGBA64At(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_RGBA_RGBAAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).RGBAAt(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_RGBA_Set(ctx reg.DirectCallContext) {
	(*q.RGBA).Set(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_RGBA_SetRGBA(ctx reg.DirectCallContext) {
	(*q.RGBA).SetRGBA(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA](ctx, 3))
}

func method_ptr_RGBA_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.RGBA).SetRGBA64(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_RGBA_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA).SubImage(reg.DirectCallArg[*q.RGBA](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_RGBA64_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA64).At(reg.DirectCallArg[*q.RGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_RGBA64_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA64).Bounds(reg.DirectCallArg[*q.RGBA64](ctx, 0)))
}

func method_ptr_RGBA64_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA64).ColorModel(reg.DirectCallArg[*q.RGBA64](ctx, 0)))
}

func method_ptr_RGBA64_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA64).Opaque(reg.DirectCallArg[*q.RGBA64](ctx, 0)))
}

func method_ptr_RGBA64_PixOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA64).PixOffset(reg.DirectCallArg[*q.RGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_RGBA64_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA64).RGBA64At(reg.DirectCallArg[*q.RGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_RGBA64_Set(ctx reg.DirectCallContext) {
	(*q.RGBA64).Set(reg.DirectCallArg[*q.RGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.Color](ctx, 3))
}

func method_ptr_RGBA64_SetRGBA64(ctx reg.DirectCallContext) {
	(*q.RGBA64).SetRGBA64(reg.DirectCallArg[*q.RGBA64](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[color.RGBA64](ctx, 3))
}

func method_ptr_RGBA64_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RGBA64).SubImage(reg.DirectCallArg[*q.RGBA64](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func func_Rect(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rect(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_Rectangle_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Add(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_ptr_Rectangle_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Add(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_Rectangle_At(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.At(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Rectangle_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).At(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_Rectangle_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Bounds(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Bounds(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_Canon(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Canon(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_Canon(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Canon(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.ColorModel(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).ColorModel(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_Dx(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Dx(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_Dx(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Dx(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_Dy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Dy(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_Dy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Dy(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_Empty(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Empty(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_Empty(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Empty(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_Eq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Eq(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Rectangle_Eq(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Eq(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_Rectangle_In(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.In(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Rectangle_In(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).In(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_Rectangle_Inset(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Inset(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Rectangle_Inset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Inset(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_Rectangle_Intersect(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Intersect(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Rectangle_Intersect(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Intersect(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_Rectangle_Overlaps(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Overlaps(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Rectangle_Overlaps(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Overlaps(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_Rectangle_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.RGBA64At(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Rectangle_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).RGBA64At(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_Rectangle_Size(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Size(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Size(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.String(reg.DirectCallArg[q.Rectangle](ctx, 0)))
}

func method_ptr_Rectangle_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).String(reg.DirectCallArg[*q.Rectangle](ctx, 0)))
}

func method_Rectangle_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Sub(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_ptr_Rectangle_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Sub(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[q.Point](ctx, 1)))
}

func method_Rectangle_Union(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rectangle.Union(reg.DirectCallArg[q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_Rectangle_Union(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rectangle).Union(reg.DirectCallArg[*q.Rectangle](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func func_RegisterFormat(ctx reg.DirectCallContext) {
	q.RegisterFormat(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(io.Reader) (q.Image, error)](ctx, 2), reg.DirectCallArg[func(io.Reader) (q.Config, error)](ctx, 3))
}

func method_ptr_Uniform_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uniform).At(reg.DirectCallArg[*q.Uniform](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Uniform_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uniform).Bounds(reg.DirectCallArg[*q.Uniform](ctx, 0)))
}

func method_ptr_Uniform_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uniform).ColorModel(reg.DirectCallArg[*q.Uniform](ctx, 0)))
}

func method_ptr_Uniform_Convert(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uniform).Convert(reg.DirectCallArg[*q.Uniform](ctx, 0), reg.DirectCallArg[color.Color](ctx, 1)))
}

func method_ptr_Uniform_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uniform).Opaque(reg.DirectCallArg[*q.Uniform](ctx, 0)))
}

func method_ptr_Uniform_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uniform).RGBA64At(reg.DirectCallArg[*q.Uniform](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_YCbCr_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).At(reg.DirectCallArg[*q.YCbCr](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_YCbCr_Bounds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).Bounds(reg.DirectCallArg[*q.YCbCr](ctx, 0)))
}

func method_ptr_YCbCr_COffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).COffset(reg.DirectCallArg[*q.YCbCr](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_YCbCr_ColorModel(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).ColorModel(reg.DirectCallArg[*q.YCbCr](ctx, 0)))
}

func method_ptr_YCbCr_Opaque(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).Opaque(reg.DirectCallArg[*q.YCbCr](ctx, 0)))
}

func method_ptr_YCbCr_RGBA64At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).RGBA64At(reg.DirectCallArg[*q.YCbCr](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_YCbCr_SubImage(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).SubImage(reg.DirectCallArg[*q.YCbCr](ctx, 0), reg.DirectCallArg[q.Rectangle](ctx, 1)))
}

func method_ptr_YCbCr_YCbCrAt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).YCbCrAt(reg.DirectCallArg[*q.YCbCr](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_YCbCr_YOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCr).YOffset(reg.DirectCallArg[*q.YCbCr](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_YCbCrSubsampleRatio_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.YCbCrSubsampleRatio.String(reg.DirectCallArg[q.YCbCrSubsampleRatio](ctx, 0)))
}

func method_ptr_YCbCrSubsampleRatio_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.YCbCrSubsampleRatio).String(reg.DirectCallArg[*q.YCbCrSubsampleRatio](ctx, 0)))
}
