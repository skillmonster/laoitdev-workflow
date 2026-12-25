package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"{module}/internal/models"
)

// failing answers every call with a database error.
type failing struct{ UserRepository }

var errDB = errors.New("table users_secret is broken")

func (failing) UsernameTaken(context.Context, string) (bool, error) { return false, errDB }
func (failing) GetByID(context.Context, int) (*models.User, error)  { return nil, errDB }
func (failing) Delete(context.Context, int) error                   { return errDB }
func (failing) GetAll(context.Context, models.UserListFilter) ([]models.User, int, error) {
	return nil, 0, errDB
}

func TestDatabaseErrorNeverReachesTheClient(t *testing.T) {
	s, ctx := NewUserService(failing{}), context.Background()
	_, create := s.Create(ctx, &models.CreateUserRequest{})
	_, get := s.GetByID(ctx, 1)
	_, update := s.Update(ctx, 1, &models.UpdateUserRequest{})
	_, _, list := s.List(ctx, models.UserListFilter{})
	for name, err := range map[string]error{"create": create, "get": get, "update": update, "list": list, "delete": s.Delete(ctx, 1)} {
		if err == nil || errors.Is(err, errDB) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
