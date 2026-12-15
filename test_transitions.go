//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"vkseditorpro/internal/tools"
	"vkseditorpro/internal/transitions"
)

func main() {
	fmt.Println("=== Test Transitions ===")

	// Kiểm tra FFmpeg
	ffmpegPath := tools.FFmpegBin()
	fmt.Printf("FFmpeg path: %s\n", ffmpegPath)

	// Tạo 2 video test
	createTestVideo(ffmpegPath, "test_A.mp4", "red")
	createTestVideo(ffmpegPath, "test_B.mp4", "blue")

	// Test transition
	tm := transitions.NewTransitionManager(ffmpegPath)
	err := tm.ApplyTransition(
		"test_A.mp4",
		"test_B.mp4",
		"test_output.mp4",
		string(transitions.XFadeWipeLeft), // Thử hiệu ứng WipeLeft
		1*time.Second,
		2*time.Second,
	)

	if err != nil {
		log.Fatalf("Lỗi: %v", err)
	}

	fmt.Println("✅ Thành công! File output: test_output.mp4")
}

func createTestVideo(ffPath, filename, color string) {
	if _, err := os.Stat(filename); err == nil {
		return
	}
	cmd := exec.Command(ffPath,
		"-y", "-f", "lavfi", "-i", fmt.Sprintf("color=c=%s:s=1920x1080:r=30:d=3", color),
		"-c:v", "libx264", "-pix_fmt", "yuv420p", filename,
	)
	cmd.Run()
}