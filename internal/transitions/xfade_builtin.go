package transitions

import (
	"fmt"
	"time"
)

// TransitionType định nghĩa tên các hiệu ứng chuyển cảnh
type TransitionType string

// Danh sách 58 hiệu ứng xfade có sẵn của FFmpeg
// Bạn có thể thêm bất kỳ tên nào từ danh sách này vào UI
const (
	// Fades (Mờ)
	XFadeFade        TransitionType = "fade"
	XFadeFadeBlack   TransitionType = "fadeblack"
	XFadeFadeWhite   TransitionType = "fadewhite"
	XFadeFadeGrays   TransitionType = "fadegrays"
	XFadeFadeFast    TransitionType = "fadefast"
	XFadeFadeSlow    TransitionType = "fadeslow"
	XFadeDissolve    TransitionType = "dissolve"
	XFadeDistance    TransitionType = "distance"

	// Wipes (Quét)
	XFadeWipeLeft    TransitionType = "wipeleft"
	XFadeWipeRight   TransitionType = "wiperight"
	XFadeWipeUp      TransitionType = "wipeup"
	XFadeWipeDown    TransitionType = "wipedown"
	XFadeWipeTL      TransitionType = "wipetl"
	XFadeWipeTR      TransitionType = "wipetr"
	XFadeWipeBL      TransitionType = "wipebl"
	XFadeWipeBR      TransitionType = "wipebr"

	// Slides (Trượt)
	XFadeSlideLeft   TransitionType = "slideleft"
	XFadeSlideRight  TransitionType = "slideright"
	XFadeSlideUp     TransitionType = "slideup"
	XFadeSlideDown   TransitionType = "slidedown"
	XFadeSmoothLeft  TransitionType = "smoothleft"
	XFadeSmoothRight TransitionType = "smoothright"
	XFadeSmoothUp    TransitionType = "smoothup"
	XFadeSmoothDown  TransitionType = "smoothdown"

	// Diagonals (Chéo)
	XFadeDiagTL      TransitionType = "diagtl"
	XFadeDiagTR      TransitionType = "diagtr"
	XFadeDiagBL      TransitionType = "diagbl"
	XFadeDiagBR      TransitionType = "diagbr"

	// Shapes (Hình học)
	XFadeCircleOpen  TransitionType = "circleopen"
	XFadeCircleClose TransitionType = "circleclose"
	XFadeCircleCrop  TransitionType = "circlecrop"
	XFadeRectCrop    TransitionType = "rectcrop"
	XFadeVertOpen    TransitionType = "vertopen"
	XFadeVertClose   TransitionType = "vertclose"
	XFadeHorzOpen    TransitionType = "horzopen"
	XFadeHorzClose   TransitionType = "horzclose"
	XFadeRadial      TransitionType = "radial"

	// Slices & Wind (Cắt & Cuốn)
	XFadeHLSlice     TransitionType = "hlslice"
	XFadeHRSlice     TransitionType = "hrslice"
	XFadeVUSlice     TransitionType = "vuslice"
	XFadeVDSlice     TransitionType = "vdslice"
	XFadeHLWind      TransitionType = "hlwind"
	XFadeHRWind      TransitionType = "hrwind"
	XFadeVUWind      TransitionType = "vuwind"
	XFadeVDWind      TransitionType = "vdwind"

	// Covers/Reveals (Che phủ/Mở ra)
	XFadeCoverLeft   TransitionType = "coverleft"
	XFadeCoverRight  TransitionType = "coverright"
	XFadeCoverUp     TransitionType = "coverup"
	XFadeCoverDown   TransitionType = "coverdown"
	XFadeRevealLeft  TransitionType = "revealleft"
	XFadeRevealRight TransitionType = "revealright"
	XFadeRevealUp    TransitionType = "revealup"
	XFadeRevealDown  TransitionType = "revealdown"

	// Đặc biệt
	XFadeSqueezeV    TransitionType = "squeezev"
	XFadeSqueezeH    TransitionType = "squeezeh"
	XFadeZoomIn      TransitionType = "zoomin"
	XFadePixelize    TransitionType = "pixelize"
	XFadeHBlur       TransitionType = "hblur"
)

// BuildXFadeFilter tạo chuỗi filter_complex cho xfade
// Hàm này TƯƠNG THÍCH 100% với code cũ của bạn
func BuildXFadeFilter(inputALabel, inputBLabel, outLabel string, tType TransitionType, duration time.Duration, offset time.Duration) string {
	durationSec := duration.Seconds()
	offsetSec := offset.Seconds()

	return fmt.Sprintf(
		"[%s]scale=1920:1080,fps=30,format=yuv420p,settb=AVTB[v0];"+
			"[%s]scale=1920:1080,fps=30,format=yuv420p,settb=AVTB[v1];"+
			"[v0][v1]xfade=transition=%s:duration=%.3f:offset=%.3f[%s];"+
			"[0:a][1:a]acrossfade=d=%.3f[outa]",
		inputALabel, inputBLabel, tType, durationSec, offsetSec, outLabel, durationSec,
	)
}

// GetXFadeTransitions trả về danh sách tất cả transitions có sẵn
// Hàm này dùng để populate dropdown trong UI
func GetXFadeTransitions() []TransitionType {
	return []TransitionType{
		XFadeFade, XFadeFadeBlack, XFadeFadeWhite, XFadeFadeGrays,
		XFadeFadeFast, XFadeFadeSlow, XFadeDissolve, XFadeDistance,
		XFadeWipeLeft, XFadeWipeRight, XFadeWipeUp, XFadeWipeDown,
		XFadeWipeTL, XFadeWipeTR, XFadeWipeBL, XFadeWipeBR,
		XFadeSlideLeft, XFadeSlideRight, XFadeSlideUp, XFadeSlideDown,
		XFadeSmoothLeft, XFadeSmoothRight, XFadeSmoothUp, XFadeSmoothDown,
		XFadeDiagTL, XFadeDiagTR, XFadeDiagBL, XFadeDiagBR,
		XFadeCircleOpen, XFadeCircleClose, XFadeCircleCrop, XFadeRectCrop,
		XFadeVertOpen, XFadeVertClose, XFadeHorzOpen, XFadeHorzClose, XFadeRadial,
		XFadeHLSlice, XFadeHRSlice, XFadeVUSlice, XFadeVDSlice,
		XFadeHLWind, XFadeHRWind, XFadeVUWind, XFadeVDWind,
		XFadeCoverLeft, XFadeCoverRight, XFadeCoverUp, XFadeCoverDown,
		XFadeRevealLeft, XFadeRevealRight, XFadeRevealUp, XFadeRevealDown,
		XFadeSqueezeV, XFadeSqueezeH, XFadeZoomIn, XFadePixelize, XFadeHBlur,
	}
}