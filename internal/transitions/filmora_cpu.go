package transitions

import (
	"fmt"
	"time"
)

// FilmoraEffect định nghĩa các hiệu ứng đặc trưng của Filmora (CPU-only)
type FilmoraEffect string

const (
	FilmoraGlitch       FilmoraEffect = "Glitch"
	FilmoraFilmBurn     FilmoraEffect = "FilmBurn"
	FilmoraPageCurl     FilmoraEffect = "PageCurl"
	FilmoraKaleidoscope FilmoraEffect = "Kaleidoscope"
)

// BuildFilmoraCPUFilter tạo hiệu ứng Filmora bằng CPU-native filters
// Hàm này TƯƠNG THÍCH 100% với code cũ của bạn
func BuildFilmoraCPUFilter(inputALabel, inputBLabel, outLabel string, effect FilmoraEffect, duration time.Duration, offset time.Duration) string {
	durationSec := duration.Seconds()
	offsetSec := offset.Seconds()

	// Chuẩn hóa đầu vào giống như xfade
	normalize := fmt.Sprintf(
		"[%s]scale=1920:1080,fps=30,format=yuv420p,settb=AVTB[v0];"+
			"[%s]scale=1920:1080,fps=30,format=yuv420p,settb=AVTB[v1];",
		inputALabel, inputBLabel,
	)

	switch effect {
	case FilmoraGlitch:
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=custom:duration=%.3f:offset=%.3f:"+
				"expr='if(lt(random(X+Y*T), 0.15), B, A)'[vt];"+
				"[vt]geq=r='r(X,Y)':g='g(X-mod(X,15),Y)':b='b(X,Y)'[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)

	case FilmoraFilmBurn:
		return normalize + fmt.Sprintf(
			"color=c=orange:s=1920x1080:d=%.3f,format=yuv420p[burn];"+
				"[v0][burn]blend=all_mode=addition:all_opacity=0.3[v0b];"+
				"[v0b][v1]xfade=transition=dissolve:duration=%.3f:offset=%.3f[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, durationSec, offsetSec, outLabel, durationSec,
		)

	case FilmoraPageCurl:
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=diagtr:duration=%.3f:offset=%.3f[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)

	case FilmoraKaleidoscope:
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=custom:duration=%.3f:offset=%.3f:"+
				"expr='if(gt(mod(X, 100), 50), B, A)'[vt];"+
				"[vt]split[vt1][vt2];[vt2]vflip[vt2f];[vt1][vt2f]blend=all_mode=average[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)

	default:
		// Fallback về dissolve
		return normalize + fmt.Sprintf(
			"[v0][v1]xfade=transition=dissolve:duration=%.3f:offset=%.3f[%s];"+
				"[0:a][1:a]acrossfade=d=%.3f[outa]",
			durationSec, offsetSec, outLabel, durationSec,
		)
	}
}

// GetFilmoraEffects trả về danh sách hiệu ứng Filmora
func GetFilmoraEffects() []FilmoraEffect {
	return []FilmoraEffect{
		FilmoraGlitch,
		FilmoraFilmBurn,
		FilmoraPageCurl,
		FilmoraKaleidoscope,
	}
}