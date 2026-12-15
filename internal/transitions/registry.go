package transitions

// TransitionInfo mô tả một hiệu ứng chuyển cảnh cho UI
type TransitionInfo struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

// Registry chứa 62 hiệu ứng chuyển cảnh (17 cũ + 45 mới)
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

// IsXFade kiểm tra có phải hiệu ứng xfade của FFmpeg không
func IsXFade(t string) bool {
	if t == "none" || t == "crossfade" || t == "dissolve" || t == "fadeblack" {
		return false // Các loại này dùng Go pixel manipulation
	}
	return IsValid(t)
}