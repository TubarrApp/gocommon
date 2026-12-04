package sharedfiles

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestSanitizePNGFile performs a live test on a local test file.
func TestSanitizePNGFile(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	src := filepath.Join(filepath.Dir(file), "testimages", "2_original.png")
	dst := filepath.Join(filepath.Dir(file), "testimages", "2.png")

	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}

	got, err := SanitizeUploadedImage(data, "png")
	if err != nil {
		t.Fatalf("SanitizeUploadedImage() error = %v", err)
	}

	_, format, err := image.Decode(bytes.NewReader(got))
	if err != nil {
		t.Fatalf("output is not a valid image: %v", err)
	}
	if format != "png" {
		t.Fatalf("output format = %q, want %q", format, "png")
	}

	if err := os.WriteFile(dst, got, 0600); err != nil {
		t.Fatalf("Failed to write sanitized image: %v", err)
	}

	t.Logf("Successfully sanitized PNG: %s", dst)
}

// TestSanitizeJPGFile performs a live test on a local test file.
func TestSanitizeJPGFile(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	src := filepath.Join(filepath.Dir(file), "testimages", "1_original.jpg")
	dst := filepath.Join(filepath.Dir(file), "testimages", "1.jpg")

	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}

	got, err := SanitizeUploadedImage(data, "jpg")
	if err != nil {
		t.Fatalf("SanitizeUploadedImage() error = %v", err)
	}

	_, format, err := image.Decode(bytes.NewReader(got))
	if err != nil {
		t.Fatalf("output is not a valid image: %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("output format = %q, want %q", format, "jpeg")
	}

	if err := os.WriteFile(dst, got, 0600); err != nil {
		t.Fatalf("Failed to write sanitized image: %v", err)
	}

	t.Logf("Successfully sanitized JPG: %s", dst)
}

// TestSanitizeGIFFile performs a live test on a local test file.
func TestSanitizeGIFFile(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	src := filepath.Join(filepath.Dir(file), "testimages", "3_original.gif")
	dst := filepath.Join(filepath.Dir(file), "testimages", "3.gif")

	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}

	got, err := SanitizeUploadedImage(data, "gif")
	if err != nil {
		t.Fatalf("SanitizeUploadedImage() error = %v", err)
	}

	_, format, err := image.Decode(bytes.NewReader(got))
	if err != nil {
		t.Fatalf("output is not a valid image: %v", err)
	}
	if format != "gif" {
		t.Fatalf("output format = %q, want %q", format, "gif")
	}

	if err := os.WriteFile(dst, got, 0600); err != nil {
		t.Fatalf("Failed to write sanitized image: %v", err)
	}

	t.Logf("Successfully sanitized GIF: %s", dst)
}

// TestSanitizeImage checks that supported input formats can be sanitized while preserving their format.
func TestSanitizeImage(t *testing.T) {
	formats := []string{"jpeg", "png", "gif"}

	for _, format := range formats {
		t.Run(format, func(t *testing.T) {
			data := encodeTestImage(t, format)

			got, err := SanitizeUploadedImage(data, format)
			if err != nil {
				t.Fatalf("SanitizeUploadedImage() error = %v", err)
			}

			_, gotFormat, err := image.Decode(bytes.NewReader(got))
			if err != nil {
				t.Fatalf("sanitized output is not a decodable image: %v", err)
			}
			if gotFormat != format {
				t.Errorf("output format = %q, want %q", gotFormat, format)
			}
		})
	}
}

// TestSanitizeWebP tests WebP images become JPEG, or PNG when they have transparency, and animated ones are refused.
func TestSanitizeWebP(t *testing.T) {
	tests := []struct {
		name string
		webp string // Base64.
		want string // Output format, "" for an error.
	}{
		{"lossy", "UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA", "jpeg"},
		{"transparent lossless", "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==", "png"},
		{"lossy with alpha", "UklGRkoAAABXRUJQVlA4WAoAAAAQAAAAAAAAAAAAQUxQSAwAAAARBxAR/Q9ERP8DAABWUDggGAAAABQBAJ0BKgEAAQAAAP4AAA3AAP7mtQAAAA==", "png"},
		{"animated", "UklGRlIAAABXRUJQVlA4WAoAAAASAAAAAAAAAAAAQU5JTQYAAAD/////AABBTk1GJgAAAAAAAAAAAAAAAAAAAGQAAABWUDhMDQAAAC8AAAAQBxAREYiI/gcA", ""},
	}
	for _, tt := range tests {
		data, err := base64.StdEncoding.DecodeString(tt.webp)
		if err != nil {
			t.Fatal(err)
		}
		got, err := SanitizeUploadedImage(data, "webp")
		if tt.want == "" {
			if err == nil {
				t.Errorf("%s: SanitizeUploadedImage() succeeded, want an error", tt.name)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: SanitizeUploadedImage() error = %v", tt.name, err)
			continue
		}
		if _, format, err := image.Decode(bytes.NewReader(got)); err != nil || format != tt.want {
			t.Errorf("%s: output format = %q, %v, want %q", tt.name, format, err, tt.want)
		}
	}
}

// TestToJPEGOrPNG tests JPEG and PNG pass through unchanged, GIF and WebP become JPEG, or PNG with transparency, and
// what can't be decoded is refused.
func TestToJPEGOrPNG(t *testing.T) {
	webp := func(b64 string) []byte {
		data, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var transparentGIF bytes.Buffer
	pal := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Transparent, color.RGBA{R: 255, A: 255}})
	pal.SetColorIndex(1, 1, 1)
	if err := gif.Encode(&transparentGIF, pal, nil); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		data []byte
		want string // Output format, "" for an error.
	}{
		{"jpeg", encodeTestImage(t, "jpeg"), "jpeg"},
		{"png", encodeTestImage(t, "png"), "png"},
		{"opaque gif", encodeTestImage(t, "gif"), "jpeg"},
		{"transparent gif", transparentGIF.Bytes(), "png"},
		{"lossy webp", webp("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"), "jpeg"},
		{"transparent webp", webp("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="), "png"},
		{"animated webp", webp("UklGRlIAAABXRUJQVlA4WAoAAAASAAAAAAAAAAAAQU5JTQYAAAD/////AABBTk1GJgAAAAAAAAAAAAAAAAAAAGQAAABWUDhMDQAAAC8AAAAQBxAREYiI/gcA"), ""},
		{"not an image", []byte("hello"), ""},
	}
	for _, tt := range tests {
		got, err := ToJPEGOrPNG(tt.data)
		if tt.want == "" {
			if err == nil {
				t.Errorf("%s: ToJPEGOrPNG() succeeded, want an error", tt.name)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: ToJPEGOrPNG() error = %v", tt.name, err)
			continue
		}
		if _, format, err := image.Decode(bytes.NewReader(got)); err != nil || format != tt.want {
			t.Errorf("%s: output format = %q, %v, want %q", tt.name, format, err, tt.want)
		}
		if (tt.name == "jpeg" || tt.name == "png") && !bytes.Equal(got, tt.data) {
			t.Errorf("%s: ToJPEGOrPNG() changed an image it should pass through", tt.name)
		}
	}
}

// encodeTestImage encodes an image for test purposes.
func encodeTestImage(t *testing.T, format string) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})
	img.Set(0, 1, color.RGBA{B: 255, A: 255})
	img.Set(1, 1, color.RGBA{A: 255})

	var buf bytes.Buffer
	var err error
	switch format {
	case "jpeg":
		err = jpeg.Encode(&buf, img, nil)
	case "png":
		err = png.Encode(&buf, img)
	case "gif":
		err = gif.Encode(&buf, img, nil)
	default:
		t.Fatalf("unsupported test input format %q", format)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
