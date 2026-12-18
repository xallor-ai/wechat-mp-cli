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
	"strings"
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

func TestPrepareAnimatedGIFPreservesFrames(t *testing.T) {
	const frames = 44
	for _, uploadType := range []string{"body", "material"} {
		t.Run(uploadType, func(t *testing.T) {
			path, original := writeAnimatedGIF(t, frames, 12, 10)
			prepared, err := Prepare(path, uploadType)
			if err != nil {
				t.Fatalf("Prepare() error = %v", err)
			}
			if prepared.Processed {
				t.Fatalf("animated GIF was transcoded: notes=%v content_type=%s filename=%s", prepared.Notes, prepared.ContentType, prepared.Filename)
			}
			if prepared.ContentType != "image/gif" {
				t.Fatalf("ContentType = %q", prepared.ContentType)
			}
			if filepath.Ext(prepared.Filename) != ".gif" {
				t.Fatalf("Filename = %q", prepared.Filename)
			}
			if bytes.HasPrefix(prepared.Data, []byte{0xff, 0xd8}) {
				t.Fatal("prepared bytes are a JPEG")
			}
			if !bytes.Equal(prepared.Data, original) {
				t.Fatalf("GIF bytes changed: got %d bytes, want %d", len(prepared.Data), len(original))
			}
			decoded, err := gif.DecodeAll(bytes.NewReader(prepared.Data))
			if err != nil {
				t.Fatalf("gif.DecodeAll() error = %v", err)
			}
			if len(decoded.Image) != frames {
				t.Fatalf("frames = %d, want %d", len(decoded.Image), frames)
			}
			for _, note := range prepared.Notes {
				if note == "converted_to_jpeg" {
					t.Fatalf("notes claim JPEG conversion: %v", prepared.Notes)
				}
			}
		})
	}
}

func TestPrepareGIFLargerThanBodyJPEGLimitPreservesFrames(t *testing.T) {
	_, original := writeAnimatedGIF(t, 8, 8, 8)
	padded := padGIFComment(t, original, BodyImageLimit+4096)
	if len(padded) <= BodyImageLimit {
		t.Fatalf("padded size = %d, want > %d", len(padded), BodyImageLimit)
	}
	path := filepath.Join(t.TempDir(), "wide.gif")
	if err := os.WriteFile(path, padded, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	prepared, err := Prepare(path, "body")
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	if prepared.ContentType != "image/gif" || prepared.Processed {
		t.Fatalf("GIF over 1MB was transcoded: content_type=%s processed=%v notes=%v", prepared.ContentType, prepared.Processed, prepared.Notes)
	}
	if !bytes.Equal(prepared.Data, padded) {
		t.Fatal("GIF bytes changed")
	}
	decoded, err := gif.DecodeAll(bytes.NewReader(prepared.Data))
	if err != nil {
		t.Fatalf("gif.DecodeAll() error = %v", err)
	}
	if len(decoded.Image) != 8 {
		t.Fatalf("frames = %d, want 8", len(decoded.Image))
	}
}

func TestPrepareOversizedGIFIsNotConvertedToJPEG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.gif")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := file.Write([]byte("GIF89a")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	// Larger than the WeChat GIF cap (10 MiB). The header is enough for the
	// size check; the CLI must refuse instead of flattening to JPEG.
	if err := file.Truncate(10*1024*1024 + 1); err != nil {
		t.Fatalf("Truncate() error = %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	prepared, err := Prepare(path, "body")
	if err == nil {
		t.Fatalf("oversized GIF was accepted as %s (%d bytes)", prepared.ContentType, prepared.Size)
	}
	if prepared != nil && (prepared.ContentType == "image/jpeg" || bytes.HasPrefix(prepared.Data, []byte{0xff, 0xd8})) {
		t.Fatal("oversized GIF was converted to JPEG")
	}
	if !strings.Contains(err.Error(), "not converted to JPEG") {
		t.Fatalf("error = %v, want an explicit refusal to convert", err)
	}
}

func TestPrepareMisnamedGIFIsNotConvertedToJPEG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.gif")
	if err := os.WriteFile(path, []byte("not-a-gif"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	prepared, err := Prepare(path, "material")
	if err == nil {
		t.Fatalf("non-GIF was accepted as %s", prepared.ContentType)
	}
	if prepared != nil && prepared.ContentType == "image/jpeg" {
		t.Fatal("non-GIF with a .gif name was converted to JPEG")
	}
	if !strings.Contains(err.Error(), "not converted to JPEG") {
		t.Fatalf("error = %v", err)
	}
}

func TestPrepareTooManyGIFFramesIsNotConvertedToJPEG(t *testing.T) {
	path, _ := writeAnimatedGIF(t, 301, 2, 2)
	prepared, err := Prepare(path, "body")
	if err == nil {
		t.Fatalf("301-frame GIF was accepted as %s", prepared.ContentType)
	}
	if prepared != nil && prepared.ContentType == "image/jpeg" {
		t.Fatal("over-frame GIF was converted to JPEG")
	}
	if !strings.Contains(err.Error(), "300") || !strings.Contains(err.Error(), "not converted to JPEG") {
		t.Fatalf("error = %v", err)
	}
}

func TestInspectInLimitGIFDoesNotClaimJPEGConversion(t *testing.T) {
	path, _ := writeAnimatedGIF(t, 4, 8, 8)
	info, err := Inspect(path)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if info.MIME != "image/gif" {
		t.Fatalf("MIME = %q", info.MIME)
	}
	if info.NeedsProcessing {
		t.Fatalf("in-limit GIF should upload as-is: %#v", info)
	}
	for _, note := range info.Notes {
		if note == "converted_to_jpeg" {
			t.Fatalf("notes = %v", info.Notes)
		}
	}
}

func padGIFComment(t *testing.T, raw []byte, minSize int) []byte {
	t.Helper()
	if len(raw) == 0 || raw[len(raw)-1] != 0x3b {
		t.Fatalf("gif missing trailer")
	}
	var buf bytes.Buffer
	buf.Write(raw[:len(raw)-1])
	buf.Write([]byte{0x21, 0xfe})
	remaining := minSize - buf.Len()
	if remaining < 1 {
		remaining = 1
	}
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

func writeAnimatedGIF(t *testing.T, frames, width, height int) (string, []byte) {
	t.Helper()
	palette := color.Palette{
		color.RGBA{R: 20, G: 20, B: 20, A: 255},
		color.RGBA{R: 220, G: 30, B: 40, A: 255},
		color.RGBA{R: 30, G: 80, B: 200, A: 255},
		color.RGBA{R: 240, G: 200, B: 40, A: 255},
	}
	anim := &gif.GIF{LoopCount: 0}
	for i := 0; i < frames; i++ {
		frame := image.NewPaletted(image.Rect(0, 0, width, height), palette)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				frame.SetColorIndex(x, y, uint8((x+y+i)%len(palette)))
			}
		}
		anim.Image = append(anim.Image, frame)
		anim.Delay = append(anim.Delay, 5+i%7)
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, anim); err != nil {
		t.Fatalf("gif.EncodeAll() error = %v", err)
	}
	path := filepath.Join(t.TempDir(), "anim.GIF")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path, buf.Bytes()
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
