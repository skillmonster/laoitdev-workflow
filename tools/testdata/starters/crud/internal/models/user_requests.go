package models

import "mime/multipart"

// The request types of backend-crud and backend-file-upload, cut to what the handlers need.

type CreateUserRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
}

type UpdateUserRequest struct {
	ID       int    `json:"id"` // a DTO should not have it; here to prove that the URL wins
	FullName string `json:"full_name" validate:"required,min=2,max=100"`
}

type UserListFilter struct {
	Page     int    `query:"-"`
	PageSize int    `query:"-"`
	Role     string `query:"role" validate:"omitempty,oneof=admin user"`
	Status   string `query:"status" validate:"omitempty,oneof=active inactive"`
	Search   string `query:"search" validate:"omitempty,max=100"`
}

type FileUploadRequest struct {
	File         *multipart.FileHeader `form:"file" validate:"required"`
	DocumentType string                `form:"document_type" validate:"required"`
	Module       string                `form:"module" validate:"omitempty,oneof=shared users"`
	Subfolder    string                `form:"subfolder" validate:"omitempty,max=50"`
	Description  string                `form:"description" validate:"omitempty"`
}

type UploadMetadata struct {
	S3Key    string `json:"s3_key"`
	FileName string `json:"file_name"`
}
