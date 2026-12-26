package services

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

func initializeUserPasswordServiceTest(t *testing.T) (*UserService, core.Context) {
	t.Helper()

	oldContainer := datastore.Container
	datastore.Container = &datastore.DataStoreContainer{}
	t.Cleanup(func() { datastore.Container = oldContainer })

	config := &settings.Config{
		DatabaseConfig: &settings.DatabaseConfig{
			DatabaseType:          settings.Sqlite3DbType,
			DatabasePath:          filepath.Join(t.TempDir(), "users.db"),
			MaxIdleConnection:     1,
			MaxOpenConnection:     1,
			ConnectionMaxLifeTime: 60,
		},
	}

	assert.Nil(t, datastore.InitializeDataStore(config))
	assert.Nil(t, datastore.Container.UserStore.SyncStructs(new(models.User)))

	assert.Nil(t, uuid.InitializeUuidGenerator(&settings.Config{UuidGeneratorType: settings.InternalUuidGeneratorType, UuidServerId: 1}))

	return &UserService{
		ServiceUsingDB:     NewServiceUsingDB(datastore.Container),
		ServiceUsingConfig: ServiceUsingConfig{container: settings.NewConfigContainer(config)},
		ServiceUsingUuid:   ServiceUsingUuid{container: uuid.Container},
	}, core.NewNullContext()
}

func insertLegacyUser(t *testing.T, s *UserService, c core.Context, password string) {
	t.Helper()

	// iterations column left at 0 (legacy), as for rows created before the upgrade
	user := &models.User{
		Uid:      1,
		Username: "legacy",
		Email:    "legacy@example.com",
		Nickname: "legacy",
		Salt:     "abcdefghij",
		Password: utils.EncodePassword(password, "abcdefghij"),
	}

	assert.Nil(t, s.UserDB().DoTransaction(c, func(sess datastore.DatabaseSession) error {
		_, err := sess.Insert(user)
		return err
	}))
}

func TestLoginUpgradesLegacyPasswordHash(t *testing.T) {
	s, c := initializeUserPasswordServiceTest(t)
	insertLegacyUser(t, s, c, "correct horse")

	stored, err := s.GetUserByUsername(c, "legacy")
	assert.Nil(t, err)
	assert.Equal(t, int32(0), stored.PasswordHashIterations)
	assert.True(t, s.IsPasswordEqualsUserPassword("correct horse", stored))
	assert.False(t, s.IsPasswordEqualsUserPassword("wrong", stored))

	// wrong password does not upgrade
	_, _, err = s.GetUserByUsernameOrEmailAndPassword(c, "legacy", "wrong")
	assert.Equal(t, errs.ErrUserPasswordWrong, err)
	stored, err = s.GetUserByUsername(c, "legacy")
	assert.Nil(t, err)
	assert.Equal(t, int32(0), stored.PasswordHashIterations)
	assert.Equal(t, utils.EncodePassword("correct horse", "abcdefghij"), stored.Password)

	// first successful login upgrades the stored hash
	user, _, err := s.GetUserByUsernameOrEmailAndPassword(c, "legacy", "correct horse")
	assert.Nil(t, err)
	assert.Equal(t, int32(utils.PasswordHashIterationsTarget), user.PasswordHashIterations)

	stored, err = s.GetUserByUsername(c, "legacy")
	assert.Nil(t, err)
	assert.Equal(t, int32(utils.PasswordHashIterationsTarget), stored.PasswordHashIterations)
	assert.Equal(t, utils.EncodePasswordWithIterations("correct horse", "abcdefghij", utils.PasswordHashIterationsTarget), stored.Password)
	assert.LessOrEqual(t, len(stored.Password), 64)

	// second login verifies against the new hash and leaves it unchanged
	_, _, err = s.GetUserByUsernameOrEmailAndPassword(c, "legacy", "correct horse")
	assert.Nil(t, err)
	again, err := s.GetUserByUsername(c, "legacy")
	assert.Nil(t, err)
	assert.Equal(t, stored.Password, again.Password)

	_, _, err = s.GetUserByUsernameOrEmailAndPassword(c, "legacy", "wrong")
	assert.Equal(t, errs.ErrUserPasswordWrong, err)
}

func TestCreateUserAndChangePasswordUseTargetIterations(t *testing.T) {
	s, c := initializeUserPasswordServiceTest(t)

	assert.Nil(t, s.CreateUser(c, &models.User{
		Username: "fresh",
		Email:    "fresh@example.com",
		Nickname: "fresh",
		Password: "first password",
	}, false))

	stored, err := s.GetUserByUsername(c, "fresh")
	assert.Nil(t, err)
	assert.Equal(t, int32(utils.PasswordHashIterationsTarget), stored.PasswordHashIterations)
	assert.True(t, s.IsPasswordEqualsUserPassword("first password", stored))

	assert.Nil(t, s.UpdateUserPassword(c, &models.User{Uid: stored.Uid, Salt: stored.Salt, Password: "second password"}))

	changed, err := s.GetUserByUsername(c, "fresh")
	assert.Nil(t, err)
	assert.Equal(t, int32(utils.PasswordHashIterationsTarget), changed.PasswordHashIterations)
	assert.True(t, s.IsPasswordEqualsUserPassword("second password", changed))
	assert.False(t, s.IsPasswordEqualsUserPassword("first password", changed))
}

func TestSyncStructsAddsPasswordHashIterationsColumnToExistingTable(t *testing.T) {
	oldContainer := datastore.Container
	datastore.Container = &datastore.DataStoreContainer{}
	t.Cleanup(func() { datastore.Container = oldContainer })

	assert.Nil(t, datastore.InitializeDataStore(&settings.Config{
		DatabaseConfig: &settings.DatabaseConfig{
			DatabaseType:          settings.Sqlite3DbType,
			DatabasePath:          filepath.Join(t.TempDir(), "old.db"),
			MaxIdleConnection:     1,
			MaxOpenConnection:     1,
			ConnectionMaxLifeTime: 60,
		},
	}))

	// build the current schema, then drop the new column to mimic a table created before it existed
	assert.Nil(t, datastore.Container.UserStore.SyncStructs(new(models.User)))
	db, _ := datastore.Container.UserStore.Choose(0).(*datastore.XOrmDatabase).SqlDB()
	_, err := datastore.Container.UserStore.Choose(0).NewSession(core.NewNullContext()).Insert(&models.User{
		Uid: 1, Username: "old", Email: "old@example.com", Nickname: "old", Password: "x", Salt: "abcdefghij", DefaultCurrency: "BRL",
	})
	assert.Nil(t, err)
	_, err = db.Exec(`ALTER TABLE "user" DROP COLUMN password_hash_iterations`)
	assert.Nil(t, err)

	assert.Nil(t, datastore.Container.UserStore.SyncStructs(new(models.User)))

	var iterations int
	assert.Nil(t, db.QueryRow(`SELECT password_hash_iterations FROM "user" WHERE uid = 1`).Scan(&iterations))
	assert.Equal(t, 0, iterations)
}

func TestUpdateUserKeepsPasswordIterationsRight(t *testing.T) {
	s, c := initializeUserPasswordServiceTest(t)
	insertLegacyUser(t, s, c, "correct horse")

	// a password change through the web API moves a legacy user to the target iterations
	_, _, err := s.UpdateUser(c, &models.User{Uid: 1, Salt: "abcdefghij", Password: "new password"}, false, false)
	assert.Nil(t, err)

	changed, err := s.GetUserByUsername(c, "legacy")
	assert.Nil(t, err)
	assert.Equal(t, int32(utils.PasswordHashIterationsTarget), changed.PasswordHashIterations)
	assert.True(t, s.IsPasswordEqualsUserPassword("new password", changed))

	// editing something else leaves the password and its iterations alone
	_, _, err = s.UpdateUser(c, &models.User{Uid: 1, Nickname: "renamed"}, false, false)
	assert.Nil(t, err)

	renamed, err := s.GetUserByUsername(c, "legacy")
	assert.Nil(t, err)
	assert.Equal(t, "renamed", renamed.Nickname)
	assert.Equal(t, changed.Password, renamed.Password)
	assert.Equal(t, int32(utils.PasswordHashIterationsTarget), renamed.PasswordHashIterations)
}
