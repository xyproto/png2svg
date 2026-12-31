package png2svg

import (
	"image"
	"image/color"
	"testing"
)

func TestRainforestPixelColorMatch(t *testing.T) {
	const filename = "img/rainforest.png"
	const targetX, targetY = 10, 1

	// Read the image
	img, err := ReadPNG(filename, false)
	if err != nil {
		t.Fatalf("Failed to read PNG file: %v", err)
	}

	// Initialize PixelImage
	pixelImage := NewPixelImage(img, false)

	// Get the original pixel color directly from the image
	originalColor := color.NRGBAModel.Convert(img.At(targetX, targetY)).(color.NRGBA)

	// Get the pixel at (10, 1) from PixelImage
	pixel := pixelImage.pixels[targetY*pixelImage.w+targetX]

	// Check if the color of the pixel matches the original image's pixel color
	if pixel.r != int(originalColor.R) || pixel.g != int(originalColor.G) || pixel.b != int(originalColor.B) {
		t.Errorf("Pixel at (%d,%d) has incorrect color: got (R: %d, G: %d, B: %d), want (R: %d, G: %d, B: %d)",
			targetX, targetY, pixel.r, pixel.g, pixel.b, originalColor.R, originalColor.G, originalColor.B)
	}
}

func TestRainforestPixelColorSpecific(t *testing.T) {
	const filename = "img/rainforest.png"
	const targetX, targetY = 10, 1
	const expectedRed, expectedGreen, expectedBlue = 0x0c, 0, 0 // Assuming the pixel should be #0c0000

	// Read the image
	img, err := ReadPNG(filename, false)
	if err != nil {
		t.Fatalf("Failed to read PNG file: %v", err)
	}

	// Initialize PixelImage
	pixelImage := NewPixelImage(img, false)

	// Get the pixel at (10, 1)
	pixel := pixelImage.pixels[targetY*pixelImage.w+targetX]

	// Check if the color of the pixel matches the expected values
	if pixel.r != expectedRed || pixel.g != expectedGreen || pixel.b != expectedBlue {
		t.Errorf("Pixel at (%d,%d) has incorrect color: got (R: %d, G: %d, B: %d), want (R: %d, G: %d, B: %d)",
			targetX, targetY, pixel.r, pixel.g, pixel.b, expectedRed, expectedGreen, expectedBlue)
	}
}

func TestNewPixelImageNormalizesNonZeroBounds(t *testing.T) {
	for _, origin := range []image.Point{image.Pt(5, 7), image.Pt(-4, -3)} {
		img := image.NewRGBA(image.Rect(0, 0, 3, 2).Add(origin))
		img.SetRGBA(origin.X+2, origin.Y+1, color.RGBA{R: 255, A: 255})

		pi := NewPixelImage(img, false)
		for i, p := range pi.pixels {
			if p.x != i%3 || p.y != i/3 {
				t.Errorf("origin %v, pixel %d: got (%d, %d), want (%d, %d)", origin, i, p.x, p.y, i%3, i/3)
			}
		}
		if r, _, _, a := pi.At2(2, 1); r != 255 || a != 255 {
			t.Errorf("origin %v: expected opaque red at (2, 1), got red=%d alpha=%d", origin, r, a)
		}
	}
}
