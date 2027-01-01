package service

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/scoring"
	"gorm.io/gorm"
)

const (
	maxSafetyKeyLen   = 40
	maxSafetyLabelLen = 60
)

// DimensionWithOptions is a safety dimension with its active options.
type DimensionWithOptions struct {
	models.SafetyDimension
	Options []models.SafetyOption
}

// SummaryLine is one distinct safety-option combination and its support.
type SummaryLine struct {
	OptionIDs            []uint
	Values               map[string]string
	Supporters, Opposers int
	Weight               float64
	Confirmed            bool
}

// Detail is the combined neighborhood view.
type Detail struct {
	Neighborhood  models.Neighborhood
	Score         *models.NeighborhoodScore
	Reviews, Tips []models.Content
	Safety        []SummaryLine
}

// Dimensions returns active dimensions with their active options.
func (s *Service) Dimensions() ([]DimensionWithOptions, error) {
	dimensions, err := repository.ListActiveSafetyDimensions(s.DB)
	if err != nil {
		return nil, mapDBError(err)
	}
	options, err := repository.ListActiveSafetyOptions(s.DB)
	if err != nil {
		return nil, mapDBError(err)
	}

	optionsByDimension := make(map[uint][]models.SafetyOption, len(dimensions))
	for _, option := range options {
		optionsByDimension[option.DimensionID] = append(optionsByDimension[option.DimensionID], option)
	}

	result := make([]DimensionWithOptions, 0, len(dimensions))
	for _, dimension := range dimensions {
		dimensionOptions := optionsByDimension[dimension.ID]
		if dimensionOptions == nil {
			dimensionOptions = []models.SafetyOption{}
		}
		result = append(result, DimensionWithOptions{
			SafetyDimension: dimension,
			Options:         dimensionOptions,
		})
	}
	return result, nil
}

// AllDimensions returns every dimension with all its options, inactive ones
// included, ordered by sort order then id.
func (s *Service) AllDimensions() ([]DimensionWithOptions, error) {
	dimensions, err := repository.ListSafetyDimensions(s.DB)
	if err != nil {
		return nil, mapDBError(err)
	}
	options, err := repository.ListSafetyOptions(s.DB)
	if err != nil {
		return nil, mapDBError(err)
	}

	optionsByDimension := make(map[uint][]models.SafetyOption, len(dimensions))
	for _, option := range options {
		optionsByDimension[option.DimensionID] = append(optionsByDimension[option.DimensionID], option)
	}

	result := make([]DimensionWithOptions, 0, len(dimensions))
	for _, dimension := range dimensions {
		dimensionOptions := optionsByDimension[dimension.ID]
		if dimensionOptions == nil {
			dimensionOptions = []models.SafetyOption{}
		}
		result = append(result, DimensionWithOptions{
			SafetyDimension: dimension,
			Options:         dimensionOptions,
		})
	}
	return result, nil
}

// SaveDimension creates a dimension when ID is zero and updates it otherwise.
// It requires the global safety.manage permission.
func (s *Service) SaveDimension(actorID uint, d *models.SafetyDimension) error {
	if actorID == 0 || d == nil {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}

		key := strings.TrimSpace(d.Key)
		label := strings.TrimSpace(d.Label)
		if key == "" || label == "" ||
			utf8.RuneCountInString(key) > maxSafetyKeyLen ||
			utf8.RuneCountInString(label) > maxSafetyLabelLen {
			return ErrInvalid
		}

		if d.ID == 0 {
			d.Key, d.Label = key, label
			if err := repository.CreateSafetyDimension(tx, d); err != nil {
				return mapDBError(err)
			}
			return nil
		}

		existing, err := repository.GetSafetyDimension(tx, d.ID)
		if err != nil {
			return mapDBError(err)
		}
		existing.Key = key
		existing.Label = label
		existing.IsRequired = d.IsRequired
		existing.IsActive = d.IsActive
		existing.SortOrder = d.SortOrder
		if err := repository.UpdateSafetyDimension(tx, &existing); err != nil {
			return mapDBError(err)
		}
		*d = existing
		return nil
	})
}

// UpdateDimension changes the given fields of a dimension. Nil keeps a field.
func (s *Service) UpdateDimension(actorID, id uint, label *string, isActive, isRequired *bool) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}
		dimension, err := repository.LockSafetyDimension(tx, id)
		if err != nil {
			return mapDBError(err)
		}
		if label != nil {
			dimension.Label = strings.TrimSpace(*label)
			if dimension.Label == "" || !validText(dimension.Label) ||
				utf8.RuneCountInString(dimension.Label) > maxSafetyLabelLen {
				return ErrInvalid
			}
		}
		if isActive != nil {
			dimension.IsActive = *isActive
		}
		if isRequired != nil {
			dimension.IsRequired = *isRequired
		}
		return mapDBError(repository.UpdateSafetyDimension(tx, &dimension))
	})
}

// SaveOption creates an option when ID is zero and updates it otherwise.
// It requires the global safety.manage permission and never moves an option to
// another dimension.
func (s *Service) SaveOption(actorID uint, o *models.SafetyOption) error {
	if actorID == 0 || o == nil {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}

		key := strings.TrimSpace(o.Key)
		label := strings.TrimSpace(o.Label)
		if o.DimensionID == 0 || key == "" || label == "" ||
			utf8.RuneCountInString(key) > maxSafetyKeyLen ||
			utf8.RuneCountInString(label) > maxSafetyLabelLen {
			return ErrInvalid
		}
		if _, err := repository.GetSafetyDimension(tx, o.DimensionID); err != nil {
			return mapDBError(err)
		}

		if o.ID == 0 {
			o.Key, o.Label = key, label
			if err := repository.CreateSafetyOption(tx, o); err != nil {
				return mapDBError(err)
			}
			return nil
		}

		existing, err := repository.GetSafetyOption(tx, o.ID)
		if err != nil {
			return mapDBError(err)
		}
		if existing.DimensionID != o.DimensionID {
			return ErrInvalid
		}
		existing.Key = key
		existing.Label = label
		existing.IsActive = o.IsActive
		existing.SortOrder = o.SortOrder
		if err := repository.UpdateSafetyOption(tx, &existing); err != nil {
			return mapDBError(err)
		}
		*o = existing
		return nil
	})
}

// AddOption adds an active option at the end of a dimension.
func (s *Service) AddOption(actorID, dimensionID uint, label string) error {
	label = strings.TrimSpace(label)
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}
		// The lock makes a second request wait, so it sees this new option.
		if _, err := repository.LockSafetyDimension(tx, dimensionID); err != nil {
			return mapDBError(err)
		}
		if label == "" || !validText(label) || utf8.RuneCountInString(label) > maxSafetyLabelLen {
			return ErrInvalid
		}
		options, err := repository.ListSafetyOptions(tx)
		if err != nil {
			return mapDBError(err)
		}
		option := models.SafetyOption{DimensionID: dimensionID, Label: label, IsActive: true, SortOrder: 1}
		var maxID uint
		for _, other := range options {
			maxID = max(maxID, other.ID)
			if other.DimensionID != dimensionID {
				continue
			}
			if other.Label == label {
				return ErrConflict
			}
			option.SortOrder = max(option.SortOrder, other.SortOrder+1)
		}
		option.Key = fmt.Sprintf("option_%d", maxID+1)
		return mapDBError(repository.CreateSafetyOption(tx, &option))
	})
}

// UpdateOption changes the given fields of an option. Nil keeps a field.
func (s *Service) UpdateOption(actorID, id uint, label *string, isActive *bool) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}
		option, err := repository.LockSafetyOption(tx, id)
		if err != nil {
			return mapDBError(err)
		}
		if label != nil {
			option.Label = strings.TrimSpace(*label)
			if option.Label == "" || !validText(option.Label) ||
				utf8.RuneCountInString(option.Label) > maxSafetyLabelLen {
				return ErrInvalid
			}
		}
		if isActive != nil {
			option.IsActive = *isActive
		}
		return mapDBError(repository.UpdateSafetyOption(tx, &option))
	})
}

// maxNoteOptions is how many options a note can have. It is far above the number
// of dimensions, and keeps the query below the limit of PostgreSQL.
const maxNoteOptions = 100

// CreateNote stores a visible safety note in contents and its choices in
// safety_note_values. The note body may be empty.
func (s *Service) CreateNote(
	authorID, neighborhoodID uint,
	optionIDs []uint,
	body string,
) (*models.Content, error) {
	if authorID == 0 || neighborhoodID == 0 {
		return nil, ErrInvalid
	}

	var note *models.Content
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, authorID); err != nil {
			return err
		}
		if err := s.ensureOpenCity(tx, neighborhoodID); err != nil {
			return err
		}
		if !validText(body) || utf8.RuneCountInString(body) > maxBodyLen ||
			len(optionIDs) == 0 || len(optionIDs) > maxNoteOptions {
			return ErrInvalid
		}

		selectedDimensions := make(map[uint]struct{}, len(optionIDs))
		seenOptions := make(map[uint]struct{}, len(optionIDs))
		for _, optionID := range optionIDs {
			// An ID that does not fit in a PostgreSQL bigint belongs to no option.
			if optionID == 0 || optionID > math.MaxInt64 {
				return ErrInvalid
			}
			if _, duplicate := seenOptions[optionID]; duplicate {
				return ErrInvalid
			}
			seenOptions[optionID] = struct{}{}
		}

		options, err := repository.ListSafetyOptionsByIDs(tx, optionIDs)
		if err != nil {
			return mapDBError(err)
		}
		if len(options) != len(optionIDs) {
			return ErrInvalid
		}

		activeDimensions, err := repository.ListActiveSafetyDimensions(tx)
		if err != nil {
			return mapDBError(err)
		}
		activeDimensionByID := make(map[uint]models.SafetyDimension, len(activeDimensions))
		for _, dimension := range activeDimensions {
			activeDimensionByID[dimension.ID] = dimension
		}

		values := make([]models.SafetyNoteValue, 0, len(options))
		for _, option := range options {
			if !option.IsActive {
				return ErrInvalid
			}
			if _, active := activeDimensionByID[option.DimensionID]; !active {
				return ErrInvalid
			}
			if _, duplicate := selectedDimensions[option.DimensionID]; duplicate {
				return ErrInvalid
			}
			selectedDimensions[option.DimensionID] = struct{}{}
			values = append(values, models.SafetyNoteValue{
				DimensionID: option.DimensionID,
				OptionID:    option.ID,
			})
		}

		for _, dimension := range activeDimensions {
			if !dimension.IsRequired {
				continue
			}
			if _, selected := selectedDimensions[dimension.ID]; !selected {
				return ErrInvalid
			}
		}

		content := models.Content{
			Kind:           models.ContentKindNote,
			AuthorID:       authorID,
			NeighborhoodID: neighborhoodID,
			Title:          "",
			Body:           body,
			URL:            "",
			Status:         models.ContentStatusVisible,
			Upvotes:        0,
			Downvotes:      0,
			Score:          0,
		}
		if err := repository.CreateSafetyNoteContent(tx, &content); err != nil {
			return mapDBError(err)
		}
		for i := range values {
			values[i].ContentID = content.ID
		}
		if err := repository.CreateSafetyNoteValues(tx, values); err != nil {
			return mapDBError(err)
		}
		note = &content
		return nil
	})
	if err != nil {
		return nil, err
	}
	return note, nil
}

// SafetySummary groups visible notes in an open-city neighborhood by their
// exact selected options and applies the rules in RULES.md.
func (s *Service) SafetySummary(neighborhoodID uint) ([]SummaryLine, error) {
	if neighborhoodID == 0 {
		return nil, ErrInvalid
	}
	if err := s.ensureOpenCity(s.DB, neighborhoodID); err != nil {
		return nil, err
	}
	return s.safetySummary(s.DB, neighborhoodID)
}

type safetyGroup struct {
	key        string
	optionIDs  []uint
	values     map[string]string
	authors    map[uint]struct{}
	upvoters   map[uint]struct{}
	downvoters map[uint]struct{}
}

func (s *Service) safetySummary(tx *gorm.DB, neighborhoodID uint) ([]SummaryLine, error) {
	notes, err := repository.ListVisibleSafetyNotes(tx, neighborhoodID)
	if err != nil {
		return nil, mapDBError(err)
	}
	if len(notes) == 0 {
		return []SummaryLine{}, nil
	}

	noteIDs := make([]uint, 0, len(notes))
	for _, note := range notes {
		noteIDs = append(noteIDs, note.ID)
	}
	valueRows, err := repository.ListSafetyNoteValueRows(tx, noteIDs)
	if err != nil {
		return nil, mapDBError(err)
	}
	valuesByContent := make(map[uint][]repository.SafetyNoteValueRow, len(notes))
	for _, row := range valueRows {
		valuesByContent[row.ContentID] = append(valuesByContent[row.ContentID], row)
	}

	groups := make(map[string]*safetyGroup)
	groupByContent := make(map[uint]*safetyGroup, len(notes))
	for _, note := range notes {
		rows := valuesByContent[note.ID]
		if len(rows) == 0 {
			continue
		}
		optionIDs := make([]uint, 0, len(rows))
		for _, row := range rows {
			optionIDs = append(optionIDs, row.OptionID)
		}
		sort.Slice(optionIDs, func(i, j int) bool { return optionIDs[i] < optionIDs[j] })
		keyParts := make([]string, len(optionIDs))
		for i, optionID := range optionIDs {
			keyParts[i] = strconv.FormatUint(uint64(optionID), 10)
		}
		key := strings.Join(keyParts, ",")

		group := groups[key]
		if group == nil {
			values := make(map[string]string, len(rows))
			for _, row := range rows {
				values[row.DimensionKey] = row.OptionKey
			}
			group = &safetyGroup{
				key:        key,
				optionIDs:  optionIDs,
				values:     values,
				authors:    map[uint]struct{}{},
				upvoters:   map[uint]struct{}{},
				downvoters: map[uint]struct{}{},
			}
			groups[key] = group
		}
		group.authors[note.AuthorID] = struct{}{}
		groupByContent[note.ID] = group
	}
	if len(groups) == 0 {
		return []SummaryLine{}, nil
	}

	votes, err := repository.ListSafetyContentVotes(tx, noteIDs)
	if err != nil {
		return nil, mapDBError(err)
	}
	for _, vote := range votes {
		group := groupByContent[vote.ContentID]
		if group == nil {
			continue
		}
		switch vote.Value {
		case 1:
			group.upvoters[vote.UserID] = struct{}{}
		case -1:
			group.downvoters[vote.UserID] = struct{}{}
		}
	}

	userSet := map[uint]struct{}{}
	for _, group := range groups {
		for userID := range group.authors {
			userSet[userID] = struct{}{}
		}
		for userID := range group.upvoters {
			userSet[userID] = struct{}{}
		}
		for userID := range group.downvoters {
			userSet[userID] = struct{}{}
		}
	}
	userIDs := make([]uint, 0, len(userSet))
	for userID := range userSet {
		userIDs = append(userIDs, userID)
	}
	sort.Slice(userIDs, func(i, j int) bool { return userIDs[i] < userIDs[j] })

	now := s.Now()
	users, err := repository.ListEligibleSafetySummaryUsers(tx, userIDs, now)
	if err != nil {
		return nil, mapDBError(err)
	}
	trustMax, err := s.setting(tx, "trust_max")
	if err != nil {
		return nil, err
	}
	// users.trust_score is from the last time a rating of theirs was counted,
	// so it can be old.
	trustByUser, err := trustOfAll(tx, users, now, scoring.Settings{TrustMax: trustMax})
	if err != nil {
		return nil, err
	}

	minConfirmations, err := s.setting(tx, "min_confirmations")
	if err != nil {
		return nil, err
	}

	type keyedLine struct {
		key  string
		line SummaryLine
	}
	keyedLines := make([]keyedLine, 0, len(groups))
	for _, group := range groups {
		supporters := make(map[uint]struct{})
		for userID := range group.authors {
			if _, eligible := trustByUser[userID]; eligible {
				supporters[userID] = struct{}{}
			}
		}
		for userID := range group.upvoters {
			if _, eligible := trustByUser[userID]; eligible {
				supporters[userID] = struct{}{}
			}
		}

		opposers := make(map[uint]struct{})
		for userID := range group.downvoters {
			if _, eligible := trustByUser[userID]; !eligible {
				continue
			}
			if _, supports := supporters[userID]; supports {
				continue
			}
			opposers[userID] = struct{}{}
		}

		// Add in ID order: float sums depend on order, and map order is random.
		weight := 0.0
		for _, userID := range userIDs {
			if _, supports := supporters[userID]; supports {
				weight += trustByUser[userID]
			} else if _, opposes := opposers[userID]; opposes {
				weight -= trustByUser[userID]
			}
		}

		confirmed := float64(len(supporters)-len(opposers)) >= minConfirmations && weight > 0
		keyedLines = append(keyedLines, keyedLine{
			key: group.key,
			line: SummaryLine{
				OptionIDs:  group.optionIDs,
				Values:     group.values,
				Supporters: len(supporters),
				Opposers:   len(opposers),
				Weight:     weight,
				Confirmed:  confirmed,
			},
		})
	}

	sort.Slice(keyedLines, func(i, j int) bool {
		if keyedLines[i].line.Confirmed != keyedLines[j].line.Confirmed {
			return keyedLines[i].line.Confirmed
		}
		if keyedLines[i].line.Weight != keyedLines[j].line.Weight {
			return keyedLines[i].line.Weight > keyedLines[j].line.Weight
		}
		return keyedLines[i].key < keyedLines[j].key
	})

	lines := make([]SummaryLine, len(keyedLines))
	for i := range keyedLines {
		lines[i] = keyedLines[i].line
	}
	return lines, nil
}

// NeighborhoodDetail returns a neighborhood with its score, newest reviews,
// top tips and safety summary. Locked cities return ErrNotAllowed.
func (s *Service) NeighborhoodDetail(id uint) (*Detail, error) {
	if id == 0 {
		return nil, ErrInvalid
	}

	var detail *Detail
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var neighborhood models.Neighborhood
		if err := tx.First(&neighborhood, id).Error; err != nil {
			return mapDBError(err)
		}
		if err := s.ensureOpenCity(tx, id); err != nil {
			return err
		}

		score, err := repository.GetNeighborhoodScore(tx, id)
		if err != nil {
			return mapDBError(err)
		}
		reviews, err := repository.ListVisibleContent(
			tx, id, models.ContentKindReview, "new", 5,
		)
		if err != nil {
			return mapDBError(err)
		}
		tips, err := repository.ListVisibleContent(
			tx, id, models.ContentKindTip, "top", 5,
		)
		if err != nil {
			return mapDBError(err)
		}
		safety, err := s.safetySummary(tx, id)
		if err != nil {
			return err
		}

		detail = &Detail{
			Neighborhood: neighborhood,
			Score:        score,
			Reviews:      reviews,
			Tips:         tips,
			Safety:       safety,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return detail, nil
}
