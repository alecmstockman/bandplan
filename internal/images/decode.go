package images

import (
	"errors"
	"fmt"
	"image"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"

	"github.com/disintegration/imaging"
	"github.com/rwcarlsen/goexif/exif"
)

const (
	maxImageWidth  = 6000
	maxImageHeight = 6000
	maxImagePixels = 36_000_000
)

var (
	ErrInvalidImage            = errors.New("invalid image")
	ErrUnsupportedImageType    = errors.New("unsupported image type")
	ErrImageDimensionsExceeded = errors.New("image dimensions exceeded")
)

var allowedImageTypes = map[string]string{
	"image/jpeg": "jpeg",
	"image/png":  "png",
	"image/webp": "webp",
}

func DecodeValidatedImage(file multipart.File) (image.Image, error) {
	slog.Debug("decoding image")

	header := make([]byte, 512)
	n, err := io.ReadFull(file, header)

	if errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("decodeValidatedImage - read image header: %w", ErrInvalidImage)
	}
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("decodeValidatedImage - read image header: %w", err)
	}

	contentType := http.DetectContentType(header[:n])
	expectedFormat, ok := allowedImageTypes[contentType]
	if !ok {
		return nil, fmt.Errorf("decodeValidatedImage - detect content type: %w: %s", ErrUnsupportedImageType, contentType)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("decodeValidatedImage - rewind before validation: %w", err)
	}

	config, format, err := image.DecodeConfig(file)
	if err != nil {
		return nil, fmt.Errorf("decodeValidatedImage - decode config: %w: %w", ErrInvalidImage, err)
	}

	pixels := int64(config.Width) * int64(config.Height)
	if config.Width <= 0 ||
		config.Height <= 0 ||
		config.Width > maxImageWidth ||
		config.Height > maxImageHeight ||
		pixels > maxImagePixels {
		return nil, fmt.Errorf(
			"decodeValidatedImage - validate dimensions: %w: %dx%d (%d pixels)",
			ErrImageDimensionsExceeded,
			config.Width,
			config.Height,
			pixels,
		)
	}

	if format != expectedFormat {
		return nil, fmt.Errorf("decodeValidatedImage - validate format: %w: detected %s but decoded as %s", ErrUnsupportedImageType, contentType, format)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("decodeValidatedImage - rewind before decoding: %w", err)
	}

	img, err := normalizeImageOrientation(file)
	if err != nil {
		return nil, fmt.Errorf("decodeValidatedImage - normalize orientation: %w: %w", ErrInvalidImage, err)
	}

	return img, nil
}

func normalizeImageOrientation(file multipart.File) (image.Image, error) {

	orientation := 1

	x, err := exif.Decode(file)
	if err == nil {
		tag, err := x.Get(exif.Orientation)
		if err == nil {
			value, err := tag.Int(0)
			if err == nil {
				orientation = value
			}
		}
	}

	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}

	img, err := imaging.Decode(file)
	if err != nil {
		return nil, err
	}

	switch orientation {
	case 2:
		img = imaging.FlipH(img)
	case 3:
		img = imaging.Rotate180(img)
	case 4:
		img = imaging.FlipV(img)
	case 5:
		img = imaging.Rotate270(imaging.FlipH(img))
	case 6:
		img = imaging.Rotate270(img)
	case 7:
		img = imaging.Rotate90(imaging.FlipH(img))
	case 8:
		img = imaging.Rotate90(img)
	}

	return img, nil
}
