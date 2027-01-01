package httpapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// A phone with a slow connection needs longer for a picture than the timeouts of
// the server allow.
const (
	uploadReadTimeout  = 60 * time.Second
	uploadWriteTimeout = 90 * time.Second
)

// imagesAPI takes and serves the pictures of reviews.
type imagesAPI struct {
	*api
	service *service.Service
}

// reviewImageResponse matches the frontend ReviewImage type.
type reviewImageResponse struct {
	ID  uint   `json:"id"`
	URL string `json:"url"`
}

func (i *imagesAPI) upload(w http.ResponseWriter, r *http.Request) {
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (kind != "image/jpeg" && kind != "image/png") {
		i.writeErrorStatus(w, http.StatusBadRequest, "invalid", "only JPEG and PNG images are allowed")
		return
	}
	// A writer without deadlines, as in tests, keeps the ordinary timeouts.
	control := http.NewResponseController(w)
	_ = control.SetReadDeadline(time.Now().Add(uploadReadTimeout))
	_ = control.SetWriteDeadline(time.Now().Add(uploadWriteTimeout))

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, service.MaxImageBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			i.writeErrorStatus(w, http.StatusBadRequest, "invalid", "the image is larger than 5 MB")
			return
		}
		i.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	image, err := i.service.UploadImage(user.ID, data)
	if err != nil {
		i.writeError(w, err)
		return
	}
	i.writeJSON(w, http.StatusCreated, reviewImageResponse(image))
}

func (i *imagesAPI) read(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		i.writeError(w, service.ErrNotFound)
		return
	}
	// A guest has ID 0.
	viewer, _ := currentUser(r.Context())
	data, err := i.service.ReadImage(viewer.ID, id)
	if err != nil {
		i.writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	// A write error means the client has gone; there is nobody left to tell.
	_, _ = w.Write(data)
}
