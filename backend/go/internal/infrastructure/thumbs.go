package infrastructure

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	_ "image/jpeg" // декодер jpeg для image.Decode (сниффинг магических байт)
	_ "image/png"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // декодер webp (sharp в NestJS тоже умеет webp)
)

// ImageThumbs — превью 320×240 «inside» → PNG (паритет sharp/ImageIO у остальных).
type ImageThumbs struct{}

const (
	thumbMaxW = 320
	thumbMaxH = 240
)

// ErrUnsupportedImage — не смогли декодировать байты как изображение.
var ErrUnsupportedImage = errors.New("unsupported image format")

// Thumbnail — fit=inside только уменьшает; результат PNG.
func (ImageThumbs) Thumbnail(source []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(source))
	if err != nil {
		return nil, ErrUnsupportedImage
	}
	w := src.Bounds().Dx()
	h := src.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return nil, ErrUnsupportedImage
	}
	scale := float64(thumbMaxW) / float64(w)
	if s := float64(thumbMaxH) / float64(h); s < scale {
		scale = s
	}
	if scale > 1 {
		scale = 1
	}
	tw := int(float64(w)*scale + 0.5)
	th := int(float64(h)*scale + 0.5)
	if tw < 1 {
		tw = 1
	}
	if th < 1 {
		th = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, tw, th))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
