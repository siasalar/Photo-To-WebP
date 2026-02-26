package converter

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func testImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(x % 256),
				G: uint8(y % 256),
				B: uint8((x + y) % 256),
				A: 255,
			})
		}
	}
	return img
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func encodeJPEG(img image.Image) []byte {
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	return buf.Bytes()
}

func encodeGIF(img image.Image) []byte {
	var buf bytes.Buffer
	gif.Encode(&buf, img, nil)
	return buf.Bytes()
}

func TestToWebP_PNG(t *testing.T) {
	data := encodePNG(testImage(100, 100))
	result, err := ToWebP(data, 80, false)
	if err != nil {
		t.Fatalf("ToWebP(PNG) error: %v", err)
	}
	assertValidWebP(t, result)
}

func TestToWebP_JPEG(t *testing.T) {
	data := encodeJPEG(testImage(100, 100))
	result, err := ToWebP(data, 80, false)
	if err != nil {
		t.Fatalf("ToWebP(JPEG) error: %v", err)
	}
	assertValidWebP(t, result)
}

func TestToWebP_GIF(t *testing.T) {
	data := encodeGIF(testImage(50, 50))
	result, err := ToWebP(data, 80, false)
	if err != nil {
		t.Fatalf("ToWebP(GIF) error: %v", err)
	}
	assertValidWebP(t, result)
}

func TestToWebP_Lossless(t *testing.T) {
	data := encodePNG(testImage(50, 50))
	result, err := ToWebP(data, 100, true)
	if err != nil {
		t.Fatalf("ToWebP(lossless) error: %v", err)
	}
	assertValidWebP(t, result)
}

func TestToWebP_QualityRange(t *testing.T) {
	data := encodePNG(testImage(50, 50))

	for _, q := range []int{1, 25, 50, 75, 100} {
		t.Run("quality_"+string(rune('0'+q/10))+string(rune('0'+q%10)), func(t *testing.T) {
			result, err := ToWebP(data, q, false)
			if err != nil {
				t.Fatalf("ToWebP(quality=%d) error: %v", q, err)
			}
			assertValidWebP(t, result)
		})
	}
}

func TestToWebP_InvalidInput(t *testing.T) {
	_, err := ToWebP([]byte("not an image"), 80, false)
	if err == nil {
		t.Fatal("expected error for invalid input, got nil")
	}
}

func TestToWebP_EmptyInput(t *testing.T) {
	_, err := ToWebP([]byte{}, 80, false)
	if err == nil {
		t.Fatal("expected error for empty input, got nil")
	}
}

func assertValidWebP(t *testing.T, data []byte) {
	t.Helper()
	if len(data) < 12 {
		t.Fatal("result too small to be a valid WebP file")
	}
	if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		t.Fatalf("invalid WebP header: got %q...%q", data[0:4], data[8:12])
	}
}

func BenchmarkToWebP_Small(b *testing.B) {
	data := encodePNG(testImage(100, 100))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ToWebP(data, 80, false); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkToWebP_Large(b *testing.B) {
	data := encodePNG(testImage(1920, 1080))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ToWebP(data, 80, false); err != nil {
			b.Fatal(err)
		}
	}
}
