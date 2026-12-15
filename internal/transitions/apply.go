package transitions

import (
	"fmt"
	"time"
)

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