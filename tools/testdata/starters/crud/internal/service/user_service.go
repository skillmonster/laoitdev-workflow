package service

import (
	"context"
	"mime/multipart"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
)

// Stand-ins for the services of backend-crud and backend-file-upload: they answer with what they were given.

type UserService struct{}

func (UserService) Create(_ context.Context, r *models.CreateUserRequest) (*models.User, error) {
	return &models.User{ID: 1, Username: r.Username}, nil
}

func (UserService) GetByID(_ context.Context, id int) (*models.User, error) {
	if id == 404 {
		return nil, apperr.EntityNotFound("user", id)
	}
	return &models.User{ID: id}, nil
}

func (UserService) List(_ context.Context, f models.UserListFilter) ([]models.User, int, error) {
	return []models.User{{ID: f.Page*1000 + f.PageSize, Role: f.Role}}, 1, nil
}

func (UserService) Update(_ context.Context, id int, r *models.UpdateUserRequest) (*models.User, error) {
	return &models.User{ID: id, FullName: r.FullName}, nil
}

func (UserService) Delete(context.Context, int) error { return nil }

type UploadService struct{}

func (UploadService) UploadFile(_ context.Context, f *multipart.FileHeader, module, sub string) (*models.UploadMetadata, error) {
	return &models.UploadMetadata{S3Key: module + "/" + sub, FileName: f.Filename}, nil
}
