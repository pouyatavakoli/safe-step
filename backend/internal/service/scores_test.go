package service

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

// publish publishes a review with stars for the first aspects.
func publish(t *testing.T, s *Service, authorID, neighborhoodID uint, values ...int) *models.Content {
	t.Helper()
	review, err := s.CreateReview(authorID, neighborhoodID, ReviewDraft{Aspects: stars(testAspects(t, s.DB), values...)})
	requireNoError(t, err)
	return review
}

// newAuthor is an account from this moment, so its trust is 1 before it writes.
func newAuthor(t *testing.T, tx *gorm.DB) models.User {
	t.Helper()
	user := testutil.User(t, tx)
	requireNoError(t, tx.Model(&user).UpdateColumn("created_at", testNow).Error)
	return user
}

// oneReviewTrust is the trust of a new account with one contribution.
const oneReviewTrust = 1 + 0.25/20

func TestScores_OneReviewIsEnoughForAScore(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, place := contentPlace(t, tx, "open")

	publish(t, s, newAuthor(t, tx).ID, place.ID, 0, 5, 3)

	requireScores(t, tx, place.ID, 1, 4, 0, 5, 3)
	requireFloatClose(t, storedScore(t, tx, place.ID).Confidence, oneReviewTrust/(oneReviewTrust+10))
	detail, err := s.NeighborhoodDetail(place.ID)
	requireNoError(t, err)
	if detail.Score.Enough || len(detail.Score.Aspects) != 2 ||
		detail.Score.Aspects[0].Key != "night" || detail.Score.Aspects[0].Enough {
		t.Fatalf("score = %+v; want night and phone, not enough yet", detail.Score)
	}
}

// Each aspect has its own count, so one can be rated enough before another.
func TestScores_EnoughForEachAspect(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, place := contentPlace(t, tx, "open")
	publish(t, s, author.ID, place.ID, 4, 2)
	publish(t, s, author.ID, place.ID, 4, 2)
	publish(t, s, author.ID, place.ID, 4)

	detail, err := s.NeighborhoodDetail(place.ID)
	requireNoError(t, err)
	score := detail.Score
	if !score.Enough || !score.Aspects[0].Enough || score.Aspects[0].ReviewCount != 3 ||
		score.Aspects[1].Enough || score.Aspects[1].ReviewCount != 2 {
		t.Fatalf("score = %+v; want day enough and night not", score)
	}
}

func TestScores_TextOnlyReviewHasNone(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, place := contentPlace(t, tx, "open")
	review, err := s.CreateReview(author.ID, place.ID, ReviewDraft{Body: "Quiet"})
	requireNoError(t, err)
	requireNoError(t, s.Vote(testutil.User(t, tx).ID, review.ID, 1))
	requireNoError(t, s.Delete(author.ID, review.ID))

	detail, err := s.NeighborhoodDetail(place.ID)
	requireNoError(t, err)
	if detail.Score != nil {
		t.Fatalf("score = %+v; want none", detail.Score)
	}
}

// One person wrote both reviews, so only the votes make them weigh differently.
func TestScores_FollowVotes(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, place := contentPlace(t, tx, "open")
	good := publish(t, s, author.ID, place.ID, 5)
	bad := publish(t, s, author.ID, place.ID, 1)
	requireScores(t, tx, place.ID, 2, 3, 3)

	voter := testutil.User(t, tx)
	requireNoError(t, s.Vote(voter.ID, good.ID, 1)) // 2 to 1
	requireScores(t, tx, place.ID, 2, 11.0/3, 11.0/3)
	requireNoError(t, s.Vote(voter.ID, bad.ID, -1)) // 2 to 0.5
	requireScores(t, tx, place.ID, 2, 4.2, 4.2)
	requireNoError(t, s.Vote(voter.ID, good.ID, 0)) // 1 to 0.5
	requireScores(t, tx, place.ID, 2, 11.0/3, 11.0/3)
}

func TestScores_FollowEditAndDelete(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, place := contentPlace(t, tx, "open")
	ids := testAspects(t, tx)
	first := publish(t, s, author.ID, place.ID, 5, 5)
	second := publish(t, s, author.ID, place.ID, 1)
	requireScores(t, tx, place.ID, 2, 3, 3, 5)

	requireNoError(t, s.EditReview(author.ID, first.ID, ReviewDraft{Aspects: stars(ids, 3, 0, 1)}))
	requireScores(t, tx, place.ID, 2, 1.5, 2, 0, 1)
	// Without stars it does not count any more.
	requireNoError(t, s.EditReview(author.ID, first.ID, ReviewDraft{Body: "Only text"}))
	requireScores(t, tx, place.ID, 1, 1, 1)
	requireNoError(t, s.EditReview(author.ID, first.ID, ReviewDraft{Aspects: stars(ids, 0, 4)}))
	requireScores(t, tx, place.ID, 2, 2.5, 1, 4)

	requireNoError(t, s.Delete(author.ID, first.ID))
	requireScores(t, tx, place.ID, 1, 1, 1)
	requireNoError(t, s.Delete(author.ID, second.ID))
	requireScores(t, tx, place.ID, 0, 0)
	if confidence := storedScore(t, tx, place.ID).Confidence; confidence != 0 {
		t.Fatalf("confidence = %v; want 0", confidence)
	}
	detail, err := s.NeighborhoodDetail(place.ID)
	requireNoError(t, err)
	if detail.Score == nil || detail.Score.Overall != nil || detail.Score.Enough {
		t.Fatalf("score = %+v; want one without an overall", detail.Score)
	}
}

func TestScores_FollowModeration(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, place := contentPlace(t, tx, "open")
	publish(t, s, author.ID, place.ID, 4)
	bad := publish(t, s, author.ID, place.ID, 0, 1)
	requireScores(t, tx, place.ID, 2, 2.5, 4, 1)

	requireNoError(t, s.SetRemoved(owner.ID, bad.ID, true, "Spam"))
	requireScores(t, tx, place.ID, 1, 4, 4)
	requireNoError(t, s.SetRemoved(owner.ID, bad.ID, false, "A mistake"))
	requireScores(t, tx, place.ID, 2, 2.5, 4, 1)

	requireNoError(t, s.Report(testutil.User(t, tx).ID, bad.ID, "Spam", ""))
	var report models.Report
	requireNoError(t, tx.First(&report).Error)
	requireNoError(t, s.Resolve(owner.ID, report.ID, true))
	requireScores(t, tx, place.ID, 1, 4, 4)
	requireNoError(t, s.Resolve(owner.ID, report.ID, false))
	requireScores(t, tx, place.ID, 2, 2.5, 4, 1)
}

func TestScores_FollowBans(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	other, first := contentPlace(t, tx, "open")
	_, second := contentPlace(t, tx, "open")
	author := testutil.User(t, tx)
	publish(t, s, other.ID, first.ID, 2)
	publish(t, s, author.ID, first.ID, 5)
	publish(t, s, author.ID, second.ID, 3)

	ban, err := s.Ban(owner.ID, author.ID, "Spam")
	requireNoError(t, err)
	requireScores(t, tx, first.ID, 1, 2, 2)
	requireScores(t, tx, second.ID, 0, 0)
	requireNoError(t, s.LiftBan(owner.ID, ban.ID))
	if got := storedScore(t, tx, first.ID).ReviewCount; got != 2 {
		t.Fatalf("review count after the ban = %d; want 2", got)
	}
	requireScores(t, tx, second.ID, 1, 3, 3)
}

// The overall score leaves out an aspect that is switched off, and a review that
// rates nothing else does not count.
func TestScores_FollowAspects(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, place := contentPlace(t, tx, "open")
	publish(t, s, author.ID, place.ID, 5, 1)
	publish(t, s, author.ID, place.ID, 0, 1)
	requireScores(t, tx, place.ID, 2, 2, 5, 1)

	night := testAspects(t, tx)[1]
	change := func(active bool) {
		t.Helper()
		requireNoError(t, s.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&models.Aspect{}).Where("id = ?", night).Update("is_active", active).Error; err != nil {
				return err
			}
			return s.recalculateForAspect(tx, night)
		}))
	}
	change(false)
	requireScores(t, tx, place.ID, 1, 5, 5)
	change(true)
	requireScores(t, tx, place.ID, 2, 2, 5, 1)
}

func TestScores_TrustWeighted(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, place := contentPlace(t, tx, "open")
	trusted, fresh, removed := newAuthor(t, tx), newAuthor(t, tx), newAuthor(t, tx)
	requireNoError(t, tx.Model(&trusted).UpdateColumns(map[string]any{
		"created_at": testNow.Add(-365 * 24 * time.Hour), "is_verified": true, "post_karma": 4, "comment_karma": 5,
	}).Error)
	hidden := models.Content{
		Kind: models.ContentKindReview, AuthorID: removed.ID, NeighborhoodID: place.ID, Body: "Spam",
		Status: models.ContentStatusRemoved,
	}
	requireNoError(t, tx.Create(&hidden).Error)

	publish(t, s, trusted.ID, place.ID, 5)
	publish(t, s, fresh.ID, place.ID, 1)
	publish(t, s, removed.ID, place.ID, 2)

	// Age and the email give a half each, a karma of 9 a third, and each account
	// has one contribution. A removed one takes a quarter away.
	trust := map[uint]float64{
		trusted.ID: 1 + 1 + 1.0/3 + 0.25/20,
		fresh.ID:   oneReviewTrust,
		removed.ID: oneReviewTrust - 0.25,
	}
	total, sum := 0.0, 0.0
	for id, value := range map[uint]float64{trusted.ID: 5, fresh.ID: 1, removed.ID: 2} {
		var user models.User
		requireNoError(t, tx.First(&user, id).Error)
		requireFloatClose(t, user.TrustScore, trust[id])
		total += trust[id]
		sum += trust[id] * value
	}
	requireScores(t, tx, place.ID, 3, sum/total, sum/total)
	requireFloatClose(t, storedScore(t, tx, place.ID).Confidence, total/(total+10))
}

// The number of queries must not grow with the reviews or their authors,
// because a new score is worked out on every vote.
func TestRecalculate_QueryCount(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, place := contentPlace(t, tx, "open")
	count := func() int {
		queries := 0
		counted := *s
		counted.DB = tx.Session(&gorm.Session{NewDB: true})
		name := fmt.Sprintf("count_%d", rand.Int())
		callbacks := counted.DB.Callback()
		requireNoError(t, callbacks.Query().After("gorm:query").Register(name, func(*gorm.DB) { queries++ }))
		requireNoError(t, callbacks.Row().After("gorm:row").Register(name, func(*gorm.DB) { queries++ }))
		requireNoError(t, callbacks.Raw().After("gorm:raw").Register(name, func(*gorm.DB) { queries++ }))
		requireNoError(t, callbacks.Create().After("gorm:create").Register(name, func(*gorm.DB) { queries++ }))
		requireNoError(t, callbacks.Delete().After("gorm:delete").Register(name, func(*gorm.DB) { queries++ }))
		defer func() {
			requireNoError(t, callbacks.Query().Remove(name))
			requireNoError(t, callbacks.Row().Remove(name))
			requireNoError(t, callbacks.Raw().Remove(name))
			requireNoError(t, callbacks.Create().Remove(name))
			requireNoError(t, callbacks.Delete().Remove(name))
		}()
		requireNoError(t, counted.RecalculateScore(place.ID))
		return queries
	}

	publish(t, s, testutil.User(t, tx).ID, place.ID, 4)
	one := count()
	for range 10 {
		publish(t, s, testutil.User(t, tx).ID, place.ID, 1, 2, 3, 4)
	}
	if many := count(); many != one || one == 0 {
		t.Fatalf("queries = %d for one review and %d for 11", one, many)
	}
}

func TestRecalculateMissing(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	author, missing := contentPlace(t, tx, "open")
	_, scored := contentPlace(t, tx, "open")
	_, unrated := contentPlace(t, tx, "open")
	publish(t, s, author.ID, missing.ID, 4)
	publish(t, s, author.ID, scored.ID, 2)
	_, err := s.CreateReview(author.ID, unrated.ID, ReviewDraft{Body: "Text"})
	requireNoError(t, err)
	requireNoError(t, tx.Exec("DELETE FROM neighborhood_scores WHERE neighborhood_id = ?", missing.ID).Error)
	requireNoError(t, tx.Exec("DELETE FROM aspect_scores").Error)

	later := New(tx)
	later.Now = func() time.Time { return testNow.Add(time.Hour) }
	requireNoError(t, later.RecalculateMissing())

	if got := storedScore(t, tx, missing.ID); got.ReviewCount != 1 || !got.ComputedAt.Equal(later.Now()) {
		t.Fatalf("missing score = %+v", got)
	}
	if got := storedScore(t, tx, scored.ID); !got.ComputedAt.Equal(testNow) {
		t.Fatalf("a stored score was worked out again: %+v", got)
	}
	var count int64
	requireNoError(t, tx.Model(&models.NeighborhoodScore{}).Count(&count).Error)
	if count != 2 {
		t.Fatalf("stored scores = %d; want 2", count)
	}
}

// Many people vote, write, edit, delete and are banned at once in places that
// share their authors, while an admin switches an aspect off and on. Nothing may
// fail or wait for ever, and the scores at the end must be those of the reviews
// and votes that are left.
func TestScores_ConcurrentChanges(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	owner := testutil.Owner(t, db)
	city := testutil.City(t, db, "open")
	aspects := testAspects(t, db)
	places := make([]models.Neighborhood, 3)
	for i := range places {
		places[i] = testutil.Neighborhood(t, db, city)
	}
	people := make([]models.User, 12)
	reviews, comments := []*models.Content{}, []*models.Content{}
	for i := range people {
		people[i] = testutil.User(t, db)
	}
	// Two people who leave for good, one of them with an anonymous review.
	for _, leaving := range people[10:] {
		setPassword(t, db, leaving.ID)
	}
	for i, person := range people {
		for _, place := range places {
			review := publish(t, s, person.ID, place.ID, 1+i%5, 1+(i+2)%5)
			reviews = append(reviews, review)
			if i == 11 {
				requireNoError(t, db.Model(review).UpdateColumn("is_anonymous", true).Error)
			}
		}
		comment, err := s.Reply(person.ID, reviews[i].ID, "Comment")
		requireNoError(t, err)
		comments = append(comments, comment)
	}

	// What can lose a race: the other side was banned, or the review is gone.
	expected := func(err error) bool {
		return err == nil || errors.Is(err, ErrNotAllowed) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	failures := make(chan error, 1000)
	run := func(name string, rounds int, action func(random *rand.Rand, round int) error) {
		wg.Add(1)
		seed := rand.Int63()
		go func() {
			defer wg.Done()
			random := rand.New(rand.NewSource(seed))
			<-start
			for round := range rounds {
				if err := action(random, round); !expected(err) {
					failures <- fmt.Errorf("%s, round %d: %w", name, round, err)
				}
			}
		}()
	}
	for _, person := range people {
		run("vote", 25, func(random *rand.Rand, _ int) error {
			target := reviews[random.Intn(len(reviews))]
			if random.Intn(4) == 0 {
				target = comments[random.Intn(len(comments))]
			}
			return s.Vote(person.ID, target.ID, random.Intn(3)-1)
		})
	}
	for i, person := range people[:6] {
		run("write", 8, func(random *rand.Rand, round int) error {
			place := places[random.Intn(len(places))]
			review, err := s.CreateReview(person.ID, place.ID, ReviewDraft{
				Body: "Text", Aspects: stars(aspects, 1+random.Intn(5), 0, 1+random.Intn(5)),
			})
			if err != nil {
				return err
			}
			if round%2 == 0 {
				return s.Delete(person.ID, review.ID)
			}
			err = s.EditReview(person.ID, review.ID, ReviewDraft{Aspects: stars(aspects, 0, 1+i%5)})
			if errors.Is(err, ErrInvalid) {
				return nil // this aspect is switched off at the moment
			}
			return err
		})
	}
	for _, person := range people[6:9] {
		run("ban", 5, func(*rand.Rand, int) error {
			ban, err := s.Ban(owner.ID, person.ID, "Spam")
			if err != nil {
				return err
			}
			return s.LiftBan(owner.ID, ban.ID)
		})
	}
	run("ban that stays", 1, func(*rand.Rand, int) error {
		_, err := s.Ban(owner.ID, people[9].ID, "Spam")
		return err
	})
	run("moderate", 10, func(random *rand.Rand, round int) error {
		return s.SetRemoved(owner.ID, reviews[random.Intn(6)].ID, round%2 == 0, "Spam")
	})
	run("aspect", 6, func(_ *rand.Rand, round int) error {
		active := round%2 == 1
		_, err := s.UpdateAspect(owner.ID, aspects[1], nil, &active)
		return err
	})
	run("setting", 3, func(_ *rand.Rand, round int) error {
		return s.SaveSetting(owner.ID, "half_life_days", float64(100+round))
	})
	for _, person := range people[10:] {
		run("leave", 1, func(*rand.Rand, int) error { return s.DeleteAccount(person.ID, accountPassword) })
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	close(start)
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the changes did not finish")
	}
	close(failures)
	for err := range failures {
		t.Error(err)
	}

	var wrong int64
	requireNoError(t, db.Raw(`SELECT count(*) FROM contents
		WHERE score <> (SELECT coalesce(sum(value), 0) FROM content_votes WHERE content_id = contents.id)
		   OR score <> upvotes - downvotes`).Scan(&wrong).Error)
	if wrong != 0 {
		t.Errorf("%d contents have the wrong number of votes", wrong)
	}
	// What people do elsewhere changes their trust here only at the next
	// change, so count what must be exact now: which stars are in each score.
	for _, place := range places {
		rows, err := repository.ListCountedStars(db, place.ID, s.Now())
		requireNoError(t, err)
		counts, counted := map[uint]int{}, map[uint]bool{}
		for _, row := range rows {
			counts[row.AspectID]++
			counted[row.ContentID] = true
			if row.AuthorID == people[9].ID {
				t.Errorf("a review of a banned person counts")
			}
		}
		if got := storedScore(t, db, place.ID).ReviewCount; got != len(counted) {
			t.Errorf("place %d: review count = %d; want %d", place.ID, got, len(counted))
		}
		var scores []models.AspectScore
		requireNoError(t, db.Where("neighborhood_id = ?", place.ID).Find(&scores).Error)
		if len(scores) != len(counts) {
			t.Errorf("place %d: %d aspect scores; want %d", place.ID, len(scores), len(counts))
		}
		for _, score := range scores {
			if score.ReviewCount != counts[score.AspectID] {
				t.Errorf("aspect %d: review count = %d; want %d", score.AspectID, score.ReviewCount, counts[score.AspectID])
			}
		}
	}
}

// With one place, and only reviews with stars, the stored scores are exact: the
// same as when they are worked out again at the end.
func TestScores_ConcurrentVotesAreExact(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	owner := testutil.Owner(t, db)
	_, place := contentPlace(t, db, "open")
	aspects := testAspects(t, db)
	people := make([]models.User, 10)
	reviews := make([]*models.Content, len(people))
	for i := range people {
		people[i] = testutil.User(t, db)
		reviews[i] = publish(t, s, people[i].ID, place.ID, 1+i%5, 5-i%5)
	}

	start := make(chan struct{})
	results := make(chan error)
	for i, person := range people {
		go func() {
			<-start
			for j, review := range reviews {
				if i == j {
					continue
				}
				if err := s.Vote(person.ID, review.ID, 1-2*((i+j)%2)); err != nil {
					results <- fmt.Errorf("vote: %w", err)
					return
				}
			}
			_, err := s.CreateReview(person.ID, place.ID, ReviewDraft{Aspects: stars(aspects, 0, 0, 1+i%5)})
			results <- err
		}()
	}
	go func() {
		<-start
		_, err := s.Ban(owner.ID, testutil.User(t, db).ID, "Spam")
		results <- err
	}()
	close(start)
	for range len(people) + 1 {
		select {
		case err := <-results:
			requireNoError(t, err)
		case <-time.After(30 * time.Second):
			t.Fatal("the votes did not finish")
		}
	}

	stored := func() (models.NeighborhoodScore, map[uint]float64) {
		var rows []models.AspectScore
		requireNoError(t, db.Where("neighborhood_id = ?", place.ID).Find(&rows).Error)
		byAspect := map[uint]float64{}
		for _, row := range rows {
			byAspect[row.AspectID] = row.Score
		}
		return storedScore(t, db, place.ID), byAspect
	}
	before, aspectsBefore := stored()
	requireNoError(t, s.RecalculateScore(place.ID))
	after, aspectsAfter := stored()
	if before.ReviewCount != 20 || after.ReviewCount != 20 || len(aspectsBefore) != 3 {
		t.Fatalf("review counts = %d, %d; want 20", before.ReviewCount, after.ReviewCount)
	}
	requireFloatClose(t, *before.Overall, *after.Overall)
	requireFloatClose(t, before.Confidence, after.Confidence)
	for id, score := range aspectsAfter {
		requireFloatClose(t, aspectsBefore[id], score)
	}
}
