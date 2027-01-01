package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestApply_LowKarma(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	err := s.Apply(user.ID, "I want to become an admin")
	requireErrorIs(t, err, ErrNotAllowed)

	var count int64
	requireNoError(t, tx.Model(&models.AdminApplication{}).
		Where("user_id = ?", user.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("applications = %d; want 0", count)
	}
}

func TestApply_Banned(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	requireNoError(t, tx.Model(&user).
		Update("post_karma", 150).Error)

	testutil.Ban(t, tx, user, nil)

	err := s.Apply(user.ID, "I want to become an admin")
	requireErrorIs(t, err, ErrNotAllowed)

	var count int64
	requireNoError(t, tx.Model(&models.AdminApplication{}).
		Where("user_id = ?", user.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("applications = %d; want 0", count)
	}
}

func TestApply_AlreadyAdmin(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.Admin(t, tx)

	requireNoError(t, tx.Model(&user).
		Update("post_karma", 150).Error)

	err := s.Apply(user.ID, "I want to become an admin")
	requireErrorIs(t, err, ErrNotAllowed)

	var count int64
	requireNoError(t, tx.Model(&models.AdminApplication{}).
		Where("user_id = ?", user.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("applications = %d; want 0", count)
	}
}

func TestApply_Twice(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	requireNoError(t, tx.Model(&user).
		Updates(map[string]any{
			"post_karma":    70,
			"comment_karma": 50,
		}).Error)

	requireNoError(t, s.Apply(user.ID, "  I want to help moderate  "))

	err := s.Apply(user.ID, "Another application")
	requireErrorIs(t, err, ErrConflict)

	var applications []models.AdminApplication
	requireNoError(t, tx.
		Where("user_id = ?", user.ID).
		Find(&applications).Error)

	if len(applications) != 1 {
		t.Fatalf("applications = %d; want 1", len(applications))
	}

	app := applications[0]

	if app.Status != "pending" {
		t.Fatalf("status = %q; want pending", app.Status)
	}

	if app.KarmaAtApply != 120 {
		t.Fatalf("karma = %d; want 120", app.KarmaAtApply)
	}

	if app.Message != "I want to help moderate" {
		t.Fatalf("message = %q; unexpected value", app.Message)
	}
}

func TestApplications_OwnerOnly(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx)
	ordinary := testutil.User(t, tx)
	applicant := testutil.User(t, tx)

	requireNoError(t, tx.Model(&applicant).
		Update("post_karma", 150).Error)

	requireNoError(t, s.Apply(applicant.ID, "I want to help"))

	applications, err := s.Applications(owner.ID)
	requireNoError(t, err)

	if len(applications) != 1 {
		t.Fatalf("applications = %d; want 1", len(applications))
	}

	if applications[0].UserID != applicant.ID {
		t.Fatalf("applicant ID = %d; want %d",
			applications[0].UserID, applicant.ID)
	}

	if applications[0].Status != "pending" {
		t.Fatalf("status = %q; want pending", applications[0].Status)
	}

	for _, tc := range []struct {
		name string
		id   uint
	}{
		{"ordinary user", ordinary.ID},
		{"regular admin", admin.ID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := s.Applications(tc.id)
			requireErrorIs(t, err, ErrNotAllowed)

			if result != nil {
				t.Fatal("unauthorized user received applications")
			}
		})
	}
}

func TestApplications_PendingOnly(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)

	for _, status := range []string{"pending", "approved", "rejected"} {
		user := testutil.User(t, tx)

		application := models.AdminApplication{
			UserID:       user.ID,
			Message:      "Admin application",
			KarmaAtApply: 120,
			Status:       status,
			CreatedAt:    s.Now(),
		}

		requireNoError(t, tx.Create(&application).Error)
	}

	applications, err := s.Applications(owner.ID)
	requireNoError(t, err)

	if len(applications) != 1 {
		t.Fatalf("applications = %d; want 1", len(applications))
	}

	if applications[0].Status != "pending" {
		t.Fatalf("status = %q; want pending", applications[0].Status)
	}
}

func TestApplications_BannedOwner(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	testutil.Ban(t, tx, owner, nil)

	applications, err := s.Applications(owner.ID)
	requireErrorIs(t, err, ErrNotAllowed)

	if applications != nil {
		t.Fatal("banned owner received applications")
	}
}

func TestDecide_OwnerOnly(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx)
	ordinary := testutil.User(t, tx)
	applicant := testutil.User(t, tx)

	application := models.AdminApplication{
		UserID:       applicant.ID,
		Message:      "I want to help",
		KarmaAtApply: 120,
		Status:       "pending",
		CreatedAt:    s.Now(),
	}
	requireNoError(t, tx.Create(&application).Error)

	for _, tc := range []struct {
		name string
		id   uint
	}{
		{"ordinary user", ordinary.ID},
		{"regular admin", admin.ID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := s.Decide(tc.id, application.ID, true)
			requireErrorIs(t, err, ErrNotAllowed)
		})
	}

	var stored models.AdminApplication
	requireNoError(t, tx.First(&stored, application.ID).Error)

	if stored.Status != "pending" {
		t.Fatalf("status = %q; want pending", stored.Status)
	}

	testutil.Ban(t, tx, owner, nil)

	err := s.Decide(owner.ID, application.ID, true)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestDecide_Approve(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	applicant := testutil.User(t, tx)

	application := models.AdminApplication{
		UserID:       applicant.ID,
		Message:      "I want to help moderate",
		KarmaAtApply: 150,
		Status:       "pending",
		CreatedAt:    s.Now(),
	}
	requireNoError(t, tx.Create(&application).Error)

	requireNoError(t, s.Decide(owner.ID, application.ID, true))

	var stored models.AdminApplication
	requireNoError(t, tx.First(&stored, application.ID).Error)

	if stored.Status != "approved" ||
		stored.DecidedByID == nil ||
		*stored.DecidedByID != owner.ID ||
		stored.DecidedAt == nil {
		t.Fatalf("invalid decision: %+v", stored)
	}

	var user models.User
	requireNoError(t, tx.First(&user, applicant.ID).Error)

	if !user.IsAdmin ||
		user.RemovedAt != nil ||
		user.AppointedByID == nil ||
		*user.AppointedByID != owner.ID ||
		user.AppointedAt == nil {
		t.Fatal("applicant was not correctly promoted")
	}

	var grantCount int64
	requireNoError(t, tx.Model(&models.AdminGrant{}).
		Where("admin_id = ? AND revoked_at IS NULL", applicant.ID).
		Count(&grantCount).Error)

	if grantCount != 0 {
		t.Fatalf("new admin has %d grants; want 0", grantCount)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND target_user_id = ?", owner.ID, applicant.ID).
		Find(&actions).Error)

	if len(actions) != 1 {
		t.Fatalf("moderation actions = %d; want 1", len(actions))
	}

	if actions[0].Action != "admin_application_approved" {
		t.Fatalf("unexpected action: %q", actions[0].Action)
	}

	err := s.Decide(owner.ID, application.ID, true)
	requireErrorIs(t, err, ErrConflict)
}

func TestDecide_Reject(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	applicant := testutil.User(t, tx)

	application := models.AdminApplication{
		UserID:       applicant.ID,
		Message:      "I want to become an admin",
		KarmaAtApply: 150,
		Status:       "pending",
		CreatedAt:    s.Now(),
	}
	requireNoError(t, tx.Create(&application).Error)

	requireNoError(t, s.Decide(owner.ID, application.ID, false))

	var stored models.AdminApplication
	requireNoError(t, tx.First(&stored, application.ID).Error)

	if stored.Status != "rejected" ||
		stored.DecidedByID == nil ||
		*stored.DecidedByID != owner.ID ||
		stored.DecidedAt == nil {
		t.Fatalf("invalid rejection decision: %+v", stored)
	}

	var user models.User
	requireNoError(t, tx.First(&user, applicant.ID).Error)

	if user.IsAdmin {
		t.Fatal("rejected applicant became an admin")
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND target_user_id = ?", owner.ID, applicant.ID).
		Find(&actions).Error)

	if len(actions) != 1 {
		t.Fatalf("moderation actions = %d; want 1", len(actions))
	}

	if actions[0].Action != "admin_application_rejected" {
		t.Fatalf("unexpected action: %q", actions[0].Action)
	}

	err := s.Decide(owner.ID, application.ID, false)
	requireErrorIs(t, err, ErrConflict)

	var count int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ?", owner.ID, applicant.ID).
		Count(&count).Error)

	if count != 1 {
		t.Fatalf("moderation actions = %d; want 1", count)
	}
}

func TestGrant_OnlyWhatYouHold(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	actor := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermAdminsManage,
			GrantedByID:   owner.ID,
		},
		testutil.AdminGrantSpec{
			PermissionKey: PermContentModerate,
			GrantedByID:   owner.ID,
		},
	)
	target := testutil.Admin(t, tx)

	err := s.Grant(actor.ID, target.ID, PermReportsReview, nil)
	requireErrorIs(t, err, ErrNotAllowed)

	requireNoError(t, s.Grant(
		actor.ID,
		target.ID,
		PermContentModerate,
		nil,
	))

	var grants []models.AdminGrant
	requireNoError(t, tx.
		Where("admin_id = ? AND revoked_at IS NULL", target.ID).
		Find(&grants).Error)

	if len(grants) != 1 {
		t.Fatalf("grants = %d; want 1", len(grants))
	}

	var permission models.Permission
	requireNoError(t, tx.First(&permission, grants[0].PermissionID).Error)

	if permission.Key != PermContentModerate {
		t.Fatalf("permission = %q; want %q", permission.Key, PermContentModerate)
	}

	var actionCount int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ?", actor.ID, target.ID).
		Count(&actionCount).Error)

	if actionCount != 1 {
		t.Fatalf("actions = %d; want 1", actionCount)
	}
}

func TestGrant_CannotWidenScope(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	actor := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermAdminsManage,
			GrantedByID:   owner.ID,
		},
		testutil.AdminGrantSpec{
			PermissionKey: PermNeighborhoodsManage,
			GrantedByID:   owner.ID,
			CityID:        &cityA.ID,
		},
	)

	target := testutil.Admin(t, tx)

	requireErrorIs(t,
		s.Grant(actor.ID, target.ID, PermNeighborhoodsManage, nil),
		ErrNotAllowed,
	)

	requireErrorIs(t,
		s.Grant(actor.ID, target.ID, PermNeighborhoodsManage, &cityB.ID),
		ErrNotAllowed,
	)

	requireNoError(t,
		s.Grant(actor.ID, target.ID, PermNeighborhoodsManage, &cityA.ID),
	)

	var grants []models.AdminGrant
	requireNoError(t, tx.
		Where("admin_id = ? AND revoked_at IS NULL", target.ID).
		Find(&grants).Error)

	if len(grants) != 1 {
		t.Fatalf("grants = %d; want 1", len(grants))
	}

	if grants[0].CityID == nil || *grants[0].CityID != cityA.ID {
		t.Fatal("grant scope is incorrect")
	}
}

func TestGrant_CityOnPlatformPermission(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	target := testutil.Admin(t, tx)
	city := testutil.City(t, tx, "open")

	err := s.Grant(owner.ID, target.ID, PermCitiesManage, &city.ID)
	requireErrorIs(t, err, ErrInvalid)

	var grantCount int64
	requireNoError(t, tx.Model(&models.AdminGrant{}).
		Where("admin_id = ?", target.ID).
		Count(&grantCount).Error)

	if grantCount != 0 {
		t.Fatalf("grants = %d; want 0", grantCount)
	}

	var actionCount int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ?", owner.ID, target.ID).
		Count(&actionCount).Error)

	if actionCount != 0 {
		t.Fatalf("actions = %d; want 0", actionCount)
	}
}

func TestGrant_SelfAndOwner(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx)
	requireNoError(t, tx.Create(&models.Permission{
		Key:         PermAdminsManage,
		Description: "Manage administrators",
	}).Error)
	requireErrorIs(t,
		s.Grant(owner.ID, owner.ID, PermStatsView, nil),
		ErrNotAllowed,
	)

	requireNoError(t,
		s.Grant(owner.ID, admin.ID, PermAdminsManage, nil),
	)

	requireErrorIs(t,
		s.Grant(admin.ID, admin.ID, PermAdminsManage, nil),
		ErrNotAllowed,
	)

	requireErrorIs(t,
		s.Grant(admin.ID, owner.ID, PermAdminsManage, nil),
		ErrNotAllowed,
	)

	var count int64
	requireNoError(t, tx.Model(&models.AdminGrant{}).
		Where("admin_id = ?", owner.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("owner grants = %d; want 0", count)
	}
}

func TestGrant_Duplicate(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	target := testutil.Admin(t, tx)
	requireNoError(t, tx.Create(&models.Permission{
		Key:         PermStatsView,
		Description: "View statistics",
	}).Error)
	requireNoError(t, s.Grant(
		owner.ID, target.ID, PermStatsView, nil,
	))

	requireErrorIs(t,
		s.Grant(owner.ID, target.ID, PermStatsView, nil),
		ErrConflict,
	)

	var grants int64
	requireNoError(t, tx.Model(&models.AdminGrant{}).
		Where("admin_id = ? AND revoked_at IS NULL", target.ID).
		Count(&grants).Error)

	if grants != 1 {
		t.Fatalf("active grants = %d; want 1", grants)
	}

	var actions int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ?", owner.ID, target.ID).
		Count(&actions).Error)

	if actions != 1 {
		t.Fatalf("actions = %d; want 1", actions)
	}
}

func TestRevoke_Owner(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx)

	grant := testutil.Grant(t, tx, admin, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
	})

	requireNoError(t, s.Revoke(owner.ID, grant.ID))

	var stored models.AdminGrant
	requireNoError(t, tx.First(&stored, grant.ID).Error)

	if stored.RevokedAt == nil {
		t.Fatal("grant was not revoked")
	}

	if !stored.RevokedAt.Equal(s.Now()) {
		t.Fatalf("revoked_at = %v; want %v", stored.RevokedAt, s.Now())
	}

	var activeCount int64
	requireNoError(t, tx.Model(&models.AdminGrant{}).
		Where("admin_id = ? AND revoked_at IS NULL", admin.ID).
		Count(&activeCount).Error)

	if activeCount != 0 {
		t.Fatalf("active grants = %d; want 0", activeCount)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND target_user_id = ?", owner.ID, admin.ID).
		Find(&actions).Error)

	if len(actions) != 1 {
		t.Fatalf("actions = %d; want 1", len(actions))
	}

	if actions[0].Action != "admin_permission_revoked" {
		t.Fatalf("action = %q; want admin_permission_revoked", actions[0].Action)
	}

	err := s.Revoke(owner.ID, grant.ID)
	requireErrorIs(t, err, ErrConflict)

	var count int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ?", owner.ID, admin.ID).
		Count(&count).Error)

	if count != 1 {
		t.Fatalf("actions = %d; want 1", count)
	}
}

func TestRevoke_SelfAndScope(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	actor := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermAdminsManage,
			GrantedByID:   owner.ID,
		},
		testutil.AdminGrantSpec{
			PermissionKey: PermContentModerate,
			GrantedByID:   owner.ID,
			CityID:        &cityA.ID,
		},
	)

	target := testutil.Admin(t, tx)

	var ownGrant models.AdminGrant

	requireNoError(t, tx.
		Where("admin_id = ? AND city_id = ? AND revoked_at IS NULL", actor.ID, cityA.ID).
		First(&ownGrant).Error)

	otherCityGrant := testutil.Grant(t, tx, target, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
		CityID:        &cityB.ID,
	})

	globalGrant := testutil.Grant(t, tx, target, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
	})

	allowedGrant := testutil.Grant(t, tx, target, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
		CityID:        &cityA.ID,
	})

	for _, grantID := range []uint{
		ownGrant.ID,
		otherCityGrant.ID,
		globalGrant.ID,
	} {
		requireErrorIs(t, s.Revoke(actor.ID, grantID), ErrNotAllowed)

		var stored models.AdminGrant
		requireNoError(t, tx.First(&stored, grantID).Error)

		if stored.RevokedAt != nil {
			t.Fatalf("grant %d was revoked without authorization", grantID)
		}
	}

	requireNoError(t, s.Revoke(actor.ID, allowedGrant.ID))

	var stored models.AdminGrant
	requireNoError(t, tx.First(&stored, allowedGrant.ID).Error)

	if stored.RevokedAt == nil {
		t.Fatal("authorized grant was not revoked")
	}

	var actionCount int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ?", actor.ID, target.ID).
		Count(&actionCount).Error)

	if actionCount != 1 {
		t.Fatalf("moderation actions = %d; want 1", actionCount)
	}
}

func TestRemoveAdmin(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermContentModerate,
			GrantedByID:   owner.ID,
		},
		testutil.AdminGrantSpec{
			PermissionKey: PermStatsView,
			GrantedByID:   owner.ID,
		},
	)

	requireErrorIs(t, s.RemoveAdmin(admin.ID, admin.ID), ErrNotAllowed)
	requireErrorIs(t, s.RemoveAdmin(admin.ID, owner.ID), ErrNotAllowed)

	requireNoError(t, s.RemoveAdmin(owner.ID, admin.ID))

	var stored models.User
	requireNoError(t, tx.First(&stored, admin.ID).Error)

	if stored.IsAdmin {
		t.Fatal("removed user is still an admin")
	}

	if stored.RemovedAt == nil {
		t.Fatal("removed_at was not set")
	}

	if !stored.RemovedAt.Equal(s.Now()) {
		t.Fatalf("removed_at = %v; want %v", stored.RemovedAt, s.Now())
	}

	var grants []models.AdminGrant
	requireNoError(t, tx.
		Where("admin_id = ?", admin.ID).
		Find(&grants).Error)

	if len(grants) != 2 {
		t.Fatalf("grants = %d; want 2", len(grants))
	}

	for _, grant := range grants {
		if grant.RevokedAt == nil {
			t.Fatalf("grant %d was not revoked", grant.ID)
		}
		if !grant.RevokedAt.Equal(s.Now()) {
			t.Fatalf("grant %d has incorrect revoked_at", grant.ID)
		}
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND target_user_id = ?", owner.ID, admin.ID).
		Find(&actions).Error)

	if len(actions) != 1 {
		t.Fatalf("actions = %d; want 1", len(actions))
	}

	if actions[0].Action != "admin_removed" {
		t.Fatalf("action = %q; want admin_removed", actions[0].Action)
	}

	requireErrorIs(t, s.RemoveAdmin(owner.ID, admin.ID), ErrNotAllowed)
}

func TestRemoveAdmin_CannotRemoveBeyondScope(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	actor := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermAdminsManage,
			GrantedByID:   owner.ID,
		},
		testutil.AdminGrantSpec{
			PermissionKey: PermContentModerate,
			GrantedByID:   owner.ID,
			CityID:        &cityA.ID,
		},
	)

	target := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermContentModerate,
			GrantedByID:   owner.ID,
			CityID:        &cityB.ID,
		},
	)

	requireErrorIs(t, s.RemoveAdmin(actor.ID, target.ID), ErrNotAllowed)

	var stored models.User
	requireNoError(t, tx.First(&stored, target.ID).Error)

	if !stored.IsAdmin || stored.RemovedAt != nil {
		t.Fatal("target admin was removed without sufficient permissions")
	}

	var grant models.AdminGrant
	requireNoError(t, tx.
		Where("admin_id = ? AND revoked_at IS NULL", target.ID).
		First(&grant).Error)

	if grant.RevokedAt != nil {
		t.Fatal("target grant was revoked without authorization")
	}

	var actionCount int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ?", actor.ID, target.ID).
		Count(&actionCount).Error)

	if actionCount != 0 {
		t.Fatalf("moderation actions = %d; want 0", actionCount)
	}
}

func TestGrantsOf_AccessAndActiveOnly(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	ordinary := testutil.User(t, tx)

	admin := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermContentModerate,
			GrantedByID:   owner.ID,
		},
		testutil.AdminGrantSpec{
			PermissionKey: PermStatsView,
			GrantedByID:   owner.ID,
		},
	)

	manager := testutil.Admin(t, tx,
		testutil.AdminGrantSpec{
			PermissionKey: PermAdminsManage,
			GrantedByID:   owner.ID,
		},
	)

	otherAdmin := testutil.Admin(t, tx)

	var revokedGrant models.AdminGrant
	requireNoError(t, tx.
		Where("admin_id = ? AND revoked_at IS NULL", admin.ID).
		Order("id ASC").
		First(&revokedGrant).Error)

	requireNoError(t, s.Revoke(owner.ID, revokedGrant.ID))

	ownerGrants, err := s.GrantsOf(owner.ID, admin.ID)
	requireNoError(t, err)

	if len(ownerGrants) != 1 {
		t.Fatalf("owner received %d grants; want 1", len(ownerGrants))
	}

	if ownerGrants[0].ID == revokedGrant.ID {
		t.Fatal("revoked grant was returned")
	}

	ownGrants, err := s.GrantsOf(admin.ID, admin.ID)
	requireNoError(t, err)

	if len(ownGrants) != 1 {
		t.Fatalf("admin received %d own grants; want 1", len(ownGrants))
	}

	managerGrants, err := s.GrantsOf(manager.ID, admin.ID)
	requireNoError(t, err)

	if len(managerGrants) != 1 {
		t.Fatalf("manager received %d grants; want 1", len(managerGrants))
	}

	for _, actorID := range []uint{ordinary.ID, otherAdmin.ID} {
		grants, err := s.GrantsOf(actorID, admin.ID)
		requireErrorIs(t, err, ErrNotAllowed)

		if grants != nil {
			t.Fatal("unauthorized user received admin grants")
		}
	}
}

func TestApply_FormerAdminReapproval(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx)

	requireNoError(t, tx.Model(&admin).
		Update("post_karma", 150).Error)

	requireNoError(t, s.RemoveAdmin(owner.ID, admin.ID))

	requireNoError(t, s.Apply(admin.ID, "I want to return as an admin"))

	var application models.AdminApplication
	requireNoError(t, tx.
		Where("user_id = ? AND status = ?", admin.ID, "pending").
		First(&application).Error)

	requireNoError(t, s.Decide(owner.ID, application.ID, true))

	var restored models.User
	requireNoError(t, tx.First(&restored, admin.ID).Error)

	if !restored.IsAdmin {
		t.Fatal("former admin was not reapproved")
	}

	if restored.RemovedAt != nil {
		t.Fatal("removed_at was not cleared")
	}

	if restored.AppointedByID == nil || *restored.AppointedByID != owner.ID {
		t.Fatal("appointed_by_id is incorrect")
	}

	var activeGrants int64
	requireNoError(t, tx.Model(&models.AdminGrant{}).
		Where("admin_id = ? AND revoked_at IS NULL", admin.ID).
		Count(&activeGrants).Error)

	if activeGrants != 0 {
		t.Fatalf("active grants = %d; want 0", activeGrants)
	}
}

func TestApply_PersianMessageLength(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	requireNoError(t, tx.Model(&user).Update("post_karma", 150).Error)

	message := strings.Repeat("ا", 1000)

	err := s.Apply(user.ID, message)
	requireNoError(t, err)

	var application models.AdminApplication
	requireNoError(t, tx.Where("user_id = ?", user.ID).First(&application).Error)

	if application.Message != message {
		t.Fatal("stored message does not match the submitted message")
	}
}

func TestApply_PersianMessageTooLong(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user := testutil.User(t, tx)

	requireNoError(t, tx.Model(&user).Update("post_karma", 150).Error)

	message := strings.Repeat("ا", 1001)

	err := s.Apply(user.ID, message)
	requireErrorIs(t, err, ErrInvalid)

	var count int64
	requireNoError(t, tx.Model(&models.AdminApplication{}).
		Where("user_id = ?", user.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("applications = %d; want 0", count)
	}
}
func TestRevokeAndRemoveAdmin_Concurrent(t *testing.T) {
	db := testutil.NewDB(t)
	owner := testutil.Owner(t, db)

	for round := 0; round < 20; round++ {
		admin := testutil.Admin(t, db)

		grant := testutil.Grant(t, db, admin, testutil.AdminGrantSpec{
			PermissionKey: PermContentModerate,
			GrantedByID:   owner.ID,
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		s := testService(db.WithContext(ctx))

		start := make(chan struct{})
		results := make(chan error, 2)

		go func() {
			<-start
			results <- s.Revoke(owner.ID, grant.ID)
		}()

		go func() {
			<-start
			results <- s.RemoveAdmin(owner.ID, admin.ID)
		}()

		close(start)

		for i := 0; i < 2; i++ {
			select {
			case err := <-results:
				if err != nil && !errors.Is(err, ErrConflict) {
					cancel()
					t.Fatalf("round %d: unexpected error: %v", round, err)
				}
			case <-ctx.Done():
				cancel()
				t.Fatalf("round %d: operations timed out: %v", round, ctx.Err())
			}
		}

		cancel()
	}
}
func TestDecide_NotifiesApplicant(t *testing.T) {
	for _, tc := range []struct {
		name    string
		approve bool
		kind    string
	}{
		{"approved", true, "application_approved"},
		{"rejected", false, "application_rejected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testDB(t)
			s := testService(db)

			owner := testutil.Owner(t, db)
			applicant := testutil.User(t, db)

			application := models.AdminApplication{
				UserID:       applicant.ID,
				Message:      "I want to become an admin",
				KarmaAtApply: 150,
				Status:       "pending",
				CreatedAt:    s.Now(),
			}
			requireNoError(t, db.Create(&application).Error)

			requireNoError(t, s.Decide(owner.ID, application.ID, tc.approve))

			var notifications []models.Notification
			requireNoError(t, db.Where("user_id = ?", applicant.ID).
				Find(&notifications).Error)

			if len(notifications) != 1 {
				t.Fatalf("notifications = %d, want 1", len(notifications))
			}

			n := notifications[0]
			if n.Kind != tc.kind ||
				n.UserID != applicant.ID ||
				n.ActorID != nil ||
				n.ContentID != nil ||
				n.NeighborhoodID != nil ||
				n.Text != "" ||
				n.IsRead {
				t.Fatalf("invalid notification: %+v", n)
			}

			requireErrorIs(t,
				s.Decide(owner.ID, application.ID, tc.approve),
				ErrConflict,
			)

			var count int64
			requireNoError(t, db.Model(&models.Notification{}).
				Where("user_id = ?", applicant.ID).
				Count(&count).Error)

			if count != 1 {
				t.Fatalf("notifications after duplicate decision = %d, want 1", count)
			}
		})
	}
}
func TestDecide_NotificationFailureRollsBack(t *testing.T) {
	for _, tc := range []struct {
		name    string
		approve bool
	}{
		{"approved", true},
		{"rejected", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testDB(t)
			s := testService(db)

			owner := testutil.Owner(t, db)
			applicant := testutil.User(t, db)

			application := models.AdminApplication{
				UserID:       applicant.ID,
				Message:      "I want to help moderate",
				KarmaAtApply: 150,
				Status:       "pending",
				CreatedAt:    s.Now(),
			}
			requireNoError(t, db.Create(&application).Error)

			requireNoError(t, db.Exec(`
				CREATE FUNCTION reject_application_notification() RETURNS trigger AS $$
				BEGIN
					IF NEW.kind IN ('application_approved', 'application_rejected') THEN
						RAISE EXCEPTION 'notification insert rejected';
					END IF;
					RETURN NEW;
				END;
				$$ LANGUAGE plpgsql
			`).Error)

			requireNoError(t, db.Exec(`
				CREATE TRIGGER reject_application_notification
				BEFORE INSERT ON notifications
				FOR EACH ROW
				EXECUTE FUNCTION reject_application_notification()
			`).Error)

			err := s.Decide(owner.ID, application.ID, tc.approve)
			if err == nil {
				t.Fatal("Decide succeeded despite notification failure")
			}

			var stored models.AdminApplication
			requireNoError(t, db.First(&stored, application.ID).Error)

			if stored.Status != "pending" ||
				stored.DecidedByID != nil ||
				stored.DecidedAt != nil {
				t.Fatalf("application was not rolled back: %+v", stored)
			}

			var user models.User
			requireNoError(t, db.First(&user, applicant.ID).Error)

			if user.IsAdmin || user.AppointedByID != nil || user.AppointedAt != nil {
				t.Fatalf("applicant role was not rolled back: %+v", user)
			}

			var actions int64
			requireNoError(t, db.Model(&models.ModerationAction{}).
				Where("target_user_id = ? AND action IN ?",
					applicant.ID,
					[]string{"admin_application_approved", "admin_application_rejected"}).
				Count(&actions).Error)

			if actions != 0 {
				t.Fatalf("moderation actions = %d, want 0", actions)
			}
		})
	}
}
