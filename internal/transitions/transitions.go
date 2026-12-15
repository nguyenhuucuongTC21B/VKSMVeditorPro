package transitions

import (
	"fmt"
	"time"
)

// TransitionInfo mô tả một hiệu ứng chuyển cảnh cho UI
type TransitionInfo struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

// Registry chứa 62 hiệu ứng chuyển cảnh
var Registry = []TransitionInfo{
	// === CƠ BẢN (4) ===
	{"none", "— Không có —"},
	{"crossfade", "Hòa mềm (Crossfade)"},
	{"dissolve", "Tan biến (Dissolve)"},
	{"fadeblack", "Qua đen (Fade qua đen)"},

	// === WIPES - QUÉT (8) ===
	{"wipeleft", "Quét sang trái"},
	{"wiperight", "Quét sang phải"},
	{"wipeup", "Quét lên"},
	{"wipedown", "Quét xuống"},
	{"wipetl", "Quét chéo trên-trái"},
	{"wipetr", "Quét chéo trên-phải"},
	{"wipebl", "Quét chéo dưới-trái"},
	{"wipebr", "Quét chéo dưới-phải"},

	// === SLIDES - TRƯỢT (8) ===
	{"slideleft", "Trượt sang trái"},
	{"slideright", "Trượt sang phải"},
	{"slideup", "Trượt lên"},
	{"slidedown", "Trượt xuống"},
	{"smoothleft", "Trượt mượt trái"},
	{"smoothright", "Trượt mượt phải"},
	{"smoothup", "Trượt mượt lên"},
	{"smoothdown", "Trượt mượt xuống"},

	// === PUSH/REVEAL - ĐẨY/LỘ (8) ===
	{"coverleft", "Đẩy sang trái"},
	{"coverright", "Đẩy sang phải"},
	{"coverup", "Đẩy lên"},
	{"coverdown", "Đẩy xuống"},
	{"revealleft", "Lộ sang trái"},
	{"revealright", "Lộ sang phải"},
	{"revealup", "Lộ lên"},
	{"revealdown", "Lộ xuống"},

	// === DIAGONALS - CHÉO (4) ===
	{"diagtl", "Chéo trên-trái"},
	{"diagtr", "Chéo trên-phải"},
	{"diagbl", "Chéo dưới-trái"},
	{"diagbr", "Chéo dưới-phải"},

	// === SHAPES - HÌNH HỌC (9) ===
	{"circleopen", "Tròn mở"},
	{"circleclose", "Tròn đóng"},
	{"circlecrop", "Tròn cắt"},
	{"rectcrop", "Vuông cắt"},
	{"vertopen", "Dọc mở"},
	{"vertclose", "Dọc đóng"},
	{"horzopen", "Ngang mở"},
	{"horzclose", "Ngang đóng"},
	{"radial", "Tia mặt trời"},

	// === SLICES & WIND - CẮT & CUỐN (8) ===
	{"hlslice", "Cắt ngang trái"},
	{"hrslice", "Cắt ngang phải"},
	{"vuslice", "Cắt dọc lên"},
	{"vdslice", "Cắt dọc xuống"},
	{"hlwind", "Gió trái"},
	{"hrwind", "Gió phải"},
	{"vuwind", "Gió lên"},
	{"vdwind", "Gió xuống"},

	// === SPECIAL - ĐẶC BIỆT (9) ===
	{"squeezev", "Nén dọc"},
	{"squeezeh", "Nén ngang"},
	{"zoomin", "Phóng to"},
	{"pixelize", "Răng cưa"},
	{"hblur", "Mờ ngang"},
	{"fadegrays", "Qua xám"},
	{"fadefast", "Mờ nhanh"},
	{"fadeslow", "Mờ chậm"},
	{"distance", "Khoảng cách"},

	// === FILMORA-STYLE (4) ===
	{"glitch", "Glitch lỗi"},
	{"filmburn", "Cháy phim"},
	{"pagecurl", "Lật trang 3D"},
	{"kaleidoscope", "Kính vạn hoa"},
}

// GetAllTransitions trả về toàn bộ danh sách hiệu ứng
func GetAllTransitions() []TransitionInfo {
	return Registry
}

// IsValid kiểm tra type có hợp lệ không
func IsValid(t string) bool {
	for _, info := range Registry {
		if info.Type == t {
			return true
		}
	}
	return false
}

// BuildXFadeFilter tạo chuỗi filter_complex cho FFmpeg xfade
func BuildXFadeFilter(
	inputALabel, inputBLabel, outLabel string,
	tType string,
	duration time.Duration,
	offset time.Duration,
) string {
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

// BuildFilmoraFilter tạo hiệu ứng Filmora-style bằng CPU filters
func BuildFilmoraFilter(
	inputALabel, inputBLabel, outLabel string,
	effect string,
	duration time.Duration,
	offset time.Duration,
) string {
	durationSec := duration.Seconds()
	offsetSec := offset.Seconds()

	normalize := fmt.Sprintf(
		"[%s]scale=1920:1080,fps=30,format=yuv420p,settb=AVTB[v0];"+
			"[%s]scale=1920:1080,fps=30,format=yuv420p,settb=AVTB[v1];",
		inputALabel, inputBLabel,
	)

	switch effect {
	case "glitch":
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=custom:duration=%.3f:offset=%.3f:"+
				"expr='if(lt(random(X+Y*T), 0.15), B, A)'[vt];"+
				"[vt]geq=r='r(X,Y)':g='g(X-mod(X,15),Y)':b='b(X,Y)'[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)

	case "filmburn":
		return normalize + fmt.Sprintf(
			"color=c=orange:s=1920x1080:d=%.3f,format=yuv420p[burn];"+
				"[v0][burn]blend=all_mode=addition:all_opacity=0.3[v0b];"+
				"[v0b][v1]xfade=transition=dissolve:duration=%.3f:offset=%.3f[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, durationSec, offsetSec, outLabel, durationSec,
		)

	case "pagecurl":
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=diagtr:duration=%.3f:offset=%.3f[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)

	case "kaleidoscope":
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=custom:duration=%.3f:offset=%.3f:"+
				"expr='if(gt(mod(X, 100), 50), B, A)'[vt];"+
				"[vt]split[vt1][vt2];[vt2]vflip[vt2f];[vt1][vt2f]blend=all_mode=average[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)

	default:
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=dissolve:duration=%.3f:offset=%.3f[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)
	}
}