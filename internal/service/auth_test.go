package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/ponchik327/WarehouseControl/internal/domain"
	"github.com/ponchik327/WarehouseControl/internal/mocks"
	"github.com/ponchik327/WarehouseControl/internal/service"
)

func TestAuthService_LoginAndParse(t *testing.T) {
	t.Parallel()
	repo := mocks.NewUserRepository(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("pw"), bcrypt.MinCost)
	user := &domain.User{ID: uuid.New(), Username: "alice", Password: string(hash), Role: domain.RoleManager}
	repo.EXPECT().GetByUsername(context.Background(), "alice").Return(user, nil)

	svc := service.NewAuthService(repo, "secret-secret-secret", time.Hour, "test")
	token, got, err := svc.Login(context.Background(), "alice", "pw")
	require.NoError(t, err)
	assert.Equal(t, user.Username, got.Username)

	parsed, err := svc.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, user.ID, parsed.ID)
	assert.Equal(t, domain.RoleManager, parsed.Role)
}

func TestAuthService_LoginInvalid(t *testing.T) {
	t.Parallel()
	repo := mocks.NewUserRepository(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("pw"), bcrypt.MinCost)
	user := &domain.User{ID: uuid.New(), Username: "alice", Password: string(hash), Role: domain.RoleManager}
	repo.EXPECT().GetByUsername(context.Background(), "alice").Return(user, nil)

	svc := service.NewAuthService(repo, "secret-secret-secret", time.Hour, "test")
	_, _, err := svc.Login(context.Background(), "alice", "wrong")
	require.ErrorIs(t, err, domain.ErrInvalidCredential)
}
