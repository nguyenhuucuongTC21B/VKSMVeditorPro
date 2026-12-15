package transitions

import (
	"fmt"
	"os/exec"
	"time"
)

// TransitionManager quản lý việc áp dụng transitions
type TransitionManager struct {
	ffmpegPath string
}

// NewTransitionManager tạo manager mới
func NewTransitionManager(ffmpegPath string) *TransitionManager {
	return &TransitionManager{ffmpegPath: ffmpegPath}
}

// ApplyTransition áp dụng transition giữa 2 video
// Hàm này TƯƠNG THÍCH 100% với code cũ của bạn
func (tm *TransitionManager) ApplyTransition(inputA, inputB, output string, transitionType string, duration, offset time.Duration) error {
	var filterComplex string

	// Kiểm tra xem có phải là FFmpeg xfade không
	if xfadeType, ok := tm.isXFade(transitionType); ok {
		filterComplex = BuildXFadeFilter("0:v", "1:v", "outv", xfadeType, duration, offset)
	} else if filmoraEffect, ok := tm.isFilmora(transitionType); ok {
		filterComplex = BuildFilmoraCPUFilter("0:v", "1:v", "outv", filmoraEffect, duration, offset)
	} else {
		return fmt.Errorf("không hỗ trợ transition type: %s", transitionType)
	}

	cmd := exec.Command(tm.ffmpegPath,
		"-y",
		"-i", inputA,
		"-i", inputB,
		"-filter_complex", filterComplex,
		"-map", "[outv]",
		"-map", "[outa]",
		"-c:v", "libx264",
		"-preset", "fast",
		"-crf", "23",
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart",
		output,
	)

	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFmpeg thất bại: %v\nLog: %s", err, string(outputBytes))
	}

	return nil
}

// isXFade kiểm tra xem transitionType có phải là xfade không
func (tm *TransitionManager) isXFade(transitionType string) (TransitionType, bool) {
	for _, t := range GetXFadeTransitions() {
		if string(t) == transitionType {
			return t, true
		}
	}
	return "", false
}

// isFilmora kiểm tra xem transitionType có phải là Filmora effect không
func (tm *TransitionManager) isFilmora(transitionType string) (FilmoraEffect, bool) {
	for _, e := range GetFilmoraEffects() {
		if string(e) == transitionType {
			return e, true
		}
	}
	return "", false
}