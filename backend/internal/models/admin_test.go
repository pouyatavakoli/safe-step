package models_test

import (
	"errors"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestUsers_AdminAttributesPersist(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("admin-attributes@example.test")
	mustCreate(t, db, user)
	var got models.User
	if err := db.First(&got, user.ID).Error; err != nil {
		t.Fatalf("load new user: %v", err)
	}
	if got.IsAdmin {
		t.Fatal("new user must not be admin by default")
	}
	if err := db.Model(&got).Update("is_admin", true).Error; err != nil {
		t.Fatalf("promote user: %v", err)
	}
	if err := db.First(&got, user.ID).Error; err != nil {
		t.Fatalf("reload promoted user: %v", err)
	}
	if !got.IsAdmin {
		t.Fatal("promotion did not persist")
	}
	if err := db.Model(&got).Update("is_admin", false).Error; err != nil {
		t.Fatalf("demote user: %v", err)
	}
	if err := db.First(&got, user.ID).Error; err != nil {
		t.Fatalf("reload demoted user: %v", err)
	}
	if got.IsAdmin {
		t.Fatal("demotion did not persist")
	}
}

func TestAdmins_OneOwner(t *testing.T) {
	db := testutil.NewDB(t)
	owner := newTestUser("owner@example.test")
	ordinary := newTestUser("ordinary-owner@example.test")
	third := newTestUser("second-owner@example.test")
	mustCreate(t, db, owner)
	mustCreate(t, db, ordinary)
	mustCreate(t, db, third)
	trueValue, falseValue := true, false
	owner.IsAdmin, owner.IsOwner, owner.AppointedAt = true, &trueValue, timePtr(time.Now())
	ordinary.IsOwner = &falseValue
	if err := db.Save(owner).Error; err != nil {
		t.Fatalf("save owner: %v", err)
	}
	if err := db.Save(ordinary).Error; err != nil {
		t.Fatalf("save non-owner: %v", err)
	}
	third.IsOwner = &trueValue
	if err := db.Save(third).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected second owner to be rejected, got %v", err)
	}
	nullOwner := newTestUser("unset-owner@example.test")
	mustCreate(t, db, nullOwner)
}

func timePtr(value time.Time) *time.Time { return &value }

func TestAdminGrants_NoDuplicateActive(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("grant-admin@example.test")
	mustCreate(t, db, user)
	permission := &models.Permission{Key: "test.permission", Description: "Test permission"}
	mustCreate(t, db, permission)
	first := &models.AdminGrant{AdminID: user.ID, PermissionID: permission.ID, GrantedByID: user.ID, GrantedAt: time.Now()}
	mustCreate(t, db, first)
	duplicate := &models.AdminGrant{AdminID: user.ID, PermissionID: permission.ID, GrantedByID: user.ID, GrantedAt: time.Now()}
	if err := db.Create(duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate active grant to fail, got %v", err)
	}
	if err := db.Model(first).Update("revoked_at", time.Now()).Error; err != nil {
		t.Fatalf("revoke first grant: %v", err)
	}
	mustCreate(t, db, &models.AdminGrant{AdminID: user.ID, PermissionID: permission.ID, GrantedByID: user.ID, GrantedAt: time.Now()})
}

func TestAdminApplications_OnePending(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("applicant@example.test")
	mustCreate(t, db, user)
	first := &models.AdminApplication{UserID: user.ID, Message: "First request", KarmaAtApply: 120, Status: "pending"}
	mustCreate(t, db, first)
	if err := db.Create(&models.AdminApplication{UserID: user.ID, Message: "Duplicate request", KarmaAtApply: 120, Status: "pending"}).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected duplicate pending application to fail, got %v", err)
	}
	if err := db.Model(first).Update("status", "rejected").Error; err != nil {
		t.Fatalf("reject first application: %v", err)
	}
	mustCreate(t, db, &models.AdminApplication{UserID: user.ID, Message: "New request", KarmaAtApply: 120, Status: "pending"})
}

func TestUserAdminHistorySurvivesDemotion(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("history-admin@example.test")
	user.IsAdmin = true
	mustCreate(t, db, user)
	permission := &models.Permission{Key: "history.permission", Description: "Historical grant"}
	mustCreate(t, db, permission)
	grant := &models.AdminGrant{AdminID: user.ID, PermissionID: permission.ID, GrantedByID: user.ID, GrantedAt: time.Now(), RevokedAt: timePtr(time.Now())}
	mustCreate(t, db, grant)
	action := &models.ModerationAction{ActorID: user.ID, Action: "review", TargetUserID: &user.ID, Reason: "Historical action", CreatedAt: time.Now()}
	mustCreate(t, db, action)
	if err := db.Model(user).Update("is_admin", false).Error; err != nil {
		t.Fatalf("demote user: %v", err)
	}
	var saved models.AdminGrant
	if err := db.First(&saved, grant.ID).Error; err != nil {
		t.Fatalf("historical grant disappeared after demotion: %v", err)
	}
	var savedAction models.ModerationAction
	if err := db.First(&savedAction, action.ID).Error; err != nil {
		t.Fatalf("historical moderation action disappeared after demotion: %v", err)
	}
	var demoted models.User
	if err := db.First(&demoted, user.ID).Error; err != nil {
		t.Fatalf("reload demoted user: %v", err)
	}
	if demoted.IsAdmin {
		t.Fatal("user remains admin after demotion")
	}
}

func TestSchema_UserAdminAttributes(t *testing.T) {
	db := testutil.NewDB(t)
	var columns []struct {
		Name     string  `gorm:"column:column_name"`
		Type     string  `gorm:"column:data_type"`
		Nullable string  `gorm:"column:is_nullable"`
		Default  *string `gorm:"column:column_default"`
	}
	if err := db.Raw(`SELECT column_name, data_type, is_nullable, column_default FROM information_schema.columns WHERE table_schema='public' AND table_name='users'`).Scan(&columns).Error; err != nil {
		t.Fatalf("read users columns: %v", err)
	}
	byName := map[string]struct {
		Type, Nullable string
		Default        *string
	}{}
	for _, c := range columns {
		byName[c.Name] = struct {
			Type, Nullable string
			Default        *string
		}{c.Type, c.Nullable, c.Default}
	}
	for name, want := range map[string]struct{ Type, Nullable, Default string }{
		"is_admin": {"boolean", "NO", "false"}, "is_owner": {"boolean", "YES", ""}, "appointed_by_id": {"bigint", "YES", ""}, "appointed_at": {"timestamp with time zone", "YES", ""}, "removed_at": {"timestamp with time zone", "YES", ""},
	} {
		got, ok := byName[name]
		if !ok {
			t.Fatalf("users.%s missing", name)
		}
		if got.Type != want.Type || got.Nullable != want.Nullable {
			t.Errorf("users.%s type/nullability = %s/%s, want %s/%s", name, got.Type, got.Nullable, want.Type, want.Nullable)
		}
		if want.Default == "" && got.Default != nil {
			t.Errorf("users.%s unexpectedly has default %q", name, *got.Default)
		}
		if want.Default != "" && (got.Default == nil || *got.Default != want.Default) {
			t.Errorf("users.%s default = %v, want %s", name, got.Default, want.Default)
		}
	}
	var admins int64
	if err := db.Raw("SELECT count(*) FROM pg_tables WHERE schemaname='public' AND tablename='admins'").Scan(&admins).Error; err != nil {
		t.Fatal(err)
	}
	if admins != 0 {
		t.Fatal("admins table must be removed")
	}
	var ownerIndex int64
	if err := db.Raw("SELECT count(*) FROM pg_indexes WHERE schemaname='public' AND indexname='idx_users_single_owner' AND indexdef LIKE '%WHERE is_owner'").Scan(&ownerIndex).Error; err != nil || ownerIndex != 1 {
		t.Fatalf("expected unique partial idx_users_single_owner, count=%d err=%v", ownerIndex, err)
	}
	var userForeignKeys int64
	if err := db.Raw(`SELECT count(*) FROM pg_constraint c JOIN pg_attribute a ON a.attrelid=c.conrelid AND a.attnum=c.conkey[1] WHERE c.contype='f' AND c.confrelid='users'::regclass AND ((c.conrelid='users'::regclass AND a.attname='appointed_by_id') OR (c.conrelid='admin_grants'::regclass AND a.attname IN ('admin_id','granted_by_id')) OR (c.conrelid='admin_applications'::regclass AND a.attname IN ('user_id','decided_by_id')) OR (c.conrelid='bans'::regclass AND a.attname IN ('user_id','issued_by_id')) OR (c.conrelid='reports'::regclass AND a.attname IN ('reporter_id','resolved_by_id')) OR (c.conrelid='moderation_actions'::regclass AND a.attname IN ('actor_id','target_user_id')) )`).Scan(&userForeignKeys).Error; err != nil || userForeignKeys != 11 {
		t.Fatalf("expected all 11 user-reference foreign keys, got %d err=%v", userForeignKeys, err)
	}
}

func TestAdminApplications_PendingHasNoDecider(t *testing.T) {
	db := testutil.NewDB(t)
	user := newTestUser("undecided@example.test")
	mustCreate(t, db, user)
	application := &models.AdminApplication{UserID: user.ID, Message: "Please", KarmaAtApply: 120}
	mustCreate(t, db, application)
	var got models.AdminApplication
	if err := db.First(&got, application.ID).Error; err != nil {
		t.Fatalf("load application: %v", err)
	}
	if got.Status != "pending" || got.DecidedByID != nil || got.DecidedAt != nil {
		t.Fatalf("new application must be pending and undecided: %+v", got)
	}
}
