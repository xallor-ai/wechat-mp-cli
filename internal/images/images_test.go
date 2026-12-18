package images

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareSmallPNGNoProcessing(t *testing.T) {
	path := writePNG(t, 40, 40)
	prepared, err := Prepare(path, "body")
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	if prepared.Processed {
		t.Fatalf("small png should not be processed: %#v", prepared)
	}
	if prepared.ContentType != "image/png" {
		t.Fatalf("ContentType = %q", prepared.ContentType)
	}
}

func TestPrepareLargePNGProcessesUnderLimit(t *testing.T) {
	path := writePNG(t, 1600, 1600)
	prepared, err := Prepare(path, "body")
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	if !prepared.Processed {
		t.Fatalf("large png should be processed")
	}
	if prepared.Size > BodyImageLimit {
		t.Fatalf("prepared size = %d, limit = %d", prepared.Size, BodyImageLimit)
	}
	if prepared.ContentType != "image/jpeg" {
		t.Fatalf("ContentType = %q", prepared.ContentType)
	}
}

func TestNeedsProcessingGIFIsNeverProcessed(t *testing.T) {
	sizes := []int64{1, BodyImageLimit, BodyImageLimit + 1, BodyImageLimit * 3}
	for _, name := range []string{"clip.gif", "clip.GIF", "dir/clip.gif", "dir/clip.GIF"} {
		for _, size := range sizes {
			if NeedsProcessing(name, size) {
				t.Fatalf("NeedsProcessing(%q, %d) = true", name, size)
			}
		}
	}
}

func TestPrepareMultiFrameGIFPreservesOriginal(t *testing.T) {
	const frames = 4
	smallPath, small := writeAnimatedGIF(t, "small.gif", frames, 8, 6, 0)
	largePath, large := writeAnimatedGIF(t, "large.gif", frames, 8, 6, BodyImageLimit+1)
	if len(small) >= BodyImageLimit {
		t.Fatalf("small gif size = %d", len(small))
	}
	if len(large) <= BodyImageLimit {
		t.Fatalf("large gif size = %d", len(large))
	}
	cases := []struct {
		name string
		path string
		raw  []byte
	}{
		{"under_1mb", smallPath, small},
		{"over_1mb", largePath, large},
	}
	for _, uploadType := range []string{"body", "material"} {
		for _, tc := range cases {
			t.Run(uploadType+"/"+tc.name, func(t *testing.T) {
				decoded, err := gif.DecodeAll(bytes.NewReader(tc.raw))
				if err != nil {
					t.Fatalf("gif.DecodeAll() error = %v", err)
				}
				if len(decoded.Image) != frames {
					t.Fatalf("frames = %d, want %d", len(decoded.Image), frames)
				}
				prepared, err := Prepare(tc.path, uploadType)
				if err != nil {
					t.Fatalf("Prepare() error = %v", err)
				}
				if prepared.Processed {
					t.Fatalf("Processed = true, notes=%v", prepared.Notes)
				}
				if prepared.ContentType != "image/gif" {
					t.Fatalf("ContentType = %q", prepared.ContentType)
				}
				if prepared.Filename != filepath.Base(tc.path) || filepath.Ext(prepared.Filename) != ".gif" {
					t.Fatalf("Filename = %q", prepared.Filename)
				}
				if !bytes.Equal(prepared.Data, tc.raw) {
					t.Fatalf("bytes changed: got %d, want %d", len(prepared.Data), len(tc.raw))
				}
			})
		}
	}
}

func writeAnimatedGIF(t *testing.T, name string, frames, width, height, minSize int) (string, []byte) {
	t.Helper()
	palette := color.Palette{
		color.RGBA{R: 0, G: 0, B: 0, A: 255},
		color.RGBA{R: 220, G: 40, B: 40, A: 255},
		color.RGBA{R: 40, G: 80, B: 220, A: 255},
	}
	anim := &gif.GIF{}
	for i := 0; i < frames; i++ {
		frame := image.NewPaletted(image.Rect(0, 0, width, height), palette)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				frame.SetColorIndex(x, y, uint8((x+y+i)%len(palette)))
			}
		}
		anim.Image = append(anim.Image, frame)
		anim.Delay = append(anim.Delay, 8)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, anim); err != nil {
		t.Fatalf("gif.EncodeAll() error = %v", err)
	}
	raw := buf.Bytes()
	if minSize > len(raw) {
		raw = padGIF(t, raw, minSize)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path, raw
}

func padGIF(t *testing.T, raw []byte, minSize int) []byte {
	t.Helper()
	if len(raw) == 0 || raw[len(raw)-1] != 0x3b {
		t.Fatal("gif missing trailer")
	}
	var buf bytes.Buffer
	buf.Write(raw[:len(raw)-1])
	buf.Write([]byte{0x21, 0xfe})
	remaining := minSize - len(raw)
	for remaining > 0 {
		n := remaining
		if n > 255 {
			n = 255
		}
		buf.WriteByte(byte(n))
		buf.Write(bytes.Repeat([]byte{' '}, n))
		remaining -= n
	}
	buf.WriteByte(0)
	buf.WriteByte(0x3b)
	return buf.Bytes()
}

func writePNG(t *testing.T, width, height int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	rng := rand.New(rand.NewSource(42))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)), B: uint8(rng.Intn(256)), A: 255})
		}
	}
	path := filepath.Join(t.TempDir(), "image.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatalf("png.Encode() error = %v", err)
	}
	return path
}
