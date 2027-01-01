package service

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

var (
	red   = color.RGBA{255, 0, 0, 255}
	green = color.RGBA{0, 255, 0, 255}
	blue  = color.RGBA{0, 0, 255, 255}
	black = color.RGBA{0, 0, 0, 255}
)

// fourColors is 48 wide and 32 high: red and green above blue and black.
func fourColors() image.Image {
	picture := image.NewRGBA(image.Rect(0, 0, 48, 32))
	for y := range 32 {
		for x := range 48 {
			picture.Set(x, y, [][]color.RGBA{{red, green}, {blue, black}}[y/16][x/24])
		}
	}
	return picture
}

func testJPEG(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	requireNoError(t, jpeg.Encode(&out, fourColors(), &jpeg.Options{Quality: 95}))
	return out.Bytes()
}

func testPNG(t *testing.T, picture image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	requireNoError(t, png.Encode(&out, picture))
	return out.Bytes()
}

// withExif adds the orientation and a secret to a JPEG, as a phone does.
func withExif(data []byte, order binary.AppendByteOrder, orientation uint16) []byte {
	tiff := []byte("MM")
	if order == binary.AppendByteOrder(binary.LittleEndian) {
		tiff = []byte("II")
	}
	tiff = order.AppendUint16(tiff, 42)
	tiff = order.AppendUint32(tiff, 8)
	tiff = order.AppendUint16(tiff, 2) // two entries
	for _, entry := range [][2]uint16{{0x0100, 48}, {0x0112, orientation}} {
		tiff = order.AppendUint16(tiff, entry[0])
		tiff = order.AppendUint16(tiff, 3) // a short
		tiff = order.AppendUint32(tiff, 1)
		tiff = order.AppendUint16(tiff, entry[1])
		tiff = order.AppendUint16(tiff, 0)
	}
	segment := append([]byte("Exif\x00\x00"), tiff...)
	segment = append(segment, "GPS 35.7 51.4"...)
	out := append([]byte{}, data[:2]...)
	out = append(out, 0xFF, 0xE1)
	out = binary.BigEndian.AppendUint16(out, uint16(len(segment)+2))
	return append(append(out, segment...), data[2:]...)
}

// hugePNG says that it is this large, without having any pixels.
func hugePNG(width, height uint32) []byte {
	header := []byte("IHDR")
	header = binary.BigEndian.AppendUint32(header, width)
	header = binary.BigEndian.AppendUint32(header, height)
	header = append(header, 8, 2, 0, 0, 0)
	out := append([]byte("\x89PNG\r\n\x1a\n"), 0, 0, 0, 13)
	out = append(out, header...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(header))
}

func decoded(t *testing.T, data []byte) image.Image {
	t.Helper()
	picture, format, err := image.Decode(bytes.NewReader(data))
	requireNoError(t, err)
	if format != "jpeg" {
		t.Fatalf("format = %s; want jpeg", format)
	}
	return picture
}

// nearest names the color at a point. JPEG changes colors a little.
func nearest(picture image.Image, x, y int) string {
	r, g, b, _ := picture.At(x, y).RGBA()
	name := ""
	for _, part := range []struct {
		letter string
		value  uint32
	}{{"r", r}, {"g", g}, {"b", b}} {
		if part.value > 0x8000 {
			name += part.letter
		}
	}
	return name
}

// corners names the colors of the four quarters, row by row.
func corners(picture image.Image) string {
	w, h := picture.Bounds().Dx(), picture.Bounds().Dy()
	return strings.Join([]string{
		nearest(picture, w/4, h/4), nearest(picture, w*3/4, h/4),
		nearest(picture, w/4, h*3/4), nearest(picture, w*3/4, h*3/4),
	}, ",")
}

func TestCleanImage_TurnsPhotosAndDropsMetadata(t *testing.T) {
	plain := testJPEG(t)
	for orientation, want := range map[uint16]string{
		0: "r,g,b,", 1: "r,g,b,", 2: "g,r,,b", 3: ",b,g,r", 4: "b,,r,g",
		5: "r,b,g,", 6: "b,r,,g", 7: ",g,b,r", 8: "g,,r,b", 9: "r,g,b,",
	} {
		for _, order := range []binary.AppendByteOrder{binary.BigEndian, binary.LittleEndian} {
			clean, err := cleanImage(withExif(plain, order, orientation))
			requireNoError(t, err)
			if bytes.Contains(clean, []byte("Exif")) || bytes.Contains(clean, []byte("GPS")) {
				t.Errorf("orientation %d: metadata stays in the picture", orientation)
			}
			picture := decoded(t, clean)
			size := image.Pt(48, 32)
			if orientation >= 5 && orientation <= 8 {
				size = image.Pt(32, 48)
			}
			if got := corners(picture); got != want || picture.Bounds().Size() != size {
				t.Errorf("orientation %d, %v: colors %q, size %v; want %q, %v", orientation, order, got, picture.Bounds().Size(), want, size)
			}
		}
	}
}

// A broken or cut header must never stop the server.
func TestJPEGOrientation_Broken(t *testing.T) {
	whole := withExif(testJPEG(t), binary.LittleEndian, 6)
	for length := range len(whole) {
		if got := jpegOrientation(whole[:length]); got != 1 && got != 6 {
			t.Fatalf("cut at %d: orientation = %d", length, got)
		}
	}
	for i := range 80 {
		for _, value := range []byte{0, 1, 0x7F, 0xFF} {
			changed := slices.Clone(whole)
			changed[i] = value
			if got := jpegOrientation(changed); got < 1 || got > 8 {
				t.Fatalf("byte %d = %d: orientation = %d", i, value, got)
			}
		}
	}
}

func TestCleanImage_TransparentBecomesWhite(t *testing.T) {
	picture := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 16 {
			picture.Set(x, y, blue)
		}
	}
	clean, err := cleanImage(testPNG(t, picture))
	requireNoError(t, err)
	if got := corners(decoded(t, clean)); got != "b,rgb,b,rgb" {
		t.Errorf("colors = %q; want blue beside white", got)
	}

	clean, err = cleanImage(testPNG(t, fourColors()))
	requireNoError(t, err)
	if got := corners(decoded(t, clean)); got != "r,g,b," {
		t.Errorf("colors of a full PNG = %q", got)
	}
}

func TestUploadImage_Refused(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)
	whole := testJPEG(t)
	for name, data := range map[string][]byte{
		"empty":           {},
		"text":            []byte("this is no picture"),
		"GIF":             []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"SVG":             []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`),
		"cut off":         whole[:len(whole)/2],
		"over 40 million": hugePNG(8000, 5001),
		"bomb":            hugePNG(1<<31-1, 1<<31-1),
		"too wide":        hugePNG(70000, 1),
		"too many bytes":  append(slices.Clone(whole), make([]byte, MaxImageBytes)...),
	} {
		t.Log(name)
		_, err := s.UploadImage(user.ID, data)
		requireErrorIs(t, err, ErrInvalid)
	}

	banned := testutil.User(t, tx)
	testutil.Ban(t, tx, banned, nil)
	_, err := s.UploadImage(banned.ID, whole)
	requireErrorIs(t, err, ErrNotAllowed)

	var count int64
	requireNoError(t, tx.Model(&models.Image{}).Count(&count).Error)
	if count != 0 {
		t.Errorf("%d images were stored", count)
	}
}

func TestUploadImage_LimitWithManyAtOnce(t *testing.T) {
	db := testutil.NewDB(t)
	s := New(db)
	user, other := testutil.User(t, db), testutil.User(t, db)
	for range 17 {
		requireNoError(t, db.Create(&models.Image{UploaderID: user.ID, Data: []byte("x")}).Error)
	}
	data := testJPEG(t)
	errs := make([]error, 8)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = s.UploadImage(user.ID, data) })
	}
	wg.Wait()
	stored := 0
	for _, err := range errs {
		if err == nil {
			stored++
			continue
		}
		requireErrorIs(t, err, ErrConflict)
	}
	if stored != 3 {
		t.Errorf("%d uploads went through; want 3", stored)
	}
	_, err := s.UploadImage(other.ID, data)
	requireNoError(t, err)

	// Images on a review do not wait any more.
	place := testutil.Neighborhood(t, db, testutil.City(t, db, "open"))
	var first models.Image
	requireNoError(t, db.Where("uploader_id = ?", user.ID).Order("id").First(&first).Error)
	_, err = s.CreateReview(user.ID, place.ID, ReviewDraft{ImageIDs: []uint{first.ID}})
	requireNoError(t, err)
	_, err = s.UploadImage(user.ID, data)
	requireNoError(t, err)
}

// waitingImages stores uploads that nobody published yet.
func waitingImages(t *testing.T, tx *gorm.DB, userID uint, count int) []uint {
	t.Helper()
	ids := make([]uint, 0, count)
	for range count {
		row := models.Image{UploaderID: userID, Data: []byte("x"), CreatedAt: testNow}
		requireNoError(t, tx.Create(&row).Error)
		ids = append(ids, row.ID)
	}
	return ids
}

func reviewImageIDs(t *testing.T, tx *gorm.DB, contentID uint) []uint {
	t.Helper()
	images, err := repository.ListReviewImages(tx, []uint{contentID})
	requireNoError(t, err)
	ids := []uint{}
	for _, row := range images[contentID] {
		if row.Data != nil {
			t.Error("the list of images holds their data")
		}
		ids = append(ids, row.ID)
	}
	return ids
}

func TestSetReviewImages_OrderAndReplace(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)
	place := testutil.Neighborhood(t, tx, testutil.City(t, tx, "open"))
	ids := waitingImages(t, tx, user.ID, 4)

	review, err := s.CreateReview(user.ID, place.ID, ReviewDraft{ImageIDs: []uint{ids[2], ids[0], ids[1]}})
	requireNoError(t, err)
	if got := reviewImageIDs(t, tx, review.ID); !slices.Equal(got, []uint{ids[2], ids[0], ids[1]}) {
		t.Fatalf("images = %v; want the order of the draft", got)
	}

	// One goes, one is new, and the order changes.
	requireNoError(t, s.setReviewImages(tx, user.ID, review.ID, []uint{ids[3], ids[1], ids[2]}))
	if got := reviewImageIDs(t, tx, review.ID); !slices.Equal(got, []uint{ids[3], ids[1], ids[2]}) {
		t.Fatalf("images after the change = %v", got)
	}
	var left int64
	requireNoError(t, tx.Model(&models.Image{}).Where("id = ?", ids[0]).Count(&left).Error)
	if left != 0 {
		t.Error("the dropped image is still stored")
	}
}

func TestSetReviewImages_Refused(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user, other := testutil.User(t, tx), testutil.User(t, tx)
	place := testutil.Neighborhood(t, tx, testutil.City(t, tx, "open"))
	own := waitingImages(t, tx, user.ID, 7)
	foreign := waitingImages(t, tx, other.ID, 1)
	first, err := s.CreateReview(user.ID, place.ID, ReviewDraft{ImageIDs: own[:1]})
	requireNoError(t, err)

	for name, ids := range map[string][]uint{
		"of somebody else":  foreign,
		"on another review": own[:1],
		"twice":             {own[1], own[1]},
		"six":               own[1:7],
		"unknown":           {999999},
		"zero":              {0},
		"too large":         {1 << 63},
	} {
		t.Log(name)
		_, err := s.CreateReview(user.ID, place.ID, ReviewDraft{Body: "text", ImageIDs: ids})
		requireErrorIs(t, err, ErrInvalid)
	}
	if got := reviewImageIDs(t, tx, first.ID); !slices.Equal(got, own[:1]) {
		t.Errorf("images of the first review = %v", got)
	}
}

func TestSetReviewImages_OneImageForTwoReviewsAtOnce(t *testing.T) {
	db := testutil.NewDB(t)
	s := New(db)
	user := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	places := []models.Neighborhood{testutil.Neighborhood(t, db, city), testutil.Neighborhood(t, db, city)}
	for range 10 {
		ids := waitingImages(t, db, user.ID, 1)
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i, place := range places {
			wg.Go(func() { _, errs[i] = s.CreateReview(user.ID, place.ID, ReviewDraft{ImageIDs: ids}) })
		}
		wg.Wait()
		if (errs[0] == nil) == (errs[1] == nil) {
			t.Fatalf("errors = %v; want one review to get the image", errs)
		}
	}
}

func TestReadImage_WhoCanSeeIt(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, stranger := testutil.User(t, tx), testutil.User(t, tx)
	city, otherCity := testutil.City(t, tx, "open"), testutil.City(t, tx, "open")
	place := testutil.Neighborhood(t, tx, city)
	grant := func(key string, cityID uint) models.User {
		return testutil.Admin(t, tx, testutil.AdminGrantSpec{PermissionKey: key, GrantedByID: owner.ID, CityID: &cityID})
	}
	moderator, reviewer := grant(PermContentModerate, city.ID), grant(PermReportsReview, city.ID)
	elsewhere, unrelated := grant(PermContentModerate, otherCity.ID), grant(PermStatsView, city.ID)
	id := waitingImages(t, tx, author.ID, 1)[0]

	check := func(state string, allowed ...uint) {
		t.Helper()
		for name, viewer := range map[string]uint{
			"guest": 0, "author": author.ID, "stranger": stranger.ID, "owner": owner.ID, "moderator": moderator.ID,
			"reviewer": reviewer.ID, "moderator elsewhere": elsewhere.ID, "other admin": unrelated.ID,
		} {
			data, err := s.ReadImage(viewer, id)
			if slices.Contains(allowed, viewer) {
				if err != nil || string(data) != "x" {
					t.Errorf("%s, %s: %q, %v; want the picture", state, name, data, err)
				}
				continue
			}
			requireErrorIs(t, err, ErrNotFound)
		}
	}
	everybody := []uint{0, author.ID, stranger.ID, owner.ID, moderator.ID, reviewer.ID, elsewhere.ID, unrelated.ID}
	admins := []uint{owner.ID, moderator.ID, reviewer.ID}

	check("waiting", author.ID)
	review, err := s.CreateReview(author.ID, place.ID, ReviewDraft{ImageIDs: []uint{id}})
	requireNoError(t, err)
	check("published", everybody...)
	requireNoError(t, s.SetRemoved(moderator.ID, review.ID, true, "because"))
	check("removed", admins...)
	requireNoError(t, s.SetRemoved(moderator.ID, review.ID, false, "a mistake"))
	check("restored", everybody...)
	requireNoError(t, tx.Model(&place).Update("status", "locked").Error)
	check("locked place", admins...)
	requireNoError(t, tx.Model(&place).Update("status", "open").Error)
	requireNoError(t, tx.Model(&city).Update("status", "locked").Error)
	check("locked city", admins...)
	requireNoError(t, tx.Model(&city).Update("status", "open").Error)
	requireNoError(t, s.Delete(author.ID, review.ID))
	check("deleted")

	link := models.Image{UploaderID: author.ID, URL: "https://example.test/a.jpg"}
	requireNoError(t, tx.Create(&link).Error)
	_, err = s.ReadImage(author.ID, link.ID)
	requireErrorIs(t, err, ErrNotFound)
	if got := imageURL(link); got != link.URL {
		t.Errorf("address of a link = %q", got)
	}
}

func TestDeleteOldWaitingImages(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)
	place := testutil.Neighborhood(t, tx, testutil.City(t, tx, "open"))
	ids := waitingImages(t, tx, user.ID, 3)
	_, err := s.CreateReview(user.ID, place.ID, ReviewDraft{ImageIDs: ids[:1]})
	requireNoError(t, err)
	old := testNow.Add(-24*time.Hour - time.Second)
	requireNoError(t, tx.Model(&models.Image{}).Where("id IN ?", ids[:2]).Update("created_at", old).Error)

	requireNoError(t, s.DeleteOldWaitingImages())
	var left []uint
	requireNoError(t, tx.Model(&models.Image{}).Order("id").Pluck("id", &left).Error)
	if !slices.Equal(left, []uint{ids[0], ids[2]}) {
		t.Errorf("images left = %v; want the published and the new one %v", left, []uint{ids[0], ids[2]})
	}
}
