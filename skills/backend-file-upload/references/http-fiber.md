# Upload handler on Fiber v3

The rest (constants, models, service, S3 client) is in `examples.md` and is the same on every framework. On Fiber v2 apply the table of `backend-standard` `references/fiber-v2.md`.

The handler binds the multipart form to the DTO and validates it (tag-driven, 422). It never puts `err.Error()` in a response, and on a service error it calls `utils.HandleError` once without logging again.

```go
// internal/handlers/upload_handler.go
package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"{module}/internal/models"
	"{module}/internal/service"
	"{module}/internal/utils"
)

type UploadHandler struct {
	service  *service.UploadService
	validate *validator.Validate
}

func NewUploadHandler(svc *service.UploadService, validate *validator.Validate) *UploadHandler {
	return &UploadHandler{service: svc, validate: validate}
}

// @Summary Upload temporary file
// @Description Upload a file to S3 for later use in entity creation
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "File to upload"
// @Param document_type formData string true "Document type"
// @Param module formData string false "Module name" default(shared)
// @Param subfolder formData string false "Subfolder within module" default(temp)
// @Param description formData string false "Description"
// @Success 200 {object} map[string]interface{}
// @Failure 422 {object} utils.ErrorResponse
// @Router /api/v1/upload/temp [post]
func (h *UploadHandler) UploadTemporaryFile(c fiber.Ctx) error {
	// FormFile returns an error when the part is absent; leave File nil and let the
	// `required` tag report it as a field error (422) — one consistent validation path.
	file, _ := c.FormFile("file")

	req := &models.FileUploadRequest{
		File:         file,
		DocumentType: c.FormValue("document_type"),
		Module:       c.FormValue("module"),
		Subfolder:    c.FormValue("subfolder"),
		Description:  c.FormValue("description"),
	}

	if err := utils.ValidateRequest(h.validate, req); err != nil {
		return utils.HandleError(c, err) // 422; the request line logs it
	}

	// Defaults applied after validation (both fields are omitempty).
	if req.Module == "" {
		req.Module = "shared"
	}
	if req.Subfolder == "" {
		req.Subfolder = "temp"
	}

	metadata, err := h.service.UploadFile(c.Context(), req.File, req.Module, req.Subfolder)
	if err != nil {
		return utils.HandleError(c, err) // service already logged; maps typed error → status
	}

	utils.Logger(c.Context()).Info("temporary file uploaded",
		zap.String("event", "file.upload"),
		zap.String("filename", metadata.FileName),
		zap.String("s3_key", metadata.S3Key))

	return utils.FlatSuccessObject(c, "File uploaded successfully", "data", metadata)
}

// Register mounts the route on the protected group.
func (h *UploadHandler) Register(r fiber.Router) {
	r.Post("/upload/temp", h.UploadTemporaryFile)
}
```

## Body limit

The starter refuses a request body above `HTTP_BODY_LIMIT_MB` (4 by default) with a 413 before any handler runs, so a 10 MB file never reaches the size check. Raise the default in `internal/config/config.go` to 11 (10 MB plus the multipart overhead); the limit applies to the whole app. An older project without that setting passes `BodyLimit: 11 << 20` in `fiber.Config`: Fiber's own default is 4 MB.
