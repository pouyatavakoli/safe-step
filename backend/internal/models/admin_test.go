package models_test

import (
	"errors"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestAdmins_OneOwner(t *testing.T) {
	db := testutil.NewDB(t)
	owner := newTestUser("owner@example.test")
	second := newTestUser("nonowner@example.test")
	mustCreate(t, db, owner)
	mustCreate(t, db, second)
	now := time.Now()
	mustCreate(t, db, &models.Admin{UserID: owner.ID, IsOwner: true, AppointedAt: now})
	mustCreate(t, db, &models.Admin{UserID: second.ID, IsOwner: false, AppointedAt: now})
	third := newTestUser("second-owner@example.test")
	mustCreate(t, db, third)
	err := db.Create(&models.Admin{UserID: third.ID, IsOwner: true, AppointedAt: now}).Error
	if !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected second owner to be rejected as duplicate, got %v", err)
	}
}

func TestAdminGrants_NoDuplicateActive(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("grant-admin@example.test")
	mustCreate(t, db, user)
	mustCreate(t, db, &models.Admin{UserID: user.ID, IsOwner: false, AppointedAt: time.Now()})
	permission := &models.Permission{Key: "test.permission", Desc: "Test permission"}
	mustCreate(t, db, permission)
	first := &models.AdminGrant{ID: 1, AdminID: user.ID, PermissionID: permission.ID, GrantedByID: user.ID, GrantedAt: time.Now()}
	mustCreate(t, db, first)
	duplicate := &models.AdminGrant{ID: 2, AdminID: user.ID, PermissionID: permission.ID, GrantedByID: user.ID, GrantedAt: time.Now()}
	if err := db.Create(duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate active grant to fail, got %v", err)
	}
	if err := db.Model(first).Update("revoked_at", time.Now()).Error; err != nil {
		t.Fatalf("revoke first grant: %v", err)
	}
	permitted := &models.AdminGrant{ID: 3, AdminID: user.ID, PermissionID: permission.ID, GrantedByID: user.ID, GrantedAt: time.Now()}
	mustCreate(t, db, permitted)
}

func TestAdminApplications_OnePending(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("applicant@example.test")
	mustCreate(t, db, user)
	mustCreate(t, db, &models.AdminApplication{ID: 1, UserID: user.ID, Message: "First request", KarmaAtApply: 120, Status: "pending", DecidedByID: user.ID})
	duplicate := &models.AdminApplication{ID: 2, UserID: user.ID, Message: "Duplicate request", KarmaAtApply: 120, Status: "pending", DecidedByID: user.ID}
	if err := db.Create(duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate pending application to fail, got %v", err)
	}
	if err := db.Model(&models.AdminApplication{}).Where("id = ?", 1).Update("status", "rejected").Error; err != nil {
		t.Fatalf("reject first application: %v", err)
	}
	mustCreate(t, db, &models.AdminApplication{ID: 3, UserID: user.ID, Message: "New request", KarmaAtApply: 120, Status: "pending", DecidedByID: user.ID})
}
