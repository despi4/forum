package usersvc

import (
	"context"
	"net/mail"
	"regexp"
	"strings"

	domain "01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/user"
	"01.tomorrow-school.ai/git/amadiuly/forum/internal/service"
	"github.com/google/uuid"
)

// проверка на сходимость с interface
var _ domain.UserService = (*UserService)(nil)

var usernameRegex = regexp.MustCompile(`^[a-z0-9_-]{3,35}$`)

type UserService struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetMe(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) UpdateMe(ctx context.Context, id uuid.UUID, updatedUser domain.UserUpdate) error {
	if updatedUser.Username != nil {
		trimmed := strings.ToLower(strings.TrimSpace(*updatedUser.Username))
		if !usernameRegex.MatchString(trimmed) {
			return domain.ErrInvalidArgument
		}

		updatedUser.Username = service.Ptr(trimmed)
	}

	if updatedUser.Email != nil {
		trimmed := strings.TrimSpace(strings.ToLower(*updatedUser.Email))
		if trimmed == "" {
			return domain.ErrInvalidArgument
		}

		address, err := mail.ParseAddress(trimmed)
		if err != nil || address.Address != trimmed || len(trimmed) < 6 || len(trimmed) > 50 {
			return domain.ErrInvalidArgument
		}

		updatedUser.Email = service.Ptr(trimmed)
	}

	if updatedUser.Role != nil || updatedUser.PasswordHash != nil {
		return domain.ErrInvalidArgument
	}

	if updatedUser.Visibility != nil && *updatedUser.Visibility != domain.VisibilityPublic && *updatedUser.Visibility != domain.VisibilityPrivate {
		return domain.ErrInvalidArgument
	}
	if updatedUser.Username == nil && updatedUser.Email == nil && updatedUser.Visibility == nil {
		return domain.ErrInvalidArgument
	}
	return s.repo.Update(ctx, updatedUser, id)
}

func (s *UserService) DeleteUser(ctx context.Context, actor, target uuid.UUID) error {
	if actor != target {
		if err := s.requireAdmin(ctx, actor); err != nil {
			return err
		}
	}

	return s.repo.Delete(ctx, target)
}

func (s *UserService) ListUsers(ctx context.Context, params domain.UserFilter) ([]domain.User, error) {
	if params.Search != nil {
		trimmed := strings.TrimSpace(*params.Search)
		if trimmed == "" {
			params.Search = nil
		} else {
			params.Search = service.Ptr(trimmed)
		}
	}

	if params.Role == nil {
		params.Role = service.Ptr(domain.RoleUser)
	}

	if params.Limit <= 0 {
		params.Limit = 10
	}

	if params.Limit > 100 {
		params.Limit = 100
	}

	if params.Offset < 0 {
		params.Offset = 0
	}

	return s.repo.List(ctx, params)
}

func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) ChangeRole(ctx context.Context, actor, target uuid.UUID, role domain.Role) error {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return err
	}

	userWithNewRole := domain.UserUpdate{Role: &role}

	return s.repo.Update(ctx, userWithNewRole, target)
}

func (s *UserService) requireAdmin(ctx context.Context, actor uuid.UUID) error {
	actorUser, err := s.repo.GetByID(ctx, actor)
	if err != nil {
		return err
	}

	if actorUser.Role != domain.RoleAdmin {
		return domain.ErrForbidden
	}

	return nil
}
