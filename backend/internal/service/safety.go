package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

const (
	maxKeyLen   = 40
	maxLabelLen = 60
)

// DimensionWithOptions is a safety dimension together with its active options.
type DimensionWithOptions struct {
	models.SafetyDimension
	Options []models.SafetyOption
}

// SummaryLine is one group of notes sharing the same chosen options.
type SummaryLine struct {
	Values     map[string]string
	Supporters int
	Opposers   int
	Weight     float64
	Confirmed  bool
}

// Detail is the full neighborhood view for safety.
type Detail struct {
	Neighborhood models.Neighborhood
	Score        *models.NeighborhoodScore
	Reviews      []models.Content
	Tips         []models.Content
	Safety       []SummaryLine
}

type optPair struct {
	dimID uint
	optID uint
}

// Dimensions returns active dimensions with their active options.
func (s *Service) Dimensions() ([]DimensionWithOptions, error) {
	var result []DimensionWithOptions
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		dimensions, err := repository.ListDimensions(tx)
		if err != nil {
			return mapDBError(err)
		}
		dimIDs := make([]uint, 0, len(dimensions))
		for _, d := range dimensions {
			dimIDs = append(dimIDs, d.ID)
		}
		options, err := repository.ListOptions(tx, dimIDs)
		if err != nil {
			return mapDBError(err)
		}
		optsByDim := make(map[uint][]models.SafetyOption)
		for _, o := range options {
			optsByDim[o.DimensionID] = append(optsByDim[o.DimensionID], o)
		}
		result = make([]DimensionWithOptions, 0, len(dimensions))
		for _, d := range dimensions {
			opts := optsByDim[d.ID]
			if opts == nil {
				opts = []models.SafetyOption{}
			}
			result = append(result, DimensionWithOptions{
				SafetyDimension: d,
				Options:         opts,
			})
		}
		return nil
	})
	return result, err
}

// SaveDimension inserts or updates one safety dimension.
func (s *Service) SaveDimension(actorID uint, d *models.SafetyDimension) error {
	if d == nil {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}

		key := strings.TrimSpace(d.Key)
		label := strings.TrimSpace(d.Label)
		if key == "" || utf8.RuneCountInString(key) > maxKeyLen {
			return ErrInvalid
		}
		if label == "" || utf8.RuneCountInString(label) > maxLabelLen {
			return ErrInvalid
		}

		if d.ID == 0 {
			d.Key, d.Label = key, label
			if err := tx.Create(d).Error; err != nil {
				return mapDBError(err)
			}
			return nil
		}

		var existing models.SafetyDimension
		if err := tx.First(&existing, d.ID).Error; err != nil {
			return mapDBError(err)
		}
		existing.Key = key
		existing.Label = label
		existing.IsRequired = d.IsRequired
		existing.IsActive = d.IsActive
		existing.SortOrder = d.SortOrder
		if err := tx.Save(&existing).Error; err != nil {
			return mapDBError(err)
		}
		*d = existing
		return nil
	})
}

// SaveOption inserts or updates one safety option.
func (s *Service) SaveOption(actorID uint, o *models.SafetyOption) error {
	if o == nil {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermSafetyManage, nil); err != nil {
			return err
		}

		key := strings.TrimSpace(o.Key)
		label := strings.TrimSpace(o.Label)
		if key == "" || utf8.RuneCountInString(key) > maxKeyLen {
			return ErrInvalid
		}
		if label == "" || utf8.RuneCountInString(label) > maxLabelLen {
			return ErrInvalid
		}
		if o.DimensionID == 0 {
			return ErrInvalid
		}

		var dim models.SafetyDimension
		if err := tx.First(&dim, o.DimensionID).Error; err != nil {
			return mapDBError(err)
		}

		if o.ID == 0 {
			o.Key, o.Label = key, label
			o.DimensionID = dim.ID
			if err := tx.Create(o).Error; err != nil {
				return mapDBError(err)
			}
			return nil
		}

		var existing models.SafetyOption
		if err := tx.First(&existing, o.ID).Error; err != nil {
			return mapDBError(err)
		}
		if existing.DimensionID != o.DimensionID {
			return ErrInvalid
		}
		existing.Key = key
		existing.Label = label
		existing.IsActive = o.IsActive
		existing.SortOrder = o.SortOrder
		if err := tx.Save(&existing).Error; err != nil {
			return mapDBError(err)
		}
		*o = existing
		return nil
	})
}

// CreateNote creates a visible note with chosen safety options.
func (s *Service) CreateNote(authorID, neighborhoodID uint, optionIDs []uint, body string) (*models.Content, error) {
	var content *models.Content
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, authorID); err != nil {
			return err
		}
		if err := s.ensureOpenCity(tx, neighborhoodID); err != nil {
			return err
		}
		if utf8.RuneCountInString(body) > 10000 {
			return ErrInvalid
		}
		if len(optionIDs) == 0 {
			return ErrInvalid
		}

		// Load all dimensions and options for validation.
		dimensions, err := repository.ListAllDimensions(tx)
		if err != nil {
			return mapDBError(err)
		}
		options, err := repository.ListAllOptions(tx)
		if err != nil {
			return mapDBError(err)
		}

		dimByID := make(map[uint]*models.SafetyDimension)
		for i := range dimensions {
			dimByID[dimensions[i].ID] = &dimensions[i]
		}
		optByID := make(map[uint]*models.SafetyOption)
		for i := range options {
			optByID[options[i].ID] = &options[i]
		}

		// Validate option IDs.
		seenOptions := make(map[uint]bool)
		seenDims := make(map[uint]bool)
		for _, oid := range optionIDs {
			if seenOptions[oid] {
				return ErrInvalid
			}
			seenOptions[oid] = true
			opt, ok := optByID[oid]
			if !ok {
				return ErrInvalid
			}
			if !opt.IsActive {
				return ErrInvalid
			}
			dim, ok := dimByID[opt.DimensionID]
			if !ok || !dim.IsActive {
				return ErrInvalid
			}
			if seenDims[dim.ID] {
				return ErrInvalid
			}
			seenDims[dim.ID] = true
		}

		// Every required active dimension must be present.
		for _, d := range dimensions {
			if d.IsRequired && d.IsActive {
				if !seenDims[d.ID] {
					return ErrInvalid
				}
			}
		}

		content = &models.Content{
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
		if err := tx.Create(content).Error; err != nil {
			return mapDBError(err)
		}
		for _, oid := range optionIDs {
			opt := optByID[oid]
			sv := models.SafetyNoteValue{
				ContentID:   content.ID,
				DimensionID: opt.DimensionID,
				OptionID:    oid,
			}
			if err := tx.Create(&sv).Error; err != nil {
				return mapDBError(err)
			}
		}
		return nil
	})
	return content, err
}

// SafetySummary groups visible notes by their exact chosen-option set.
func (s *Service) SafetySummary(neighborhoodID uint) ([]SummaryLine, error) {
	var result []SummaryLine
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureOpenCity(tx, neighborhoodID); err != nil {
			return err
		}
		lines, err := s.safetySummary(tx, neighborhoodID)
		if err != nil {
			return err
		}
		result = lines
		return nil
	})
	return result, err
}

// NeighborhoodDetail returns the full safety view for one neighborhood.
func (s *Service) NeighborhoodDetail(id uint) (*Detail, error) {
	var result *Detail
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureOpenCity(tx, id); err != nil {
			return err
		}

		var neighborhood models.Neighborhood
		if err := tx.First(&neighborhood, id).Error; err != nil {
			return mapDBError(err)
		}

		score, err := repository.GetNeighborhoodScore(tx, id)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return mapDBError(err)
		}

		reviews, err := repository.ListVisibleContentByKind(
			tx, id, models.ContentKindReview, "created_at DESC, id DESC", 5,
		)
		if err != nil {
			return mapDBError(err)
		}
		tips, err := repository.ListVisibleContentByKind(
			tx, id, models.ContentKindTip, "score DESC, created_at DESC, id DESC", 5,
		)
		if err != nil {
			return mapDBError(err)
		}

		safety, err := s.safetySummary(tx, id)
		if err != nil {
			return err
		}

		result = &Detail{
			Neighborhood: neighborhood,
			Score:        score,
			Reviews:      reviews,
			Tips:         tips,
			Safety:       safety,
		}
		return nil
	})
	return result, err
}

// safetySummary runs the summary logic within an already-verified open-city
// transaction (used by NeighborhoodDetail).
func (s *Service) safetySummary(tx *gorm.DB, neighborhoodID uint) ([]SummaryLine, error) {
	notes, err := repository.ListVisibleNotes(tx, neighborhoodID)
	if err != nil {
		return nil, mapDBError(err)
	}
	if len(notes) == 0 {
		return []SummaryLine{}, nil
	}

	noteIDs := make([]uint, 0, len(notes))
	for _, n := range notes {
		noteIDs = append(noteIDs, n.ID)
	}

	values, err := repository.ListNoteValues(tx, noteIDs)
	if err != nil {
		return nil, mapDBError(err)
	}
	votes, err := repository.ListContentVotes(tx, noteIDs)
	if err != nil {
		return nil, mapDBError(err)
	}

	dimensions, err := repository.ListAllDimensions(tx)
	if err != nil {
		return nil, mapDBError(err)
	}
	options, err := repository.ListAllOptions(tx)
	if err != nil {
		return nil, mapDBError(err)
	}

	dimKeyByID := make(map[uint]string)
	for _, d := range dimensions {
		dimKeyByID[d.ID] = d.Key
	}
	optKeyByID := make(map[uint]string)
	for _, o := range options {
		optKeyByID[o.ID] = o.Key
	}

	type group struct {
		pairs []optPair
		notes []models.Content
	}
	groups := make(map[string]*group)
	for _, n := range notes {
		noteVals := make([]optPair, 0)
		for _, v := range values {
			if v.ContentID == n.ID {
				noteVals = append(noteVals, optPair{v.DimensionID, v.OptionID})
			}
		}
		sort.Slice(noteVals, func(i, j int) bool {
			if noteVals[i].dimID != noteVals[j].dimID {
				return noteVals[i].dimID < noteVals[j].dimID
			}
			return noteVals[i].optID < noteVals[j].optID
		})
		key := optSetKey(noteVals)
		if groups[key] == nil {
			groups[key] = &group{pairs: noteVals}
		}
		groups[key].notes = append(groups[key].notes, n)
	}

	userIDs := make(map[uint]bool)
	for _, n := range notes {
		userIDs[n.AuthorID] = true
	}
	for _, v := range votes {
		userIDs[v.UserID] = true
	}
	uidList := make([]uint, 0, len(userIDs))
	for uid := range userIDs {
		uidList = append(uidList, uid)
	}
	users, err := repository.GetUsersByIDs(tx, uidList)
	if err != nil {
		return nil, mapDBError(err)
	}
	userByID := make(map[uint]*models.User)
	for i := range users {
		userByID[users[i].ID] = &users[i]
	}

	var bans []models.Ban
	if err := tx.Where(
		"lifted_at IS NULL AND (ends_at IS NULL OR ends_at > ?)", s.Now(),
	).Find(&bans).Error; err != nil {
		return nil, mapDBError(err)
	}
	banned := make(map[uint]bool)
	for _, b := range bans {
		banned[b.UserID] = true
	}

	minConfirmations, err := s.setting(tx, "min_confirmations")
	if err != nil {
		return nil, err
	}

	lines := make([]SummaryLine, 0, len(groups))
	for _, g := range groups {
		vals := make(map[string]string)
		for _, p := range g.pairs {
			vals[dimKeyByID[p.dimID]] = optKeyByID[p.optID]
		}

		supporterIDs := make(map[uint]bool)
		groupNoteIDs := make(map[uint]bool)
		for _, n := range g.notes {
			groupNoteIDs[n.ID] = true
			if !banned[n.AuthorID] {
				supporterIDs[n.AuthorID] = true
			}
		}
		for _, v := range votes {
			if v.Value == 1 && groupNoteIDs[v.ContentID] {
				if !banned[v.UserID] {
					supporterIDs[v.UserID] = true
				}
			}
		}

		opposerIDs := make(map[uint]bool)
		for _, v := range votes {
			if v.Value == -1 && groupNoteIDs[v.ContentID] {
				if !supporterIDs[v.UserID] && !banned[v.UserID] {
					opposerIDs[v.UserID] = true
				}
			}
		}

		weight := 0.0
		for uid := range supporterIDs {
			if u, ok := userByID[uid]; ok {
				weight += u.TrustScore
			}
		}
		for uid := range opposerIDs {
			if u, ok := userByID[uid]; ok {
				weight -= u.TrustScore
			}
		}

		confirmed := float64(len(supporterIDs)-len(opposerIDs)) >= minConfirmations && weight > 0

		lines = append(lines, SummaryLine{
			Values:     vals,
			Supporters: len(supporterIDs),
			Opposers:   len(opposerIDs),
			Weight:     weight,
			Confirmed:  confirmed,
		})
	}

	sort.Slice(lines, func(i, j int) bool {
		if lines[i].Confirmed != lines[j].Confirmed {
			return lines[i].Confirmed
		}
		if lines[i].Weight != lines[j].Weight {
			return lines[i].Weight > lines[j].Weight
		}
		return summaryKey(lines[i].Values) < summaryKey(lines[j].Values)
	})

	return lines, nil
}

func optSetKey(pairs []optPair) string {
	var sb strings.Builder
	for i, p := range pairs {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(fmt.Sprintf("%d:%d", p.dimID, p.optID))
	}
	return sb.String()
}

func summaryKey(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteString("|")
		}
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(values[k])
	}
	return sb.String()
}
