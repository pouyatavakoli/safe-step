package service

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png" // lets image.Decode read PNG
	"math"
	"sync"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

const (
	maxReviewImages  = 5
	maxWaitingImages = 20
	// MaxImageBytes is the largest picture that a person can upload.
	MaxImageBytes    = 5 << 20
	maxImagePixels   = 40_000_000
	maxImageSide     = 1<<16 - 1 // the limit of JPEG
	imageQuality     = 85
	waitingImageTime = 24 * time.Hour
)

// decoding lets one picture at a time be decoded. A large one needs hundreds of
// megabytes, so many at once could use up the memory.
var decoding sync.Mutex

// UploadImage stores a JPEG or PNG picture that waits for a review. A
// person who has too many waiting already gets ErrConflict.
func (s *Service) UploadImage(userID uint, data []byte) (ReviewImage, error) {
	if len(data) == 0 || len(data) > MaxImageBytes {
		return ReviewImage{}, ErrInvalid
	}
	// Check first, so that a refused person does not cost the work of decoding.
	if err := s.canUpload(s.DB, userID); err != nil {
		return ReviewImage{}, err
	}
	clean, err := cleanImage(data)
	if err != nil {
		return ReviewImage{}, err
	}

	row := models.Image{UploaderID: userID, Data: clean, CreatedAt: s.Now()}
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		// The lock makes a second upload wait, so it counts this one.
		if err := repository.LockUserModeration(tx, userID); err != nil {
			return mapDBError(err)
		}
		if err := s.canUpload(tx, userID); err != nil {
			return err
		}
		return mapDBError(repository.CreateImage(tx, &row))
	})
	if err != nil {
		return ReviewImage{}, err
	}
	return ReviewImage{ID: row.ID, URL: imageURL(row)}, nil
}

func (s *Service) canUpload(tx *gorm.DB, userID uint) error {
	if err := s.ensureCanWrite(tx, userID); err != nil {
		return err
	}
	waiting, err := repository.CountWaitingImages(tx, userID)
	if err != nil {
		return mapDBError(err)
	}
	if waiting >= maxWaitingImages {
		return ErrConflict
	}
	return nil
}

// cleanImage encodes a picture again as JPEG. Only the pixels stay, so the place
// and the camera that a phone writes into a photo are gone.
func cleanImage(data []byte) ([]byte, error) {
	// The size is read first: a small file can unpack to a huge picture.
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 ||
		config.Width > maxImageSide || config.Height > maxImageSide ||
		config.Width*config.Height > maxImagePixels {
		return nil, ErrInvalid
	}

	decoding.Lock()
	defer decoding.Unlock()
	picture, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	switch format {
	case "jpeg":
		// Phones store a photo as the sensor saw it, and the turn beside it.
		if turn := jpegOrientation(data); turn > 1 {
			picture = turned(picture, turn)
		}
	case "png":
		if opaque, ok := picture.(interface{ Opaque() bool }); !ok || !opaque.Opaque() {
			picture = onWhite(picture)
		}
	default:
		return nil, ErrInvalid
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, picture, &jpeg.Options{Quality: imageQuality}); err != nil {
		return nil, fmt.Errorf("encode image: %w", err)
	}
	return out.Bytes(), nil
}

// onWhite copies a picture onto a white background. JPEG knows no transparency.
func onWhite(picture image.Image) *image.RGBA {
	flat := image.NewRGBA(image.Rectangle{Max: picture.Bounds().Size()})
	draw.Draw(flat, flat.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), picture, picture.Bounds().Min, draw.Over)
	return flat
}

// turned copies a picture the right way up. turn is an EXIF orientation, 2 to 8.
func turned(picture image.Image, turn int) *image.RGBA {
	from := onWhite(picture)
	size := from.Bounds().Size()
	right, bottom := size.X-1, size.Y-1
	if turn >= 5 {
		size.X, size.Y = size.Y, size.X
	}
	to := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		for x := range size.X {
			// The place in the stored picture that is shown at x and y.
			fromX, fromY := x, y
			switch turn {
			case 2:
				fromX = right - x
			case 3:
				fromX, fromY = right-x, bottom-y
			case 4:
				fromY = bottom - y
			case 5:
				fromX, fromY = y, x
			case 6:
				fromX, fromY = y, bottom-x
			case 7:
				fromX, fromY = right-y, bottom-x
			case 8:
				fromX, fromY = right-y, x
			}
			at, pixel := to.PixOffset(x, y), from.PixOffset(fromX, fromY)
			copy(to.Pix[at:at+4], from.Pix[pixel:pixel+4])
		}
	}
	return to
}

// setReviewImages makes imageIDs the images of a review, in that order. They are
// new uploads of the same person or already on this review. The others that the
// review had are deleted.
func (s *Service) setReviewImages(tx *gorm.DB, uploaderID, contentID uint, imageIDs []uint) error {
	if len(imageIDs) > maxReviewImages {
		return ErrInvalid
	}
	wanted := make(map[uint]bool, len(imageIDs))
	for _, id := range imageIDs {
		if id == 0 || id > math.MaxInt64 || wanted[id] {
			return ErrInvalid
		}
		wanted[id] = true
	}

	rows, err := repository.LockImages(tx, contentID, imageIDs)
	if err != nil {
		return mapDBError(err)
	}
	found := 0
	dropped := []uint{}
	for _, row := range rows {
		attached := row.ContentID != nil && *row.ContentID == contentID
		switch {
		case !wanted[row.ID]:
			dropped = append(dropped, row.ID)
		case attached, row.ContentID == nil && row.UploaderID == uploaderID:
			found++
		default:
			return ErrInvalid
		}
	}
	if found != len(imageIDs) {
		return ErrInvalid
	}
	if err := repository.DeleteImages(tx, dropped); err != nil {
		return mapDBError(err)
	}
	for position, id := range imageIDs {
		if err := repository.AttachImage(tx, id, contentID, position); err != nil {
			return mapDBError(err)
		}
	}
	return nil
}

// imageURL is where a browser finds an image.
func imageURL(image models.Image) string {
	if image.URL != "" {
		return image.URL
	}
	return fmt.Sprintf("/api/images/%d", image.ID)
}

// ReadImage returns an uploaded picture as JPEG. A waiting one is only for the
// person who uploaded it. One that the public cannot see is only for admins who
// moderate or review reports there. Everybody else gets ErrNotFound. A guest has
// viewerID 0.
func (s *Service) ReadImage(viewerID, id uint) ([]byte, error) {
	place, err := repository.GetImagePlace(s.DB, id)
	if err != nil {
		return nil, mapDBError(err)
	}
	if place.URL != "" {
		return nil, ErrNotFound
	}
	if place.ContentID == nil {
		if viewerID == 0 || viewerID != place.UploaderID {
			return nil, ErrNotFound
		}
	} else if place.ContentStatus != models.ContentStatusVisible || !place.PlaceOpen {
		if err := s.canSeeHidden(viewerID, place.CityID); err != nil {
			return nil, err
		}
	}
	data, err := repository.GetImageData(s.DB, id)
	if err != nil {
		return nil, mapDBError(err)
	}
	return data, nil
}

// canSeeHidden gives ErrNotFound to everybody who does not moderate this city.
func (s *Service) canSeeHidden(viewerID, cityID uint) error {
	for _, permission := range []string{PermContentModerate, PermReportsReview} {
		err := s.Can(viewerID, permission, &cityID)
		if err == nil {
			return nil
		}
		if !errors.Is(err, ErrNotAllowed) && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return ErrNotFound
}

// DeleteOldWaitingImages deletes the pictures that were uploaded a day ago and
// never published.
func (s *Service) DeleteOldWaitingImages() error {
	return mapDBError(repository.DeleteWaitingImagesBefore(s.DB, s.Now().Add(-waitingImageTime)))
}
