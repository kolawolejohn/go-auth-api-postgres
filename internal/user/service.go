package user

import "context"

type Service struct {
	repo *Repo
}

type PaginatedUsers struct {
	Users []PublicUser `json:"users"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
	Total int64        `json:"total"`
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (service *Service) Me(ctx context.Context, userID string) (PublicUser, error) {
	u, err := service.repo.FindByID(ctx, userID)
	if err != nil {
		return PublicUser{}, err
	}

	return ToPublic(u), nil
}

func (service *Service) ListUsers(ctx context.Context, page int, limit int) (PaginatedUsers, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	users, total, err := service.repo.List(ctx, int64(page), int64(limit))
	if err != nil {
		return PaginatedUsers{}, err
	}

	public := make([]PublicUser, 0, len(users))
	for _, u := range users {
		public = append(public, ToPublic(u))
	}

	return PaginatedUsers{
		Users: public,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

func (service *Service) UpdateUser(ctx context.Context, id string, input UserUpdateInput) (PublicUser, error) {
	u, err := service.repo.Update(ctx, id, input)
	if err != nil {
		return PublicUser{}, err
	}

	return ToPublic(u), nil
}

func (service *Service) DeleteUser(ctx context.Context, id string) error {
	return service.repo.Delete(ctx, id)
}

func (service *Service) UpdateSelf(ctx context.Context, userID string, input SelfUpdateInput) (PublicUser, error) {
	update := UserUpdateInput{
		Name: input.Name,
		Role: nil,
	}

	u, err := service.repo.Update(ctx, userID, update)
	if err != nil {
		return PublicUser{}, err
	}

	return ToPublic(u), nil
}

