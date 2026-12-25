package storage

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

var safeKey = regexp.MustCompile(`^[0-9a-f]{32}(_[th])?\.(jpg|png|gif)$`)

type Saved struct {
	Key       string
	ThumbKey  string
	MimeType  string
	Width     int
	Height    int
	SizeBytes int
}

type Service struct{ Dir string }

func New(dir string) *Service { return &Service{Dir: dir} }

func detectFormat(data []byte) (string, bool) {
	switch {
	case len(data) >= 3 && bytes.Equal(data[:3], []byte{0xff, 0xd8, 0xff}):
		return "jpg", true
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{0x89, 'P', 'N', 'G'}):
		return "png", true
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "webp", true
	case len(data) >= 3 && string(data[:3]) == "GIF":
		return "gif", true
	default:
		return "", false
	}
}

func resize(img image.Image, maxDim int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxDim && h <= maxDim {
		return img
	}
	if w > h {
		h = h * maxDim / w
		w = maxDim
	} else {
		w = w * maxDim / h
		h = maxDim
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	return dst
}

func encode(img image.Image, format string) ([]byte, string, error) {
	var buf bytes.Buffer
	switch format {
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/png", nil
	case "gif":
		if err := gif.Encode(&buf, img, nil); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/gif", nil
	default: // jpg & webp → JPEG q82 (kompresi nyata, tanpa binary eksternal)
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82}); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/jpeg", nil
	}
}

// Save memvalidasi magic bytes, mengecilkan ke maks 1080px + thumbnail 480px,
// dan menyimpan dengan nama UUID. WebP/JPEG → JPEG q82; PNG/GIF dipertahankan.
func (s *Service) Save(data []byte) (Saved, error) {
	if len(data) == 0 || len(data) > 5*1024*1024 {
		return Saved{}, errors.New("ukuran gambar maksimal 5 MB")
	}
	format, ok := detectFormat(data)
	if !ok {
		return Saved{}, errors.New("format gambar tidak didukung")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Saved{}, errors.New("gambar rusak atau tidak dapat dibaca")
	}
	outFormat := format
	if outFormat == "webp" {
		outFormat = "jpg"
	}
	full := resize(img, 1080)
	fullBytes, mime, err := encode(full, outFormat)
	if err != nil {
		return Saved{}, err
	}
	thumb := resize(img, 480)
	thumbBytes, _, err := encode(thumb, outFormat)
	if err != nil {
		return Saved{}, err
	}

	var b [16]byte
	_, _ = rand.Read(b[:])
	id := hex.EncodeToString(b[:])
	key := id + "." + outFormat
	thumbKey := id + "_t." + outFormat
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return Saved{}, err
	}
	if err := os.WriteFile(s.Path(key), fullBytes, 0o644); err != nil {
		return Saved{}, err
	}
	if err := os.WriteFile(s.Path(thumbKey), thumbBytes, 0o644); err != nil {
		return Saved{}, err
	}
	return Saved{
		Key: key, ThumbKey: thumbKey, MimeType: mime,
		Width: full.Bounds().Dx(), Height: full.Bounds().Dy(), SizeBytes: len(fullBytes),
	}, nil
}

func (s *Service) Path(key string) string {
	if !safeKey.MatchString(key) {
		panic("invalid storage key")
	}
	return filepath.Join(s.Dir, filepath.Base(key))
}

func (s *Service) Read(key string) ([]byte, string, error) {
	if !safeKey.MatchString(key) {
		return nil, "", errors.New("kunci penyimpanan tidak valid")
	}
	data, err := os.ReadFile(s.Path(key))
	if err != nil {
		return nil, "", err
	}
	ext := strings.TrimPrefix(filepath.Ext(key), ".")
	mime := map[string]string{"jpg": "image/jpeg", "png": "image/png", "gif": "image/gif"}[ext]
	return data, mime, nil
}

func (s *Service) IsValidKey(key string) bool { return safeKey.MatchString(key) }
