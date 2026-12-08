package model

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	sqlmysql "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestAuthFlowIsBoundAndConsumedOnce(t *testing.T) {
	truncateTables(t)

	token, created, err := CreateAuthFlow(AuthFlowCreate{
		Purpose:   AuthFlowPurposeOAuth,
		Provider:  "github",
		Intent:    AuthFlowIntentBind,
		UserId:    42,
		SessionId: "session-a",
		Payload:   `{"affiliate_code":"invite"}`,
		ExpiresAt: time.Now().Add(time.Minute),
	})
	require.NoError(t, err)
	require.NotEmpty(t, token)
	assert.NotEqual(t, token, created.TokenHash)

	_, err = ConsumeAuthFlow(token, AuthFlowMatch{
		Purpose:   AuthFlowPurposeOAuth,
		Provider:  "github",
		Intent:    AuthFlowIntentBind,
		UserId:    99,
		SessionId: "session-a",
	})
	assert.ErrorIs(t, err, ErrAuthFlowInvalid)

	peeked, err := GetAuthFlow(token, AuthFlowMatch{Purpose: AuthFlowPurposeOAuth, Provider: "github"})
	require.NoError(t, err)
	assert.Nil(t, peeked.ConsumedAt)

	consumed, err := ConsumeAuthFlow(token, AuthFlowMatch{
		Purpose:   AuthFlowPurposeOAuth,
		Provider:  "github",
		Intent:    AuthFlowIntentBind,
		UserId:    42,
		SessionId: "session-a",
	})
	require.NoError(t, err)
	require.NotNil(t, consumed.ConsumedAt)

	_, err = ConsumeAuthFlow(token, AuthFlowMatch{Purpose: AuthFlowPurposeOAuth})
	assert.ErrorIs(t, err, ErrAuthFlowConsumed)
}

func TestAuthFlowExpiryIsEnforced(t *testing.T) {
	truncateTables(t)

	token, flow, err := CreateAuthFlow(AuthFlowCreate{
		Purpose:   AuthFlowPurposeTwoFALogin,
		UserId:    7,
		ExpiresAt: time.Now().Add(time.Minute),
	})
	require.NoError(t, err)
	require.NoError(t, DB.Model(&AuthFlow{}).Where("id = ?", flow.Id).Update("expires_at", time.Now().Add(-time.Second)).Error)

	_, err = GetAuthFlow(token, AuthFlowMatch{Purpose: AuthFlowPurposeTwoFALogin})
	assert.True(t, errors.Is(err, ErrAuthFlowExpired))
	_, err = ConsumeAuthFlow(token, AuthFlowMatch{Purpose: AuthFlowPurposeTwoFALogin})
	assert.True(t, errors.Is(err, ErrAuthFlowExpired))
}

func TestExternalAuthAssertionCanOnlyBeClaimedOnce(t *testing.T) {
	truncateTables(t)
	expiresAt := time.Now().Add(time.Minute)

	require.NoError(t, ClaimExternalAuthAssertion(AuthFlowPurposeTelegramAssertion, "signed-assertion", expiresAt))
	err := ClaimExternalAuthAssertion(AuthFlowPurposeTelegramAssertion, "signed-assertion", expiresAt)
	assert.ErrorIs(t, err, ErrAuthFlowConsumed)

	require.NoError(t, ClaimExternalAuthAssertion(AuthFlowPurposeTelegramAssertion, "different-assertion", expiresAt))
}

func TestConsumeAuthFlowWithActionRollsBackTogether(t *testing.T) {
	truncateTables(t)
	token, _, err := CreateAuthFlow(AuthFlowCreate{
		Purpose:   AuthFlowPurposeTelegramBind,
		UserId:    42,
		SessionId: "session-a",
		ExpiresAt: time.Now().Add(time.Minute),
	})
	require.NoError(t, err)
	actionErr := errors.New("binding failed")

	_, err = ConsumeAuthFlowWithAction(token, AuthFlowMatch{
		Purpose: AuthFlowPurposeTelegramBind, UserId: 42, SessionId: "session-a",
	}, func(tx *gorm.DB, _ *AuthFlow) error {
		if err := ClaimExternalAuthAssertionWithTx(tx, AuthFlowPurposeTelegramAssertion, "assertion-a", time.Now().Add(time.Minute)); err != nil {
			return err
		}
		return actionErr
	})
	assert.ErrorIs(t, err, actionErr)

	flow, err := GetAuthFlow(token, AuthFlowMatch{Purpose: AuthFlowPurposeTelegramBind})
	require.NoError(t, err)
	assert.Nil(t, flow.ConsumedAt)
	require.NoError(t, ClaimExternalAuthAssertion(AuthFlowPurposeTelegramAssertion, "assertion-a", time.Now().Add(time.Minute)))
}

type legacySSOBinding struct {
	Id             int    `gorm:"primaryKey"`
	UserId         int    `gorm:"not null;uniqueIndex:ux_user_provider"`
	ProviderId     int    `gorm:"not null;uniqueIndex:ux_user_provider;uniqueIndex:ux_provider_userid"`
	ProviderUserId string `gorm:"type:varchar(256);not null;uniqueIndex:ux_provider_userid"`
	CreatedAt      time.Time
}

func (legacySSOBinding) TableName() string { return "user_oauth_bindings" }

func TestSSOForwardProviderRejectsRemotePlaintext(t *testing.T) {
	t.Setenv("SSO_FORWARD_ALLOW_HTTP", "")
	provider := &SSOForwardProvider{Name: "Company", Slug: "company", TargetServer: "company", SsoForwardUrl: "https://sso.example.com/login", CheckTokenUrl: "https://sso.example.com/checkToken"}
	require.NoError(t, validateSSOForwardProvider(provider))
	provider.CheckTokenUrl = "http://sso.example.com/checkToken"
	assert.Error(t, validateSSOForwardProvider(provider))
	t.Setenv("SSO_FORWARD_ALLOW_HTTP", "false")
	assert.Error(t, validateSSOForwardProvider(provider))
	provider.CheckTokenUrl = "https://sso.example.com/checkToken"
	provider.SsoForwardUrl = "http://sso.example.com/login"
	assert.Error(t, validateSSOForwardProvider(provider))
	provider.SsoForwardUrl = "http://127.0.0.1:3333/login"
	provider.CheckTokenUrl = "http://127.0.0.1:3333/checkToken"
	assert.NoError(t, validateSSOForwardProvider(provider))
	provider.SsoForwardUrl = "http://sso.internal/login"
	provider.CheckTokenUrl = "http://sso.internal/checkToken"
	assert.Error(t, validateSSOForwardProvider(provider))
	t.Setenv("SSO_FORWARD_ALLOW_HTTP", "true")
	assert.NoError(t, validateSSOForwardProvider(provider))
	provider.CheckTokenUrl = "ftp://sso.internal/checkToken"
	assert.Error(t, validateSSOForwardProvider(provider))
	provider.CheckTokenUrl = "http://user:pass@sso.internal/checkToken"
	assert.Error(t, validateSSOForwardProvider(provider))
}

func openSSOMigrationTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	dialect := os.Getenv("TEST_SSO_MIGRATION_DIALECT")
	if dialect == "" || dialect == "sqlite" {
		db, err := gorm.Open(sqlite.Open(t.TempDir()+"/migration.db"), &gorm.Config{})
		require.NoError(t, err)
		return db
	}
	dsn := os.Getenv("TEST_SSO_MIGRATION_DSN")
	require.NotEmpty(t, dsn)
	name := fmt.Sprintf("newapi_sso_%d", time.Now().UnixNano())
	var adminDialector, testDialector gorm.Dialector
	switch dialect {
	case "mysql":
		config, err := sqlmysql.ParseDSN(dsn)
		require.NoError(t, err)
		host, _, err := net.SplitHostPort(config.Addr)
		require.NoError(t, err)
		require.True(t, net.ParseIP(host).IsLoopback())
		adminDialector = mysql.Open(dsn)
		config.DBName = name
		testDialector = mysql.Open(config.FormatDSN())
	case "postgres":
		parsed, err := url.Parse(dsn)
		require.NoError(t, err)
		require.True(t, net.ParseIP(parsed.Hostname()).IsLoopback())
		adminDialector = postgres.Open(dsn)
		parsed.Path = "/" + name
		testDialector = postgres.Open(parsed.String())
	default:
		t.Fatalf("unsupported SSO migration dialect: %s", dialect)
	}
	admin, err := gorm.Open(adminDialector, &gorm.Config{})
	require.NoError(t, err)
	create := "CREATE DATABASE " + name
	if dialect == "mysql" {
		create += " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
	}
	require.NoError(t, admin.Exec(create).Error)
	db, err := gorm.Open(testDialector, &gorm.Config{})
	require.NoError(t, err)
	t.Cleanup(func() {
		connection, err := db.DB()
		if err == nil {
			_ = connection.Close()
		}
		assert.NoError(t, admin.Exec("DROP DATABASE "+name).Error)
		connection, err = admin.DB()
		if err == nil {
			_ = connection.Close()
		}
	})
	return db
}

func TestSSOForwardFullStartupMigrationTwice(t *testing.T) {
	for _, mode := range []string{"fresh", "upgrade"} {
		t.Run(mode, func(t *testing.T) {
			db := openSSOMigrationTestDatabase(t)
			if mode == "upgrade" {
				require.NoError(t, db.AutoMigrate(&legacySSOBinding{}))
				require.NoError(t, db.Create(&legacySSOBinding{UserId: 1, ProviderId: 3, ProviderUserId: "subject"}).Error)
			}
			previousDB, previousType := DB, common.MainDatabaseType()
			DB = db
			switch db.Dialector.Name() {
			case "mysql":
				common.SetMainDatabaseType(common.DatabaseTypeMySQL)
			case "postgres":
				common.SetMainDatabaseType(common.DatabaseTypePostgreSQL)
			default:
				common.SetMainDatabaseType(common.DatabaseTypeSQLite)
			}
			t.Cleanup(func() {
				DB = previousDB
				common.SetMainDatabaseType(previousType)
			})
			for range 2 {
				require.NoError(t, migrateDB())
			}
			if mode == "upgrade" {
				var saved UserOAuthBinding
				require.NoError(t, db.First(&saved).Error)
				assert.Equal(t, ProviderTypeCustomOAuth, saved.ProviderType)
			}
			assert.True(t, db.Migrator().HasTable(&SSOForwardProvider{}))
			assert.True(t, db.Migrator().HasIndex(&UserOAuthBinding{}, "ux_provider_userid_v2"))
		})
	}
}

func TestSSOForwardBindingMigrationRejectsUnknownProviderType(t *testing.T) {
	db := openSSOMigrationTestDatabase(t)
	require.NoError(t, db.AutoMigrate(&UserOAuthBinding{}))
	require.NoError(t, db.Create(&UserOAuthBinding{
		UserId:         1,
		ProviderType:   "unknown",
		ProviderId:     3,
		ProviderUserId: "subject",
	}).Error)

	err := migrateUserOAuthBindingTypes(db)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown")
}

func TestSSOForwardBindingMigrationPreservesLegacyAndTypedUniqueness(t *testing.T) {
	for _, mode := range []string{"fresh", "upgrade"} {
		t.Run(mode, func(t *testing.T) {
			db := openSSOMigrationTestDatabase(t)
			versionQuery := "SELECT VERSION()"
			if db.Dialector.Name() == "sqlite" {
				versionQuery = "SELECT sqlite_version()"
			}
			var version string
			require.NoError(t, db.Raw(versionQuery).Scan(&version).Error)
			t.Logf("database: %s %s", db.Dialector.Name(), version)
			if mode == "upgrade" {
				require.NoError(t, db.AutoMigrate(&legacySSOBinding{}))
				require.NoError(t, db.Create(&legacySSOBinding{UserId: 1, ProviderId: 3, ProviderUserId: "subject"}).Error)
			}
			for range 2 {
				require.NoError(t, db.AutoMigrate(&UserOAuthBinding{}, &SSOForwardProvider{}))
				require.NoError(t, migrateUserOAuthBindingTypes(db))
			}
			if mode == "upgrade" {
				var saved UserOAuthBinding
				require.NoError(t, db.First(&saved).Error)
				assert.Equal(t, ProviderTypeCustomOAuth, saved.ProviderType)
			}
			assert.False(t, db.Migrator().HasIndex(&UserOAuthBinding{}, "ux_user_provider"))
			assert.False(t, db.Migrator().HasIndex(&UserOAuthBinding{}, "ux_provider_userid"))
			assert.True(t, db.Migrator().HasIndex(&UserOAuthBinding{}, "ux_user_provider_v2"))
			assert.True(t, db.Migrator().HasIndex(&UserOAuthBinding{}, "ux_provider_userid_v2"))
			if mode == "fresh" {
				require.NoError(t, db.Create(&UserOAuthBinding{UserId: 1, ProviderType: ProviderTypeCustomOAuth, ProviderId: 3, ProviderUserId: "subject"}).Error)
			}
			require.NoError(t, db.Create(&UserOAuthBinding{UserId: 1, ProviderType: ProviderTypeSSOForward, ProviderId: 3, ProviderUserId: "subject"}).Error)
			assert.Error(t, db.Create(&UserOAuthBinding{UserId: 1, ProviderType: ProviderTypeSSOForward, ProviderId: 3, ProviderUserId: "other"}).Error)
			assert.Error(t, db.Create(&UserOAuthBinding{UserId: 2, ProviderType: ProviderTypeCustomOAuth, ProviderId: 3, ProviderUserId: "subject"}).Error)
		})
	}
}
