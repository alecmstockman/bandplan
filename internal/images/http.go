package images

import (
	"errors"
	"net/http"
)

func WriteUploadError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUnsupportedImageType):
		http.Error(w, "Unsupported image type", http.StatusUnsupportedMediaType)
	case errors.Is(err, ErrImageDimensionsExceeded):
		http.Error(w, "Image dimensions exceed upload limits", http.StatusRequestEntityTooLarge)
	case errors.Is(err, ErrInvalidImage):
		http.Error(w, "Invalid image", http.StatusBadRequest)
	default:
		http.Error(w, "Unable to process image", http.StatusInternalServerError)
	}
}
