package service

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

func (s *Service) Apply(userID uint, message string) error {
	if userID == 0 || !validText(message) {
		return ErrInvalid
	}

	message = strings.TrimSpace(message)
	if message == "" || utf8.RuneCountInString(message) > 1000 {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		user, err := repository.GetAdminApplicantForUpdate(tx, userID)
		if err != nil {
			return mapDBError(err)
		}

		if err := s.ensureCanWrite(tx, userID); err != nil {
			return err
		}

		if user.IsAdmin {
			return ErrNotAllowed
		}

		minKarma, err := s.setting(tx, "min_karma_to_apply")
		if err != nil {
			return err
		}

		karma := user.PostKarma + user.CommentKarma
		if float64(karma) < minKarma {
			return ErrNotAllowed
		}

		pending, err := repository.HasPendingAdminApplication(tx, userID)
		if err != nil {
			return mapDBError(err)
		}

		if pending {
			return ErrConflict
		}

		application := models.AdminApplication{
			UserID:       userID,
			Message:      message,
			KarmaAtApply: karma,
			Status:       "pending",
			CreatedAt:    s.Now(),
		}

		return mapDBError(
			repository.CreateAdminApplication(tx, &application),
		)
	})
}

func (s *Service) Applications(actorID uint) ([]models.AdminApplication, error) {
	if actorID == 0 {
		return nil, ErrInvalid
	}

	var applications []models.AdminApplication

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		actor, err := repository.GetUserByID(tx, actorID)
		if err != nil {
			return mapDBError(err)
		}

		if !actor.IsAdmin ||
			actor.IsOwner == nil ||
			!*actor.IsOwner ||
			actor.RemovedAt != nil {
			return ErrNotAllowed
		}

		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}

		applications, err = repository.ListPendingAdminApplications(tx)
		return mapDBError(err)
	})
	if err != nil {
		return nil, err
	}

	return applications, nil
}

// ApplicationItem is a pending application together with its applicant.
type ApplicationItem struct {
	Application models.AdminApplication
	User        AdminUser
}

// PendingApplications returns the pending applications with their applicants,
// loading all applicants in one batch. Applications whose applicant account is
// deleted are left out. Only the owner can list them.
func (s *Service) PendingApplications(actorID uint) ([]ApplicationItem, error) {
	applications, err := s.Applications(actorID)
	if err != nil {
		return nil, err
	}
	ids := make([]uint, 0, len(applications))
	for _, application := range applications {
		ids = append(ids, application.UserID)
	}
	users, err := s.adminUsers(ids)
	if err != nil {
		return nil, err
	}
	items := make([]ApplicationItem, 0, len(applications))
	for _, application := range applications {
		user, ok := users[application.UserID]
		if !ok {
			continue
		}
		items = append(items, ApplicationItem{Application: application, User: user})
	}
	return items, nil
}

func (s *Service) Decide(actorID, applicationID uint, approve bool) error {
	if actorID == 0 || applicationID == 0 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		actor, err := repository.GetUserByID(tx, actorID)
		if err != nil {
			return mapDBError(err)
		}

		if !actor.IsAdmin ||
			actor.IsOwner == nil ||
			!*actor.IsOwner ||
			actor.RemovedAt != nil {
			return ErrNotAllowed
		}

		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}

		application, err := repository.GetAdminApplicationForUpdate(tx, applicationID)
		if err != nil {
			return mapDBError(err)
		}

		if application.Status != "pending" {
			return ErrConflict
		}

		now := s.Now()
		status := "rejected"
		action := "admin_application_rejected"

		if approve {
			user, err := repository.GetAdminApplicantForUpdate(tx, application.UserID)
			if err != nil {
				return mapDBError(err)
			}

			if user.IsAdmin {
				return ErrNotAllowed
			}

			if err := s.ensureCanWrite(tx, user.ID); err != nil {
				return err
			}

			if err := repository.ApproveAdminUser(tx, user.ID, actorID, now); err != nil {
				return mapDBError(err)
			}

			status = "approved"
			action = "admin_application_approved"
		}

		if err := repository.UpdateAdminApplicationDecision(
			tx,
			application.ID,
			status,
			actorID,
			now,
		); err != nil {
			return mapDBError(err)
		}

		targetID := application.UserID
		notificationKind := "application_rejected"
		if approve {
			notificationKind = "application_approved"
		}

		if err := s.notify(tx, models.Notification{
			UserID: application.UserID,
			Kind:   notificationKind,
			Text:   "",
		}); err != nil {
			return err
		}
		return s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       action,
			TargetUserID: &targetID,
			Reason:       "Admin application " + status,
			CreatedAt:    now,
		})
	})
}

func (s *Service) Grant(actorID, adminID uint, perm string, cityID *uint) error {
	if actorID == 0 || adminID == 0 {
		return ErrInvalid
	}

	if !isKnownPermission(perm) {
		return ErrInvalid
	}

	if cityID != nil {
		if *cityID == 0 || isGlobalOnlyPermission(perm) {
			return ErrInvalid
		}
	}

	if actorID == adminID {
		return ErrNotAllowed
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermAdminsManage, nil); err != nil {
			return err
		}
		// An ID that does not fit in a PostgreSQL bigint belongs to no city.
		if cityID != nil && *cityID > math.MaxInt64 {
			return ErrNotFound
		}

		if err := s.can(tx, actorID, perm, cityID); err != nil {
			return err
		}

		target, err := repository.GetAdminTargetForUpdate(tx, adminID)
		if err != nil {
			return mapDBError(err)
		}

		if !target.IsAdmin ||
			target.RemovedAt != nil ||
			(target.IsOwner != nil && *target.IsOwner) {
			return ErrNotAllowed
		}

		if err := s.ensureCanWrite(tx, adminID); err != nil {
			return err
		}

		if cityID != nil {
			if _, err := repository.GetCityByID(tx, *cityID); err != nil {
				return mapDBError(err)
			}
		}

		permission, err := repository.GetAdminPermission(tx, perm)
		if err != nil {
			return mapDBError(err)
		}

		exists, err := repository.HasActiveAdminGrant(
			tx,
			adminID,
			permission.ID,
			cityID,
		)
		if err != nil {
			return mapDBError(err)
		}

		if exists {
			return ErrConflict
		}

		now := s.Now()

		grant := models.AdminGrant{
			AdminID:      adminID,
			PermissionID: permission.ID,
			CityID:       cityID,
			GrantedByID:  actorID,
			GrantedAt:    now,
		}

		if err := repository.CreateAdminGrant(tx, &grant); err != nil {
			return mapDBError(err)
		}

		targetID := adminID

		return s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       "admin_permission_granted",
			TargetUserID: &targetID,
			Reason:       "Granted " + perm,
			CreatedAt:    now,
		})
	})
}

func (s *Service) Revoke(actorID, grantID uint) error {
	if actorID == 0 || grantID == 0 {
		return ErrInvalid
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		grant, err := repository.GetAdminGrantForUpdate(tx, grantID)
		if err != nil {
			return mapDBError(err)
		}

		if grant.RevokedAt != nil {
			return ErrConflict
		}

		if actorID == grant.AdminID {
			return ErrNotAllowed
		}

		target, err := repository.GetUserByID(tx, grant.AdminID)
		if err != nil {
			return mapDBError(err)
		}

		if !target.IsAdmin ||
			target.RemovedAt != nil ||
			(target.IsOwner != nil && *target.IsOwner) {
			return ErrNotAllowed
		}

		permission, err := repository.GetAdminPermissionByID(
			tx,
			grant.PermissionID,
		)
		if err != nil {
			return mapDBError(err)
		}

		if err := s.can(tx, actorID, PermAdminsManage, nil); err != nil {
			return err
		}

		if err := s.can(tx, actorID, permission.Key, grant.CityID); err != nil {
			return err
		}

		now := s.Now()

		if err := repository.RevokeAdminGrant(tx, grant.ID, now); err != nil {
			return mapDBError(err)
		}

		targetID := grant.AdminID

		return s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       "admin_permission_revoked",
			TargetUserID: &targetID,
			Reason:       "Revoked " + permission.Key,
			CreatedAt:    now,
		})
	})
}

func (s *Service) RemoveAdmin(actorID, adminID uint) error {
	if actorID == 0 || adminID == 0 {
		return ErrInvalid
	}

	if actorID == adminID {
		return ErrNotAllowed
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.can(tx, actorID, PermAdminsManage, nil); err != nil {
			return err
		}

		target, err := repository.GetAdminTargetForUpdate(tx, adminID)
		if err != nil {
			return mapDBError(err)
		}

		if !target.IsAdmin || target.RemovedAt != nil {
			return ErrNotAllowed
		}

		if target.IsOwner != nil && *target.IsOwner {
			return ErrNotAllowed
		}

		grants, err := repository.ListActiveAdminGrantsForUpdate(tx, adminID)
		if err != nil {
			return mapDBError(err)
		}

		for _, grant := range grants {
			permission, err := repository.GetAdminPermissionByID(
				tx,
				grant.PermissionID,
			)
			if err != nil {
				return mapDBError(err)
			}

			if err := s.can(
				tx,
				actorID,
				permission.Key,
				grant.CityID,
			); err != nil {
				return err
			}
		}

		now := s.Now()

		if err := repository.RevokeAllAdminGrants(tx, adminID, now); err != nil {
			return mapDBError(err)
		}

		if err := repository.MarkAdminRemoved(tx, adminID, now); err != nil {
			return mapDBError(err)
		}

		return s.logAction(tx, models.ModerationAction{
			ActorID:      actorID,
			Action:       "admin_removed",
			TargetUserID: &adminID,
			Reason:       "Removed administrator",
			CreatedAt:    now,
		})
	})
}

func (s *Service) GrantsOf(actorID, adminID uint) ([]models.AdminGrant, error) {
	if actorID == 0 || adminID == 0 {
		return nil, ErrInvalid
	}

	var grants []models.AdminGrant

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		actor, err := repository.GetUserByID(tx, actorID)
		if err != nil {
			return mapDBError(err)
		}

		if !actor.IsAdmin || actor.RemovedAt != nil {
			return ErrNotAllowed
		}

		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}

		if actorID != adminID {
			if err := s.can(tx, actorID, PermAdminsManage, nil); err != nil {
				return err
			}
		}

		target, err := repository.GetUserByID(tx, adminID)
		if err != nil {
			return mapDBError(err)
		}

		if !target.IsAdmin || target.RemovedAt != nil {
			return ErrNotAllowed
		}

		grants, err = repository.ListActiveAdminGrants(tx, adminID)
		if err != nil {
			return mapDBError(err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return grants, nil
}

// TeamMember is an active admin with the permissions they hold.
type TeamMember struct {
	AdminUser
	Permissions []PermissionGrant
}

// Team returns the owner and every active admin. Requires admins.manage.
func (s *Service) Team(actorID uint) ([]TeamMember, error) {
	if err := s.can(s.DB, actorID, PermAdminsManage, nil); err != nil {
		return nil, err
	}
	ids, err := repository.ListActiveAdminIDs(s.DB)
	if err != nil {
		return nil, mapDBError(err)
	}
	users, err := s.adminUsers(ids)
	if err != nil {
		return nil, err
	}
	grants, err := repository.ListHeldGrants(s.DB, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	held := map[uint][]PermissionGrant{}
	for _, g := range grants {
		held[g.AdminID] = append(held[g.AdminID], PermissionGrant{ID: int64(g.ID), Key: g.Key, CityID: g.CityID, CitySlug: g.CitySlug})
	}
	team := make([]TeamMember, 0, len(ids))
	for _, id := range ids {
		user, ok := users[id]
		if !ok {
			continue
		}
		member := TeamMember{AdminUser: user, Permissions: held[id]}
		if user.Role == RoleOwner {
			// The owner holds every permission without a grant.
			access, err := s.Access(id)
			if err != nil {
				return nil, err
			}
			member.Permissions = access.Permissions
		}
		team = append(team, member)
	}
	return team, nil
}
