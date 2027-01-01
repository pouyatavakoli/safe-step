package service

import (
	"fmt"
	"maps"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func safetySetup(t *testing.T, tx *gorm.DB, cityStatus string) (models.User, models.Neighborhood) {
	t.Helper()
	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, cityStatus)
	neighborhood := testutil.Neighborhood(t, tx, city)
	return owner, neighborhood
}

func newSafetyDimension(
	t *testing.T,
	s *Service,
	ownerID uint,
	key string,
	required, active bool,
	sortOrder int,
) models.SafetyDimension {
	t.Helper()
	dimension := models.SafetyDimension{
		Key:        key,
		Label:      "Label " + key,
		IsRequired: required,
		IsActive:   active,
		SortOrder:  sortOrder,
	}
	requireNoError(t, s.SaveDimension(ownerID, &dimension))
	return dimension
}

func newSafetyOption(
	t *testing.T,
	s *Service,
	ownerID, dimensionID uint,
	key string,
	active bool,
	sortOrder int,
) models.SafetyOption {
	t.Helper()
	option := models.SafetyOption{
		DimensionID: dimensionID,
		Key:         key,
		Label:       "Label " + key,
		IsActive:    active,
		SortOrder:   sortOrder,
	}
	requireNoError(t, s.SaveOption(ownerID, &option))
	return option
}

func mustCreateSafetyNote(
	t *testing.T,
	s *Service,
	authorID, neighborhoodID uint,
	optionIDs []uint,
	body string,
) *models.Content {
	t.Helper()
	note, err := s.CreateNote(authorID, neighborhoodID, optionIDs, body)
	requireNoError(t, err)
	if note == nil {
		t.Fatal("CreateNote returned a nil note without an error")
	}
	return note
}

// trustedUser creates somebody with a trust of about 2.5.
func trustedUser(t *testing.T, tx *gorm.DB) models.User {
	t.Helper()
	user := testutil.User(t, tx)
	requireNoError(t, tx.Model(&user).Updates(map[string]any{
		"is_verified": true,
		"post_karma":  999,
	}).Error)
	return user
}

// removedPosts gives a user posts that an admin removed. Each costs 0.25 trust.
func removedPosts(t *testing.T, tx *gorm.DB, userID, neighborhoodID uint, count int) {
	t.Helper()
	for range count {
		requireNoError(t, tx.Create(&models.Content{
			Kind:           models.ContentKindPost,
			AuthorID:       userID,
			NeighborhoodID: neighborhoodID,
			Title:          "Removed",
			Body:           "Removed by an admin",
			Status:         models.ContentStatusRemoved,
		}).Error)
	}
}

// trustNow adds up the trust that GET /api/me shows these users.
func trustNow(t *testing.T, s *Service, users ...models.User) float64 {
	t.Helper()
	sum := 0.0
	for _, user := range users {
		var stored models.User
		requireNoError(t, s.DB.First(&stored, user.ID).Error)
		account, err := s.Account(stored)
		requireNoError(t, err)
		sum += account.TrustScore
	}
	return sum
}

func requireFloatClose(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got weight %v; want %v", got, want)
	}
}

func summaryLineByValues(t *testing.T, lines []SummaryLine, want map[string]string) SummaryLine {
	t.Helper()
	for _, line := range lines {
		if maps.Equal(line.Values, want) {
			return line
		}
	}
	t.Fatalf("no summary line with values %v in %+v", want, lines)
	return SummaryLine{}
}

func TestNote_MissingRequired(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	requiredOne := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	requiredOneOption := newSafetyOption(t, s, owner.ID, requiredOne.ID, "bright", true, 1)
	requiredTwo := newSafetyDimension(t, s, owner.ID, "crowds", true, true, 2)
	requiredTwoOption := newSafetyOption(t, s, owner.ID, requiredTwo.ID, "busy", true, 1)
	optional := newSafetyDimension(t, s, owner.ID, "noise", false, true, 3)
	optionalOption := newSafetyOption(t, s, owner.ID, optional.ID, "quiet", true, 1)
	newSafetyDimension(t, s, owner.ID, "retired-required", true, false, 4)

	author := testutil.User(t, tx)

	_, err := s.CreateNote(author.ID, neighborhood.ID, []uint{requiredOneOption.ID}, "")
	requireErrorIs(t, err, ErrInvalid)

	_, err = s.CreateNote(
		author.ID, neighborhood.ID,
		[]uint{requiredOneOption.ID, optionalOption.ID},
		"still missing crowds",
	)
	requireErrorIs(t, err, ErrInvalid)

	note := mustCreateSafetyNote(
		t, s, author.ID, neighborhood.ID,
		[]uint{requiredOneOption.ID, requiredTwoOption.ID},
		"",
	)
	if note.ID == 0 || note.Kind != models.ContentKindNote ||
		note.AuthorID != author.ID || note.NeighborhoodID != neighborhood.ID ||
		note.Body != "" || note.Title != "" || note.URL != "" ||
		note.Status != models.ContentStatusVisible {
		t.Fatalf("unexpected note: %+v", note)
	}

	var values []models.SafetyNoteValue
	requireNoError(t, tx.Where("content_id = ?", note.ID).Order("dimension_id ASC").Find(&values).Error)
	if len(values) != 2 {
		t.Fatalf("note value count = %d; want 2", len(values))
	}
}

func TestNote_TwoFromOneDimension(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	first := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	second := newSafetyOption(t, s, owner.ID, dimension.ID, "dim", true, 2)
	otherDimension := newSafetyDimension(t, s, owner.ID, "crowds", false, true, 2)
	other := newSafetyOption(t, s, owner.ID, otherDimension.ID, "busy", true, 1)

	author := testutil.User(t, tx)

	for _, optionIDs := range [][]uint{
		{first.ID, second.ID},
		{first.ID, second.ID, other.ID},
		{first.ID, first.ID},
	} {
		_, err := s.CreateNote(author.ID, neighborhood.ID, optionIDs, "")
		requireErrorIs(t, err, ErrInvalid)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Content{}).
		Where("author_id = ? AND kind = ?", author.ID, models.ContentKindNote).
		Count(&count).Error)
	if count != 0 {
		t.Fatalf("invalid notes created %d rows; want 0", count)
	}

	mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{first.ID}, "")
}

func TestNote_InactiveOption(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	active := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	retired := newSafetyOption(t, s, owner.ID, dimension.ID, "dim", true, 2)
	retired.IsActive = false
	requireNoError(t, s.SaveOption(owner.ID, &retired))

	retiredDimension := newSafetyDimension(t, s, owner.ID, "crowds", false, false, 2)
	retiredDimensionOption := newSafetyOption(t, s, owner.ID, retiredDimension.ID, "busy", true, 1)

	author := testutil.User(t, tx)

	for _, optionIDs := range [][]uint{
		{retired.ID},
		{active.ID, retired.ID},
		{retiredDimensionOption.ID},
		{active.ID, 999999999},
		{active.ID, 0},
		{0},
	} {
		_, err := s.CreateNote(author.ID, neighborhood.ID, optionIDs, "")
		requireErrorIs(t, err, ErrInvalid)
	}

	mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{active.ID}, "")
}

func TestNote_ValidationAndRestrictions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	author := testutil.User(t, tx)

	_, err := s.CreateNote(author.ID, neighborhood.ID, nil, "")
	requireErrorIs(t, err, ErrInvalid)

	_, err = s.CreateNote(
		author.ID, neighborhood.ID, []uint{option.ID},
		strings.Repeat("x", maxBodyLen+1),
	)
	requireErrorIs(t, err, ErrInvalid)

	emptyBody := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "")
	if emptyBody.Body != "" || emptyBody.Title != "" || emptyBody.URL != "" ||
		emptyBody.Depth != 0 || emptyBody.ParentID != nil || emptyBody.RootID != nil ||
		emptyBody.Upvotes != 0 || emptyBody.Downvotes != 0 || emptyBody.Score != 0 ||
		emptyBody.CreatedAt.IsZero() || emptyBody.UpdatedAt.IsZero() {
		t.Fatalf("unexpected empty-body note: %+v", emptyBody)
	}

	longBody := strings.Repeat("b", maxBodyLen)
	maxBodyNote := mustCreateSafetyNote(
		t, s, author.ID, neighborhood.ID, []uint{option.ID}, longBody,
	)
	if maxBodyNote.Body != longBody {
		t.Fatal("note body was not preserved")
	}

	var value models.SafetyNoteValue
	requireNoError(t, tx.Where("content_id = ?", maxBodyNote.ID).First(&value).Error)
	if value.DimensionID != dimension.ID || value.OptionID != option.ID {
		t.Fatalf("unexpected note value: %+v", value)
	}

	_, err = s.CreateNote(0, neighborhood.ID, []uint{option.ID}, "")
	requireErrorIs(t, err, ErrInvalid)
	_, err = s.CreateNote(author.ID, 0, []uint{option.ID}, "")
	requireErrorIs(t, err, ErrInvalid)
	_, err = s.CreateNote(999999999, neighborhood.ID, []uint{option.ID}, "")
	requireErrorIs(t, err, ErrNotFound)
	_, err = s.CreateNote(author.ID, 999999999, []uint{option.ID}, "")
	requireErrorIs(t, err, ErrNotFound)

	banned := testutil.User(t, tx)
	testutil.Ban(t, tx, banned, nil)
	_, err = s.CreateNote(banned.ID, neighborhood.ID, []uint{option.ID}, "blocked")
	requireErrorIs(t, err, ErrNotAllowed)

	lockedCity := testutil.City(t, tx, "locked")
	lockedNeighborhood := testutil.Neighborhood(t, tx, lockedCity)
	_, err = s.CreateNote(author.ID, lockedNeighborhood.ID, []uint{option.ID}, "locked")
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestSummary_Unconfirmed(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	author := testutil.User(t, tx)
	voter := testutil.User(t, tx)

	note := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "")
	requireNoError(t, s.Vote(voter.ID, note.ID, 1))

	lines, err := s.SafetySummary(neighborhood.ID)
	requireNoError(t, err)
	if len(lines) != 1 {
		t.Fatalf("summary lines = %d; want 1", len(lines))
	}
	line := lines[0]
	if !maps.Equal(line.Values, map[string]string{dimension.Key: option.Key}) {
		t.Fatalf("summary values = %v; want %v", line.Values, map[string]string{dimension.Key: option.Key})
	}
	if line.Supporters != 2 || line.Opposers != 0 {
		t.Fatalf("summary counts = (%d,%d); want (2,0)", line.Supporters, line.Opposers)
	}
	requireFloatClose(t, line.Weight, trustNow(t, s, author, voter))
	if line.Confirmed {
		t.Fatal("summary line with two supporters must be unconfirmed")
	}
}

func TestSummary_Confirmed(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	author := testutil.User(t, tx)
	firstVoter := testutil.User(t, tx)
	secondVoter := trustedUser(t, tx)

	note := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "")
	requireNoError(t, s.Vote(firstVoter.ID, note.ID, 1))
	requireNoError(t, s.Vote(secondVoter.ID, note.ID, 1))

	lines, err := s.SafetySummary(neighborhood.ID)
	requireNoError(t, err)
	if len(lines) != 1 {
		t.Fatalf("summary lines = %d; want 1", len(lines))
	}
	line := lines[0]
	if !maps.Equal(line.Values, map[string]string{dimension.Key: option.Key}) {
		t.Fatalf("summary values = %v", line.Values)
	}
	if line.Supporters != 3 || line.Opposers != 0 {
		t.Fatalf("summary counts = (%d,%d); want (3,0)", line.Supporters, line.Opposers)
	}
	requireFloatClose(t, line.Weight, trustNow(t, s, author, firstVoter, secondVoter))
	if !line.Confirmed {
		t.Fatal("summary line with three supporters and positive weight must be confirmed")
	}
}

func TestSummary_CountsUserOnce(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	firstDimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	firstOption := newSafetyOption(t, s, owner.ID, firstDimension.ID, "bright", true, 1)
	secondDimension := newSafetyDimension(t, s, owner.ID, "crowds", false, true, 2)
	secondOption := newSafetyOption(t, s, owner.ID, secondDimension.ID, "busy", true, 1)

	firstAuthor := testutil.User(t, tx)
	upvoter := testutil.User(t, tx)
	firstNote := mustCreateSafetyNote(t, s, firstAuthor.ID, neighborhood.ID, []uint{firstOption.ID}, "one")
	secondNote := mustCreateSafetyNote(t, s, firstAuthor.ID, neighborhood.ID, []uint{firstOption.ID}, "two")
	requireNoError(t, s.Vote(upvoter.ID, firstNote.ID, 1))
	requireNoError(t, s.Vote(upvoter.ID, secondNote.ID, 1))

	secondAuthor := testutil.User(t, tx)
	downvoter := testutil.User(t, tx)
	thirdNote := mustCreateSafetyNote(
		t, s, secondAuthor.ID, neighborhood.ID,
		[]uint{firstOption.ID, secondOption.ID}, "three",
	)
	fourthNote := mustCreateSafetyNote(
		t, s, secondAuthor.ID, neighborhood.ID,
		[]uint{firstOption.ID, secondOption.ID}, "four",
	)
	requireNoError(t, s.Vote(downvoter.ID, thirdNote.ID, -1))
	requireNoError(t, s.Vote(downvoter.ID, fourthNote.ID, -1))

	lines, err := s.SafetySummary(neighborhood.ID)
	requireNoError(t, err)
	if len(lines) != 2 {
		t.Fatalf("summary lines = %d; want 2", len(lines))
	}

	firstLine := summaryLineByValues(t, lines, map[string]string{
		firstDimension.Key: firstOption.Key,
	})
	if firstLine.Supporters != 2 || firstLine.Opposers != 0 {
		t.Fatalf("first group counts = (%d,%d); want (2,0)", firstLine.Supporters, firstLine.Opposers)
	}
	requireFloatClose(t, firstLine.Weight, trustNow(t, s, firstAuthor, upvoter))

	secondLine := summaryLineByValues(t, lines, map[string]string{
		firstDimension.Key:  firstOption.Key,
		secondDimension.Key: secondOption.Key,
	})
	if secondLine.Supporters != 1 || secondLine.Opposers != 1 {
		t.Fatalf("second group counts = (%d,%d); want (1,1)", secondLine.Supporters, secondLine.Opposers)
	}
	requireFloatClose(t, secondLine.Weight, trustNow(t, s, secondAuthor)-trustNow(t, s, downvoter))
	if secondLine.Confirmed {
		t.Fatal("group with as many opposers as supporters must not be confirmed")
	}
}

func TestSummary_Downvotes(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	author := testutil.User(t, tx)
	supporter := testutil.User(t, tx)
	opposer := testutil.User(t, tx)

	firstNote := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "one")
	secondNote := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "two")

	requireNoError(t, s.Vote(supporter.ID, firstNote.ID, 1))
	requireNoError(t, s.Vote(supporter.ID, secondNote.ID, -1))
	requireNoError(t, s.Vote(opposer.ID, firstNote.ID, -1))
	requireNoError(t, s.Vote(opposer.ID, secondNote.ID, -1))

	lines, err := s.SafetySummary(neighborhood.ID)
	requireNoError(t, err)
	if len(lines) != 1 {
		t.Fatalf("summary lines = %d; want 1", len(lines))
	}
	line := lines[0]
	if line.Supporters != 2 || line.Opposers != 1 {
		t.Fatalf("summary counts = (%d,%d); want (2,1)", line.Supporters, line.Opposers)
	}
	requireFloatClose(t, line.Weight, trustNow(t, s, author, supporter)-trustNow(t, s, opposer))
	if line.Confirmed {
		t.Fatal("group below threshold must not be confirmed")
	}
}

func TestSummary_IgnoresBanned(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	author := testutil.User(t, tx)
	firstVoter := testutil.User(t, tx)
	secondVoter := testutil.User(t, tx)
	bannedUpvoter := trustedUser(t, tx)
	bannedDownvoter := trustedUser(t, tx)
	bannedAuthor := trustedUser(t, tx)

	note := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "note")
	mustCreateSafetyNote(t, s, bannedAuthor.ID, neighborhood.ID, []uint{option.ID}, "banned note")
	requireNoError(t, s.Vote(firstVoter.ID, note.ID, 1))
	requireNoError(t, s.Vote(secondVoter.ID, note.ID, 1))
	requireNoError(t, s.Vote(bannedUpvoter.ID, note.ID, 1))
	requireNoError(t, s.Vote(bannedDownvoter.ID, note.ID, -1))

	testutil.Ban(t, tx, bannedUpvoter, nil)
	testutil.Ban(t, tx, bannedDownvoter, nil)
	testutil.Ban(t, tx, bannedAuthor, nil)

	lines, err := s.SafetySummary(neighborhood.ID)
	requireNoError(t, err)
	if len(lines) != 1 {
		t.Fatalf("summary lines = %d; want 1", len(lines))
	}
	line := lines[0]
	if line.Supporters != 3 || line.Opposers != 0 {
		t.Fatalf("summary counts = (%d,%d); want (3,0)", line.Supporters, line.Opposers)
	}
	requireFloatClose(t, line.Weight, trustNow(t, s, author, firstVoter, secondVoter))
	if !line.Confirmed {
		t.Fatal("summary line should be confirmed after banned users are ignored")
	}
}

func TestSummary_RequiresPositiveWeight(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	author := testutil.User(t, tx)
	voterOne := testutil.User(t, tx)
	voterTwo := testutil.User(t, tx)
	voterThree := testutil.User(t, tx)
	// Four supporters with little trust weigh less than one trusted opposer.
	for _, supporter := range []models.User{author, voterOne, voterTwo, voterThree} {
		removedPosts(t, tx, supporter.ID, neighborhood.ID, 3)
	}
	opposer := trustedUser(t, tx)

	note := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "")
	requireNoError(t, s.Vote(voterOne.ID, note.ID, 1))
	requireNoError(t, s.Vote(voterTwo.ID, note.ID, 1))
	requireNoError(t, s.Vote(voterThree.ID, note.ID, 1))
	requireNoError(t, s.Vote(opposer.ID, note.ID, -1))

	lines, err := s.SafetySummary(neighborhood.ID)
	requireNoError(t, err)
	if len(lines) != 1 {
		t.Fatalf("summary lines = %d; want 1", len(lines))
	}
	line := lines[0]
	if line.Supporters != 4 || line.Opposers != 1 {
		t.Fatalf("summary counts = (%d,%d); want (4,1)", line.Supporters, line.Opposers)
	}
	if line.Weight >= 0 {
		t.Fatalf("weight = %v; want it below 0", line.Weight)
	}
	requireFloatClose(t, line.Weight,
		trustNow(t, s, author, voterOne, voterTwo, voterThree)-trustNow(t, s, opposer))
	if line.Confirmed {
		t.Fatal("group with non-positive weight must not be confirmed")
	}
}

func TestSummary_Ordering(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	firstOption := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	secondOption := newSafetyOption(t, s, owner.ID, dimension.ID, "dim", true, 2)
	otherDimension := newSafetyDimension(t, s, owner.ID, "crowds", false, true, 2)
	otherOption := newSafetyOption(t, s, owner.ID, otherDimension.ID, "busy", true, 1)

	// Confirmed group: three new supporters, weight about 3.
	confirmedAuthor := testutil.User(t, tx)
	confirmedVoterOne := testutil.User(t, tx)
	confirmedVoterTwo := testutil.User(t, tx)
	confirmedNote := mustCreateSafetyNote(
		t, s, confirmedAuthor.ID, neighborhood.ID, []uint{firstOption.ID}, "",
	)
	requireNoError(t, s.Vote(confirmedVoterOne.ID, confirmedNote.ID, 1))
	requireNoError(t, s.Vote(confirmedVoterTwo.ID, confirmedNote.ID, 1))

	// Unconfirmed group with weight about 5 and only two supporters.
	heavyAuthor := trustedUser(t, tx)
	heavyVoter := trustedUser(t, tx)
	heavyNote := mustCreateSafetyNote(
		t, s, heavyAuthor.ID, neighborhood.ID, []uint{secondOption.ID}, "",
	)
	requireNoError(t, s.Vote(heavyVoter.ID, heavyNote.ID, 1))

	// Second unconfirmed group with weight about 1.
	lightAuthor := testutil.User(t, tx)
	mustCreateSafetyNote(
		t, s, lightAuthor.ID, neighborhood.ID,
		[]uint{firstOption.ID, otherOption.ID}, "",
	)

	lines, err := s.SafetySummary(neighborhood.ID)
	requireNoError(t, err)
	if len(lines) != 3 {
		t.Fatalf("summary lines = %d; want 3", len(lines))
	}
	if !lines[0].Confirmed || lines[1].Confirmed || lines[2].Confirmed {
		t.Fatalf("unexpected confirmation order: %+v", lines)
	}
	if !maps.Equal(lines[0].Values, map[string]string{dimension.Key: firstOption.Key}) {
		t.Fatalf("first line values = %v", lines[0].Values)
	}
	requireFloatClose(t, lines[0].Weight, trustNow(t, s, confirmedAuthor, confirmedVoterOne, confirmedVoterTwo))
	if !maps.Equal(lines[1].Values, map[string]string{dimension.Key: secondOption.Key}) {
		t.Fatalf("second line values = %v", lines[1].Values)
	}
	requireFloatClose(t, lines[1].Weight, trustNow(t, s, heavyAuthor, heavyVoter))
	if !maps.Equal(lines[2].Values, map[string]string{
		dimension.Key:      firstOption.Key,
		otherDimension.Key: otherOption.Key,
	}) {
		t.Fatalf("third line values = %v", lines[2].Values)
	}
	requireFloatClose(t, lines[2].Weight, trustNow(t, s, lightAuthor))
}

func TestSummary_StableOrderOnTies(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	firstOption := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	secondOption := newSafetyOption(t, s, owner.ID, dimension.ID, "dim", true, 2)

	// Different karma gives trust values whose sum depends on the order.
	author := testutil.User(t, tx)
	firstVoter := testutil.User(t, tx)
	secondVoter := testutil.User(t, tx)
	for i, user := range []models.User{author, firstVoter, secondVoter} {
		requireNoError(t, tx.Model(&user).Update("post_karma", 1+i).Error)
	}

	for _, option := range []models.SafetyOption{firstOption, secondOption} {
		note := mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "")
		requireNoError(t, s.Vote(firstVoter.ID, note.ID, 1))
		requireNoError(t, s.Vote(secondVoter.ID, note.ID, 1))
	}

	var want []SummaryLine
	for round := 0; round < 50; round++ {
		lines, err := s.SafetySummary(neighborhood.ID)
		requireNoError(t, err)
		if len(lines) != 2 {
			t.Fatalf("round %d: summary lines = %d; want 2", round, len(lines))
		}
		if lines[0].Weight != lines[1].Weight {
			t.Fatalf("round %d: weights = %v and %v; want equal",
				round, lines[0].Weight, lines[1].Weight)
		}
		if want == nil {
			want = lines
		}
		for i := range lines {
			if !maps.Equal(lines[i].Values, want[i].Values) {
				t.Fatalf("round %d: line %d = %v; want %v",
					round, i, lines[i].Values, want[i].Values)
			}
		}
	}
}

// safetyNoteBy makes a neighborhood with one safety note by author.
func safetyNoteBy(t *testing.T, tx *gorm.DB, s *Service, author models.User) (models.User, models.Neighborhood) {
	t.Helper()
	owner, neighborhood := safetySetup(t, tx, "open")
	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "")
	return owner, neighborhood
}

func summaryWeight(t *testing.T, s *Service, neighborhoodID uint) float64 {
	t.Helper()
	lines, err := s.SafetySummary(neighborhoodID)
	requireNoError(t, err)
	if len(lines) != 1 {
		t.Fatalf("summary lines = %d; want 1", len(lines))
	}
	return lines[0].Weight
}

// One visible note is one of the 20 contributions that are worth 0.25 trust.
const oneNoteTrust = 0.25 / 20

func TestSafetySummary_TrustWithoutRating(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	requireNoError(t, tx.Model(&author).Updates(map[string]any{
		"is_verified":   true,
		"post_karma":    60,
		"comment_karma": 39,
		"created_at":    s.Now().Add(-365 * 24 * time.Hour),
	}).Error)
	_, neighborhood := safetyNoteBy(t, tx, s, author)

	// 1, a year 0.5, verified 0.5 and a karma of 99 two thirds.
	requireFloatClose(t, summaryWeight(t, s, neighborhood.ID), 2+2.0/3+oneNoteTrust)
}

func TestSafetySummary_TrustAfterRemovedPosts(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	_, neighborhood := safetyNoteBy(t, tx, s, author)
	requireFloatClose(t, summaryWeight(t, s, neighborhood.ID), 1+oneNoteTrust)

	removedPosts(t, tx, author.ID, neighborhood.ID, 2)
	requireFloatClose(t, summaryWeight(t, s, neighborhood.ID), 0.5+oneNoteTrust)
}

func TestSafetySummary_TrustMaxChange(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := trustedUser(t, tx)
	owner, neighborhood := safetyNoteBy(t, tx, s, author)
	requireFloatClose(t, summaryWeight(t, s, neighborhood.ID), 2.5+oneNoteTrust)

	requireNoError(t, s.SaveSetting(owner.ID, "trust_max", 2))
	requireFloatClose(t, summaryWeight(t, s, neighborhood.ID), 2)
}

func TestSafetySummary_IgnoresStoredTrust(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author := testutil.User(t, tx)
	_, neighborhood := safetyNoteBy(t, tx, s, author)
	requireNoError(t, tx.Model(&author).Update("trust_score", 2.75).Error)

	requireFloatClose(t, summaryWeight(t, s, neighborhood.ID), 1+oneNoteTrust)

	var stored models.User
	requireNoError(t, tx.First(&stored, author.ID).Error)
	if stored.TrustScore != 2.75 {
		t.Fatalf("stored trust = %v; the summary must not write it", stored.TrustScore)
	}
}

func TestSummary_Restrictions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, openNeighborhood := safetySetup(t, tx, "open")

	lines, err := s.SafetySummary(openNeighborhood.ID)
	requireNoError(t, err)
	if lines == nil || len(lines) != 0 {
		t.Fatalf("empty neighborhood summary = %#v; want empty non-nil slice", lines)
	}

	_, err = s.SafetySummary(0)
	requireErrorIs(t, err, ErrInvalid)
	_, err = s.SafetySummary(999999999)
	requireErrorIs(t, err, ErrNotFound)

	lockedCity := testutil.City(t, tx, "locked")
	lockedNeighborhood := testutil.Neighborhood(t, tx, lockedCity)
	_, err = s.SafetySummary(lockedNeighborhood.ID)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestDimensions_NewDimension(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, _ := safetySetup(t, tx, "open")

	late := newSafetyDimension(t, s, owner.ID, "crowds", false, true, 20)
	early := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 10)
	hidden := newSafetyDimension(t, s, owner.ID, "hidden", false, false, 1)

	lateOption := newSafetyOption(t, s, owner.ID, late.ID, "busy", true, 1)
	earlySecond := newSafetyOption(t, s, owner.ID, early.ID, "dim", true, 2)
	earlyFirst := newSafetyOption(t, s, owner.ID, early.ID, "bright", true, 1)
	newSafetyOption(t, s, owner.ID, early.ID, "retired", false, 0)

	dimensions, err := s.Dimensions()
	requireNoError(t, err)
	if len(dimensions) != 2 {
		t.Fatalf("dimensions = %d; want 2", len(dimensions))
	}
	if dimensions[0].ID != early.ID || dimensions[1].ID != late.ID {
		t.Fatalf("dimension order = [%d,%d]; want [%d,%d]",
			dimensions[0].ID, dimensions[1].ID, early.ID, late.ID)
	}
	if len(dimensions[0].Options) != 2 ||
		dimensions[0].Options[0].ID != earlyFirst.ID ||
		dimensions[0].Options[1].ID != earlySecond.ID {
		t.Fatalf("early options = %+v; want [%d,%d]",
			dimensions[0].Options, earlyFirst.ID, earlySecond.ID)
	}
	if len(dimensions[1].Options) != 1 || dimensions[1].Options[0].ID != lateOption.ID {
		t.Fatalf("late options = %+v; want [%d]", dimensions[1].Options, lateOption.ID)
	}

	// Retirement keeps the rows and removes them from Dimensions.
	earlySecond.IsActive = false
	requireNoError(t, s.SaveOption(owner.ID, &earlySecond))
	hidden.IsActive = true
	requireNoError(t, s.SaveDimension(owner.ID, &hidden))
	hidden.IsActive = false
	requireNoError(t, s.SaveDimension(owner.ID, &hidden))

	dimensions, err = s.Dimensions()
	requireNoError(t, err)
	if len(dimensions) != 2 {
		t.Fatalf("dimensions after retirement = %d; want 2", len(dimensions))
	}
	if len(dimensions[0].Options) != 1 || dimensions[0].Options[0].ID != earlyFirst.ID {
		t.Fatalf("options after retirement = %+v", dimensions[0].Options)
	}
	for _, check := range []struct {
		model any
		id    uint
	}{
		{&models.SafetyOption{}, earlySecond.ID},
		{&models.SafetyDimension{}, hidden.ID},
	} {
		var count int64
		requireNoError(t, tx.Model(check.model).Where("id = ?", check.id).Count(&count).Error)
		if count != 1 {
			t.Fatalf("retired row %T id=%d count=%d; want 1", check.model, check.id, count)
		}
	}
}

func TestDimensions_ManagePermissionsAndValidation(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, neighborhood := safetySetup(t, tx, "open")

	ordinary := testutil.User(t, tx)
	dimension := models.SafetyDimension{Key: "perm-dim", Label: "Perm Dim", IsActive: true}
	requireErrorIs(t, s.SaveDimension(ordinary.ID, &dimension), ErrNotAllowed)

	wrongAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermCitiesManage, GrantedByID: owner.ID,
	})
	requireErrorIs(t, s.SaveDimension(wrongAdmin.ID, &dimension), ErrNotAllowed)

	cityAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermSafetyManage, GrantedByID: owner.ID, CityID: &neighborhood.CityID,
	})
	requireErrorIs(t, s.SaveDimension(cityAdmin.ID, &dimension), ErrNotAllowed)

	bannedAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermSafetyManage, GrantedByID: owner.ID,
	})
	testutil.Ban(t, tx, bannedAdmin, nil)
	requireErrorIs(t, s.SaveDimension(bannedAdmin.ID, &dimension), ErrNotAllowed)

	validAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermSafetyManage, GrantedByID: owner.ID,
	})
	dimension = models.SafetyDimension{
		Key: "  perm-dim  ", Label: "  Perm Dim  ", IsRequired: true, IsActive: true, SortOrder: 3,
	}
	requireNoError(t, s.SaveDimension(validAdmin.ID, &dimension))
	if dimension.ID == 0 || dimension.Key != "perm-dim" || dimension.Label != "Perm Dim" {
		t.Fatalf("unexpected saved dimension: %+v", dimension)
	}

	requireErrorIs(t, s.SaveDimension(validAdmin.ID, nil), ErrInvalid)
	requireErrorIs(t, s.SaveDimension(0, &models.SafetyDimension{Key: "x", Label: "X"}), ErrInvalid)
	for _, bad := range []models.SafetyDimension{
		{Key: "", Label: "Label", IsActive: true},
		{Key: "   ", Label: "Label", IsActive: true},
		{Key: "key", Label: "", IsActive: true},
		{Key: strings.Repeat("k", maxSafetyKeyLen+1), Label: "Label", IsActive: true},
		{Key: "key", Label: strings.Repeat("l", maxSafetyLabelLen+1), IsActive: true},
	} {
		bad := bad
		requireErrorIs(t, s.SaveDimension(validAdmin.ID, &bad), ErrInvalid)
	}
	requireErrorIs(t, s.SaveDimension(validAdmin.ID, &models.SafetyDimension{
		Key: dimension.Key, Label: "Duplicate", IsActive: true,
	}), ErrConflict)
	requireErrorIs(t, s.SaveDimension(validAdmin.ID, &models.SafetyDimension{
		ID: 999999999, Key: "missing-dim", Label: "Missing", IsActive: true,
	}), ErrNotFound)

	option := models.SafetyOption{
		DimensionID: dimension.ID, Key: "  bright  ", Label: "  Bright  ", IsActive: true, SortOrder: 2,
	}
	requireErrorIs(t, s.SaveOption(ordinary.ID, &option), ErrNotAllowed)
	requireErrorIs(t, s.SaveOption(validAdmin.ID, nil), ErrInvalid)
	requireErrorIs(t, s.SaveOption(0, &models.SafetyOption{
		DimensionID: dimension.ID, Key: "x", Label: "X",
	}), ErrInvalid)
	for _, bad := range []models.SafetyOption{
		{DimensionID: 0, Key: "bright", Label: "Bright"},
		{DimensionID: dimension.ID, Key: "", Label: "Bright"},
		{DimensionID: dimension.ID, Key: "bright", Label: "   "},
		{DimensionID: dimension.ID, Key: strings.Repeat("k", maxSafetyKeyLen+1), Label: "Bright"},
		{DimensionID: dimension.ID, Key: "bright", Label: strings.Repeat("l", maxSafetyLabelLen+1)},
	} {
		bad := bad
		requireErrorIs(t, s.SaveOption(validAdmin.ID, &bad), ErrInvalid)
	}
	requireErrorIs(t, s.SaveOption(validAdmin.ID, &models.SafetyOption{
		DimensionID: 999999999, Key: "bright", Label: "Bright",
	}), ErrNotFound)

	requireNoError(t, s.SaveOption(validAdmin.ID, &option))
	if option.ID == 0 || option.Key != "bright" || option.Label != "Bright" {
		t.Fatalf("unexpected saved option: %+v", option)
	}
	requireErrorIs(t, s.SaveOption(validAdmin.ID, &models.SafetyOption{
		DimensionID: dimension.ID, Key: option.Key, Label: "Duplicate",
	}), ErrConflict)

	secondDimension := newSafetyDimension(t, s, validAdmin.ID, "second-dim", false, true, 4)
	secondOption := newSafetyOption(t, s, validAdmin.ID, secondDimension.ID, option.Key, true, 1)
	if secondOption.ID == 0 || secondOption.Key != option.Key {
		t.Fatalf("same option key in another dimension failed: %+v", secondOption)
	}

	move := option
	move.DimensionID = secondDimension.ID
	requireErrorIs(t, s.SaveOption(validAdmin.ID, &move), ErrInvalid)
	var storedOption models.SafetyOption
	requireNoError(t, tx.First(&storedOption, option.ID).Error)
	if storedOption.DimensionID != dimension.ID {
		t.Fatalf("option moved to dimension %d; want %d", storedOption.DimensionID, dimension.ID)
	}
	requireErrorIs(t, s.SaveOption(validAdmin.ID, &models.SafetyOption{
		ID: 999999999, DimensionID: dimension.ID, Key: "missing-option", Label: "Missing",
	}), ErrNotFound)
}

func TestDetail_Contents(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, _ := safetySetup(t, tx, "open")
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)

	dimension := newSafetyDimension(t, s, owner.ID, "lighting", true, true, 1)
	option := newSafetyOption(t, s, owner.ID, dimension.ID, "bright", true, 1)
	author := testutil.User(t, tx)
	mustCreateSafetyNote(t, s, author.ID, neighborhood.ID, []uint{option.ID}, "note")

	// Produce the score through T10 rather than inserting it directly.
	for i := 0; i < 3; i++ {
		user := testutil.User(t, tx)
		requireNoError(t, s.SaveRating(models.Rating{
			UserID:         user.ID,
			NeighborhoodID: neighborhood.ID,
			Overall:        4,
			DaySafety:      4,
			NightSafety:    3,
			TheftRisk:      2,
			SoloComfort:    4,
			Familiarity:    2,
		}))
	}

	base := testNow.Add(-10 * time.Hour)
	reviewIDs := make([]uint, 0, 6)
	for i := 0; i < 6; i++ {
		review := models.Content{
			Kind:           models.ContentKindReview,
			AuthorID:       author.ID,
			NeighborhoodID: neighborhood.ID,
			Title:          fmt.Sprintf("review %d", i),
			Body:           "review body",
			Status:         models.ContentStatusVisible,
			CreatedAt:      base.Add(time.Duration(i) * time.Minute),
		}
		requireNoError(t, tx.Create(&review).Error)
		reviewIDs = append(reviewIDs, review.ID)
	}
	removedReview := models.Content{
		Kind:           models.ContentKindReview,
		AuthorID:       author.ID,
		NeighborhoodID: neighborhood.ID,
		Title:          "removed review",
		Body:           "review body",
		Status:         models.ContentStatusRemoved,
		CreatedAt:      base.Add(30 * time.Minute),
	}
	requireNoError(t, tx.Create(&removedReview).Error)
	post := models.Content{
		Kind:           models.ContentKindPost,
		AuthorID:       author.ID,
		NeighborhoodID: neighborhood.ID,
		Title:          "not a review or tip",
		Body:           "post body",
		Status:         models.ContentStatusVisible,
		CreatedAt:      base.Add(40 * time.Minute),
	}
	requireNoError(t, tx.Create(&post).Error)

	tipScores := []int{1, 5, 3, 5, 2, 0}
	tipIDs := make([]uint, 0, len(tipScores))
	for i, score := range tipScores {
		tip := models.Content{
			Kind:           models.ContentKindTip,
			AuthorID:       author.ID,
			NeighborhoodID: neighborhood.ID,
			Title:          fmt.Sprintf("tip %d", i),
			Body:           "tip body",
			Status:         models.ContentStatusVisible,
			Score:          score,
			CreatedAt:      base.Add(time.Duration(i) * time.Minute),
		}
		requireNoError(t, tx.Create(&tip).Error)
		tipIDs = append(tipIDs, tip.ID)
	}

	detail, err := s.NeighborhoodDetail(neighborhood.ID)
	requireNoError(t, err)
	if detail == nil || detail.Neighborhood.ID != neighborhood.ID ||
		detail.Neighborhood.Name != neighborhood.Name {
		t.Fatalf("unexpected detail neighborhood: %+v", detail)
	}
	if detail.Score == nil || detail.Score.RatingCount != 3 || detail.Score.Overall == nil {
		t.Fatalf("detail score = %+v; want generated three-rating score", detail.Score)
	}

	wantReviews := []uint{reviewIDs[5], reviewIDs[4], reviewIDs[3], reviewIDs[2], reviewIDs[1]}
	if len(detail.Reviews) != len(wantReviews) {
		t.Fatalf("reviews = %d; want %d", len(detail.Reviews), len(wantReviews))
	}
	for i, wantID := range wantReviews {
		if detail.Reviews[i].ID != wantID {
			t.Fatalf("review %d id = %d; want %d", i, detail.Reviews[i].ID, wantID)
		}
	}

	wantTips := []uint{tipIDs[3], tipIDs[1], tipIDs[2], tipIDs[4], tipIDs[0]}
	if len(detail.Tips) != len(wantTips) {
		t.Fatalf("tips = %d; want %d", len(detail.Tips), len(wantTips))
	}
	for i, wantID := range wantTips {
		if detail.Tips[i].ID != wantID {
			t.Fatalf("tip %d id = %d; want %d", i, detail.Tips[i].ID, wantID)
		}
	}

	if len(detail.Safety) != 1 {
		t.Fatalf("detail safety lines = %d; want 1", len(detail.Safety))
	}
	if !maps.Equal(detail.Safety[0].Values, map[string]string{
		dimension.Key: option.Key,
	}) {
		t.Fatalf("detail safety values = %v", detail.Safety[0].Values)
	}
	if detail.Safety[0].Supporters != 1 || detail.Safety[0].Opposers != 0 {
		t.Fatalf("detail safety counts = (%d,%d); want (1,0)",
			detail.Safety[0].Supporters, detail.Safety[0].Opposers)
	}
}

func TestDetail_NoScoreAndRestrictions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, neighborhood := safetySetup(t, tx, "open")

	detail, err := s.NeighborhoodDetail(neighborhood.ID)
	requireNoError(t, err)
	if detail == nil || detail.Score != nil {
		t.Fatalf("empty detail = %+v; want nil score", detail)
	}
	if detail.Reviews == nil || detail.Tips == nil || detail.Safety == nil {
		t.Fatalf("empty detail lists must be non-nil: %+v", detail)
	}
	if len(detail.Reviews) != 0 || len(detail.Tips) != 0 || len(detail.Safety) != 0 {
		t.Fatalf("empty detail has unexpected content: %+v", detail)
	}

	_, err = s.NeighborhoodDetail(0)
	requireErrorIs(t, err, ErrInvalid)
	_, err = s.NeighborhoodDetail(999999999)
	requireErrorIs(t, err, ErrNotFound)

	lockedCity := testutil.City(t, tx, "locked")
	lockedNeighborhood := testutil.Neighborhood(t, tx, lockedCity)
	_, err = s.NeighborhoodDetail(lockedNeighborhood.ID)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestCreateNote_TooManyOptions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, neighborhood := safetySetup(t, tx, "open")
	author := testutil.User(t, tx)
	for _, count := range []int{maxNoteOptions + 1, 70_000} {
		ids := make([]uint, count)
		for i := range ids {
			ids[i] = uint(i + 1)
		}
		_, err := s.CreateNote(author.ID, neighborhood.ID, ids, "")
		requireErrorIs(t, err, ErrInvalid)
	}
}
