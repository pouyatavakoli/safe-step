package service

import (
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func safetyPlace(t *testing.T, tx *gorm.DB, status string) models.Neighborhood {
	t.Helper()
	city := testutil.City(t, tx, status)
	return testutil.Neighborhood(t, tx, city)
}

func safetyDimension(t *testing.T, tx *gorm.DB, key string, required bool, active bool, order int) models.SafetyDimension {
	t.Helper()
	d := models.SafetyDimension{Key: key, Label: key, IsRequired: required, IsActive: active, SortOrder: order}
	if err := tx.Create(&d).Error; err != nil {
		t.Fatalf("create safety dimension %q: %v", key, err)
	}
	return d
}

func safetyOption(t *testing.T, tx *gorm.DB, d models.SafetyDimension, key string, active bool, order int) models.SafetyOption {
	t.Helper()
	o := models.SafetyOption{DimensionID: d.ID, Key: key, Label: key, IsActive: active, SortOrder: order}
	if err := tx.Create(&o).Error; err != nil {
		t.Fatalf("create safety option %q: %v", key, err)
	}
	return o
}

func rawSafetyNote(t *testing.T, tx *gorm.DB, author models.User, neighborhoodID uint, optionIDs ...uint) models.Content {
	t.Helper()
	note := models.Content{Kind: models.ContentKindNote, AuthorID: author.ID, NeighborhoodID: neighborhoodID, Body: "", Status: models.ContentStatusVisible}
	if err := tx.Create(&note).Error; err != nil {
		t.Fatalf("create safety note: %v", err)
	}
	for _, optionID := range optionIDs {
		var option models.SafetyOption
		if err := tx.First(&option, optionID).Error; err != nil {
			t.Fatalf("load safety option %d: %v", optionID, err)
		}
		value := models.SafetyNoteValue{ContentID: note.ID, DimensionID: option.DimensionID, OptionID: option.ID}
		if err := tx.Create(&value).Error; err != nil {
			t.Fatalf("create safety note value: %v", err)
		}
	}
	return note
}

func rawSafetyVote(t *testing.T, tx *gorm.DB, userID, contentID uint, value int) {
	t.Helper()
	vote := models.ContentVote{UserID: userID, ContentID: contentID, Value: value}
	if err := tx.Create(&vote).Error; err != nil {
		t.Fatalf("create safety vote: %v", err)
	}
}

func setTrust(t *testing.T, tx *gorm.DB, user *models.User, trust float64) {
	t.Helper()
	if err := tx.Model(&models.User{}).Where("id = ?", user.ID).Update("trust_score", trust).Error; err != nil {
		t.Fatalf("set trust score: %v", err)
	}
	user.TrustScore = trust
}

func TestNote_MissingRequired(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	n := safetyPlace(t, tx, "open")
	d1 := safetyDimension(t, tx, "lighting", true, true, 1)
	d2 := safetyDimension(t, tx, "crowds", true, true, 2)
	d3 := safetyDimension(t, tx, "inactive-required", true, false, 3)
	o1 := safetyOption(t, tx, d1, "bright", true, 1)
	o2 := safetyOption(t, tx, d2, "busy", true, 1)
	_ = safetyOption(t, tx, d3, "retired-dimension-option", true, 1)

	if _, err := s.CreateNote(author.ID, n.ID, []uint{o1.ID}, "missing crowds"); err == nil {
		t.Fatal("CreateNote accepted a note missing an active required dimension")
	} else {
		requireErrorIs(t, err, ErrInvalid)
	}
	if _, err := s.CreateNote(author.ID, n.ID, []uint{o2.ID}, "missing lighting"); err == nil {
		t.Fatal("CreateNote accepted a note missing another active required dimension")
	} else {
		requireErrorIs(t, err, ErrInvalid)
	}
	created, err := s.CreateNote(author.ID, n.ID, []uint{o1.ID, o2.ID}, "")
	requireNoError(t, err)
	if created == nil || created.Kind != models.ContentKindNote || created.Body != "" || created.AuthorID != author.ID {
		t.Fatalf("empty-body note was not created correctly: %+v", created)
	}
}

func TestNote_TwoFromOneDimension(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	n := safetyPlace(t, tx, "open")
	d1 := safetyDimension(t, tx, "lighting", true, true, 1)
	d2 := safetyDimension(t, tx, "crowds", true, true, 2)
	o1 := safetyOption(t, tx, d1, "bright", true, 1)
	o2 := safetyOption(t, tx, d1, "dim", true, 2)
	o3 := safetyOption(t, tx, d2, "busy", true, 1)
	_, err := s.CreateNote(author.ID, n.ID, []uint{o1.ID, o2.ID, o3.ID}, "duplicate dimension")
	requireErrorIs(t, err, ErrInvalid)
}

func TestNote_InactiveOption(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	n := safetyPlace(t, tx, "open")
	d := safetyDimension(t, tx, "lighting", true, true, 1)
	retired := safetyOption(t, tx, d, "retired", true, 1)
	active := safetyOption(t, tx, d, "active", true, 2)
	required := safetyOption(t, tx, d, "required", true, 3)
	optional := safetyDimension(t, tx, "optional", false, true, 2)
	retiredOptional := safetyOption(t, tx, optional, "retired-optional", true, 1)
	if err := tx.Model(&retired).Update("is_active", false).Error; err != nil {
		t.Fatalf("retire option: %v", err)
	}
	if err := tx.Model(&retiredOptional).Update("is_active", false).Error; err != nil {
		t.Fatalf("retire optional option: %v", err)
	}
	for _, ids := range [][]uint{{required.ID, retiredOptional.ID}, {required.ID, 9_999_999_999}} {
		_, err := s.CreateNote(author.ID, n.ID, ids, "bad option")
		requireErrorIs(t, err, ErrInvalid)
	}
	if _, err := s.CreateNote(author.ID, n.ID, []uint{active.ID}, "active option"); err != nil {
		t.Fatalf("active option rejected after retired option check: %v", err)
	}
}

func TestSummary_Unconfirmed(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	n := safetyPlace(t, tx, "open")
	d := safetyDimension(t, tx, "lighting", true, true, 1)
	o := safetyOption(t, tx, d, "bright", true, 1)
	for i := 0; i < 2; i++ {
		author := testutil.User(t, tx)
		setTrust(t, tx, &author, 2)
		rawSafetyNote(t, tx, author, n.ID, o.ID)
	}
	lines, err := s.SafetySummary(n.ID)
	requireNoError(t, err)
	if len(lines) != 1 || lines[0].Supporters != 2 || lines[0].Opposers != 0 || lines[0].Weight != 4 || lines[0].Confirmed {
		t.Fatalf("below-threshold summary = %+v; want 2 supporters, weight 4, unconfirmed", lines)
	}
	locked := safetyPlace(t, tx, "locked")
	_, err = s.SafetySummary(locked.ID)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestSummary_Confirmed(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	n := safetyPlace(t, tx, "open")
	d := safetyDimension(t, tx, "lighting", true, true, 1)
	bright := safetyOption(t, tx, d, "bright", true, 1)
	dim := safetyOption(t, tx, d, "dim", true, 2)
	unsafe := safetyOption(t, tx, d, "unsafe", true, 3)
	// An unconfirmed group has the greatest weight, but confirmed groups sort first.
	for i := 0; i < 2; i++ {
		u := testutil.User(t, tx)
		setTrust(t, tx, &u, 10)
		rawSafetyNote(t, tx, u, n.ID, unsafe.ID)
	}
	for i := 0; i < 3; i++ {
		u := testutil.User(t, tx)
		setTrust(t, tx, &u, 1)
		rawSafetyNote(t, tx, u, n.ID, dim.ID)
	}
	for i := 0; i < 4; i++ {
		u := testutil.User(t, tx)
		setTrust(t, tx, &u, 1)
		rawSafetyNote(t, tx, u, n.ID, bright.ID)
	}
	lines, err := s.SafetySummary(n.ID)
	requireNoError(t, err)
	if len(lines) != 3 || !lines[0].Confirmed || !lines[1].Confirmed || lines[2].Confirmed {
		t.Fatalf("confirmation ordering = %+v", lines)
	}
	if lines[0].Values["lighting"] != "bright" || lines[1].Values["lighting"] != "dim" || lines[2].Values["lighting"] != "unsafe" {
		t.Fatalf("summary ordering/value mapping = %+v", lines)
	}
	if lines[0].Weight != 4 || lines[1].Weight != 3 || lines[2].Weight != 20 {
		t.Fatalf("summary weight ordering = %+v", lines)
	}
}

func TestSummary_CountsUserOnce(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	n := safetyPlace(t, tx, "open")
	d := safetyDimension(t, tx, "lighting", true, true, 1)
	o := safetyOption(t, tx, d, "bright", true, 1)
	a := testutil.User(t, tx)
	b := testutil.User(t, tx)
	first := rawSafetyNote(t, tx, a, n.ID, o.ID)
	second := rawSafetyNote(t, tx, a, n.ID, o.ID)
	third := rawSafetyNote(t, tx, b, n.ID, o.ID)
	// A is already a supporter by authorship; B supports by authorship and also downvotes.
	rawSafetyVote(t, tx, a.ID, third.ID, 1)
	rawSafetyVote(t, tx, b.ID, first.ID, -1)
	_ = second
	lines, err := s.SafetySummary(n.ID)
	requireNoError(t, err)
	if len(lines) != 1 || lines[0].Supporters != 2 || lines[0].Opposers != 0 || lines[0].Weight != 2 {
		t.Fatalf("distinct support/opposition = %+v; want each user counted once and no dual-role opposer", lines)
	}
}

func TestSummary_Downvotes(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	n := safetyPlace(t, tx, "open")
	d := safetyDimension(t, tx, "lighting", true, true, 1)
	o := safetyOption(t, tx, d, "bright", true, 1)
	supporter := testutil.User(t, tx)
	opposer := testutil.User(t, tx)
	setTrust(t, tx, &opposer, 2)
	note := rawSafetyNote(t, tx, supporter, n.ID, o.ID)
	rawSafetyVote(t, tx, opposer.ID, note.ID, -1)
	lines, err := s.SafetySummary(n.ID)
	requireNoError(t, err)
	if len(lines) != 1 || lines[0].Supporters != 1 || lines[0].Opposers != 1 || lines[0].Weight != -1 || lines[0].Confirmed {
		t.Fatalf("downvote summary = %+v; want weight 1-2=-1 and unconfirmed", lines)
	}
}

func TestSummary_IgnoresBanned(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	n := safetyPlace(t, tx, "open")
	d := safetyDimension(t, tx, "lighting", true, true, 1)
	o := safetyOption(t, tx, d, "bright", true, 1)
	owner := testutil.Owner(t, tx)
	activeEnd := testNow.Add(time.Hour)
	activeAuthor := testutil.User(t, tx)
	activeVoter := testutil.User(t, tx)
	activeDownvoter := testutil.User(t, tx)
	lifted := testutil.User(t, tx)
	expired := testutil.User(t, tx)
	for _, u := range []models.User{activeAuthor, activeVoter, activeDownvoter} {
		testutil.BanWithIssuer(t, tx, u, owner, &activeEnd, nil)
	}
	liftedAt := testNow.Add(-time.Hour)
	testutil.BanWithIssuer(t, tx, lifted, owner, nil, &liftedAt)
	expiredAt := testNow.Add(-time.Hour)
	testutil.BanWithIssuer(t, tx, expired, owner, &expiredAt, nil)
	activeNote := rawSafetyNote(t, tx, activeAuthor, n.ID, o.ID)
	liftedNote := rawSafetyNote(t, tx, lifted, n.ID, o.ID)
	expiredNote := rawSafetyNote(t, tx, expired, n.ID, o.ID)
	rawSafetyVote(t, tx, activeVoter.ID, liftedNote.ID, 1)
	rawSafetyVote(t, tx, activeDownvoter.ID, expiredNote.ID, -1)
	_ = activeNote
	lines, err := s.SafetySummary(n.ID)
	requireNoError(t, err)
	if len(lines) != 1 || lines[0].Supporters != 2 || lines[0].Opposers != 0 || lines[0].Weight != 2 {
		t.Fatalf("ban-filtered summary = %+v; expected only lifted and expired authors", lines)
	}
}

func TestDimensions_NewDimension(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	ordinary := testutil.User(t, tx)
	admin := testutil.Admin(t, tx)
	adminWithGrant := testutil.Admin(t, tx, testutil.AdminGrantSpec{PermissionKey: PermSafetyManage, GrantedByID: owner.ID})
	banEnd := testNow.Add(time.Hour)
	bannedAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{PermissionKey: PermSafetyManage, GrantedByID: owner.ID})
	testutil.Ban(t, tx, bannedAdmin, &banEnd)
	wrongPermissionAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{PermissionKey: PermNeighborhoodsManage, GrantedByID: owner.ID})
	permissionTarget := safetyDimension(t, tx, "permission-target", false, false, 99)

	for _, actor := range []models.User{ordinary, admin, wrongPermissionAdmin, bannedAdmin} {
		d := models.SafetyDimension{Key: "denied-" + actor.Email[:8], Label: "denied", IsActive: true}
		requireErrorIs(t, s.SaveDimension(actor.ID, &d), ErrNotAllowed)
		o := models.SafetyOption{DimensionID: permissionTarget.ID, Key: "denied-" + actor.Email[:8], Label: "denied", IsActive: true}
		requireErrorIs(t, s.SaveOption(actor.ID, &o), ErrNotAllowed)
	}
	// An active global safety.manage grant is allowed.
	granted := models.SafetyDimension{Key: "granted", Label: "Granted", IsActive: true, SortOrder: 50}
	requireNoError(t, s.SaveDimension(adminWithGrant.ID, &granted))
	grantedOption := models.SafetyOption{DimensionID: granted.ID, Key: "granted", Label: "Granted", IsActive: true, SortOrder: 1}
	requireNoError(t, s.SaveOption(adminWithGrant.ID, &grantedOption))
	granted.IsActive = false
	requireNoError(t, s.SaveDimension(adminWithGrant.ID, &granted))
	grantedOption.IsActive = false
	requireNoError(t, s.SaveOption(adminWithGrant.ID, &grantedOption))
	dimensions := []models.SafetyDimension{
		{Key: "later", Label: "Later", IsActive: true, SortOrder: 20},
		{Key: "first", Label: "First", IsRequired: true, IsActive: true, SortOrder: 1},
		{Key: "retired", Label: "Retired", IsActive: true, SortOrder: 2},
	}
	for i := range dimensions {
		requireNoError(t, s.SaveDimension(owner.ID, &dimensions[i]))
	}
	dimensions[2].IsActive = false
	requireNoError(t, s.SaveDimension(owner.ID, &dimensions[2]))
	activeOption := models.SafetyOption{DimensionID: dimensions[1].ID, Key: "a", Label: "A", IsActive: true, SortOrder: 2}
	requireNoError(t, s.SaveOption(owner.ID, &activeOption))
	firstOption := models.SafetyOption{DimensionID: dimensions[1].ID, Key: "z", Label: "Z", IsActive: true, SortOrder: 1}
	requireNoError(t, s.SaveOption(owner.ID, &firstOption))
	retiredOption := models.SafetyOption{DimensionID: dimensions[1].ID, Key: "old", Label: "Old", IsActive: true, SortOrder: 3}
	requireNoError(t, s.SaveOption(owner.ID, &retiredOption))
	retiredOption.IsActive = false
	requireNoError(t, s.SaveOption(owner.ID, &retiredOption))

	got, err := s.Dimensions()
	requireNoError(t, err)
	if len(got) != 2 || got[0].Key != "first" || got[1].Key != "later" {
		t.Fatalf("active dimensions/order = %+v", got)
	}
	if len(got[0].Options) != 2 || got[0].Options[0].Key != "z" || got[0].Options[1].Key != "a" {
		t.Fatalf("active options/order = %+v", got[0].Options)
	}
	var persistedDimension models.SafetyDimension
	var persistedOption models.SafetyOption
	requireNoError(t, tx.First(&persistedDimension, dimensions[2].ID).Error)
	requireNoError(t, tx.First(&persistedOption, retiredOption.ID).Error)
	if persistedDimension.IsActive || persistedOption.IsActive {
		t.Fatalf("retirement was not persisted: dimension=%+v option=%+v", persistedDimension, persistedOption)
	}
}

func TestDetail_Contents(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	n := safetyPlace(t, tx, "open")
	d := safetyDimension(t, tx, "lighting", true, true, 1)
	o := safetyOption(t, tx, d, "bright", true, 1)
	for i := 0; i < 7; i++ {
		createdAt := testNow.Add(time.Duration(i) * time.Minute)
		review := models.Content{Kind: models.ContentKindReview, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "review", Body: "body", Status: models.ContentStatusVisible, Score: i, CreatedAt: createdAt, UpdatedAt: createdAt}
		if i == 0 {
			review.Status = models.ContentStatusRemoved
		} else if i == 1 {
			review.Status = models.ContentStatusDeleted
		}
		requireNoError(t, tx.Create(&review).Error)
		tip := models.Content{Kind: models.ContentKindTip, AuthorID: author.ID, NeighborhoodID: n.ID, Title: "tip", Body: "body", Status: models.ContentStatusVisible, Score: i, CreatedAt: createdAt, UpdatedAt: createdAt}
		if i == 0 {
			tip.Status = models.ContentStatusRemoved
		} else if i == 1 {
			tip.Status = models.ContentStatusDeleted
		}
		requireNoError(t, tx.Create(&tip).Error)
	}
	noteAuthor := testutil.User(t, tx)
	rawSafetyNote(t, tx, noteAuthor, n.ID, o.ID)
	withoutScore, err := s.NeighborhoodDetail(n.ID)
	requireNoError(t, err)
	if withoutScore == nil || withoutScore.Neighborhood.ID != n.ID || withoutScore.Score != nil || len(withoutScore.Reviews) != 5 || len(withoutScore.Tips) != 5 || len(withoutScore.Safety) != 1 {
		t.Fatalf("neighborhood detail shape = %+v", withoutScore)
	}
	for _, content := range append(append([]models.Content{}, withoutScore.Reviews...), withoutScore.Tips...) {
		if content.Status != models.ContentStatusVisible {
			t.Fatalf("detail included non-visible content: %+v", content)
		}
	}
	for i := 1; i < len(withoutScore.Reviews); i++ {
		if !withoutScore.Reviews[i-1].CreatedAt.After(withoutScore.Reviews[i].CreatedAt) {
			t.Fatalf("reviews are not newest first: %+v", withoutScore.Reviews)
		}
	}
	for i := 1; i < len(withoutScore.Tips); i++ {
		if withoutScore.Tips[i-1].Score < withoutScore.Tips[i].Score {
			t.Fatalf("tips are not top first: %+v", withoutScore.Tips)
		}
	}
	score := models.NeighborhoodScore{NeighborhoodID: n.ID, Confidence: 0.5, RatingCount: 3, ComputedAt: testNow}
	requireNoError(t, tx.Create(&score).Error)
	withScore, err := s.NeighborhoodDetail(n.ID)
	requireNoError(t, err)
	if withScore.Score == nil || withScore.Score.NeighborhoodID != n.ID {
		t.Fatalf("stored neighborhood score not returned: %+v", withScore.Score)
	}
	locked := safetyPlace(t, tx, "locked")
	_, err = s.NeighborhoodDetail(locked.ID)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestNote_RestrictionsAndEmptyBody(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	d := safetyDimension(t, tx, "optional", false, true, 1)
	o := safetyOption(t, tx, d, "choice", true, 1)
	activeRequired := safetyDimension(t, tx, "required", true, true, 2)
	requiredOption := safetyOption(t, tx, activeRequired, "yes", true, 1)
	_ = safetyDimension(t, tx, "inactive-required", true, false, 3)
	user := testutil.User(t, tx)
	open := safetyPlace(t, tx, "open")
	if _, err := s.CreateNote(user.ID, open.ID, nil, "empty selection"); err == nil {
		t.Fatal("CreateNote accepted no option values")
	} else {
		requireErrorIs(t, err, ErrInvalid)
	}
	created, err := s.CreateNote(user.ID, open.ID, []uint{o.ID, requiredOption.ID}, "")
	requireNoError(t, err)
	if created.Body != "" {
		t.Fatalf("empty body was changed: %q", created.Body)
	}
	locked := safetyPlace(t, tx, "locked")
	_, err = s.CreateNote(user.ID, locked.ID, []uint{o.ID, requiredOption.ID}, "blocked")
	requireErrorIs(t, err, ErrNotAllowed)
	banEnd := testNow.Add(time.Hour)
	banned := testutil.User(t, tx)
	testutil.Ban(t, tx, banned, &banEnd)
	_, err = s.CreateNote(banned.ID, open.ID, []uint{o.ID, requiredOption.ID}, "blocked")
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestDetail_MissingNeighborhood(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, err := s.NeighborhoodDetail(9_999_999)
	requireErrorIs(t, err, ErrNotFound)
}
