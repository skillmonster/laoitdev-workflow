# File Upload — Code Examples

Complete, copy-adaptable code for file upload/delete with S3 (or an S3-compatible bucket like
MinIO). Error handling, status codes, and logging follow **backend-error-validation** and
**backend-logging** — validation is 422, content-rule failures are 400, infrastructure failures are
500, and the raw error is never returned to the client.

**Contents**
- Constants: size limits, allowed types
- Models: attachment DTOs
- Handler: multipart parsing, validation, response
- Service: store, record, delete
- S3 Client: client setup, put, presign
- Route Registration: routes and middleware
- Why these choices: reasons behind the examples

## Constants

```go
var allowedExtensions = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

const maxFileSize = 10 * 1024 * 1024 // 10MB
```

## Models

```go
type FileUploadRequest struct {
	File         *multipart.FileHeader `form:"file" validate:"required"`
	DocumentType string                `form:"document_type" validate:"required"`
	// Module scopes the S3 folder — replace this set with your app's own modules.
	Module      string `form:"module" validate:"omitempty,oneof=shared users products orders"`
	Subfolder   string `form:"subfolder" validate:"omitempty,max=50"`
	Description string `form:"description" validate:"omitempty"`
}

type UploadMetadata struct {
	S3Key       string `json:"s3_key"`
	FileURL     string `json:"file_url"`
	FileName    string `json:"file_name"`
	FileType    string `json:"file_type"`
	FileSize    int64  `json:"file_size"`
	Module      string `json:"module,omitempty"`
	Subfolder   string `json:"subfolder,omitempty"`
	ContentType string `json:"content_type,omitempty"`
}

type UploadOptions struct {
	Module      string
	Subfolder   string
	ContentType string
}
```

## Handler

The handler binds the multipart form to the DTO and validates it (tag-driven → 422). It never puts
`err.Error()` in a response, and on a service error it calls `utils.HandleError` once without
re-logging — the service already logged with full detail.

```go
type UploadHandler struct {
	service  *service.UploadService
	validate *validator.Validate
	logger   *zap.Logger
}

func NewUploadHandler(svc *service.UploadService, validate *validator.Validate, logger *zap.Logger) *UploadHandler {
	return &UploadHandler{service: svc, validate: validate, logger: logger}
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
func (h *UploadHandler) UploadTemporaryFile(c *fiber.Ctx) error {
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
		// Expected client mistake — Warn (not Error) so you can see which field failed.
		h.logger.Warn("request validation failed",
			zap.String("operation", "UploadTemporaryFile"),
			utils.ErrField(err))
		return utils.HandleError(c, err)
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

	h.logger.Info("temporary file uploaded",
		zap.String("filename", metadata.FileName),
		zap.String("s3_key", metadata.S3Key))

	return utils.FlatSuccessObject(c, "File uploaded successfully", "data", metadata)
}
```

## Service

The service owns the security boundary: it enforces content rules, opens the file, calls the S3
client, and translates every failure into a **typed, user-safe error** — logging the raw detail
server-side. Size/type violations are `BusinessError` (400); infrastructure failures are
`InternalError` (500). No `%w`-wrapped error ever leaves this layer toward the client.

```go
type UploadService struct {
	s3Client *external.S3Client
	logger   *zap.Logger
}

func NewUploadService(s3Client *external.S3Client, logger *zap.Logger) *UploadService {
	return &UploadService{s3Client: s3Client, logger: logger}
}

func (s *UploadService) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader, module, subfolder string) (*models.UploadMetadata, error) {
	if err := s.validateFile(fileHeader); err != nil {
		return nil, err // already a typed BusinessError (400)
	}

	file, err := fileHeader.Open()
	if err != nil {
		s.logger.Error("failed to open uploaded file",
			utils.ErrField(err),
			zap.String("filename", fileHeader.Filename))
		return nil, errors.NewInternalError("failed to process file") // 500, no raw detail
	}
	defer file.Close()

	ext := filepath.Ext(fileHeader.Filename)
	contentType := detectContentType(ext)

	options := external.UploadOptions{
		Module:      module,
		Subfolder:   subfolder,
		ContentType: contentType,
	}

	s3Key, fileURL, err := s.s3Client.UploadFile(ctx, file, fileHeader.Filename, options)
	if err != nil {
		// The S3 client returns a wrapped error with bucket/region/key — log it here,
		// return a generic one so none of that reaches the client.
		s.logger.Error("failed to upload file to s3",
			utils.ErrField(err),
			zap.String("filename", fileHeader.Filename))
		return nil, errors.NewInternalError("failed to upload file") // 500
	}

	metadata := &models.UploadMetadata{
		S3Key:       s3Key,
		FileURL:     fileURL,
		FileName:    fileHeader.Filename,
		FileType:    ext,
		FileSize:    fileHeader.Size,
		Module:      module,
		Subfolder:   subfolder,
		ContentType: contentType,
	}

	return metadata, nil
}

func (s *UploadService) DeleteFile(ctx context.Context, s3Key string) error {
	if s3Key == "" {
		return errors.NewBusinessError("S3_KEY_REQUIRED", "S3 key is required", "") // 400
	}

	if err := s.s3Client.DeleteFile(ctx, s3Key); err != nil {
		s.logger.Error("failed to delete file from s3", utils.ErrField(err), zap.String("s3_key", s3Key))
		return errors.NewInternalError("failed to delete file") // 500
	}
	return nil
}

// Content rules that can't be expressed as struct tags → typed BusinessError (400).
func (s *UploadService) validateFile(fileHeader *multipart.FileHeader) error {
	if fileHeader.Size > maxFileSize {
		return errors.NewBusinessError(
			"FILE_TOO_LARGE",
			"File exceeds the 10MB maximum",
			fmt.Sprintf("size: %d bytes", fileHeader.Size))
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !allowedExtensions[ext] {
		return errors.NewBusinessError(
			"FILE_TYPE_NOT_ALLOWED",
			"File type not allowed (PDF, DOC, DOCX, XLS, XLSX, PNG, JPG)",
			fmt.Sprintf("ext: %s", ext))
	}
	return nil
}

func detectContentType(ext string) string {
	contentTypes := map[string]string{
		".pdf":  "application/pdf",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
	}

	if contentType, ok := contentTypes[strings.ToLower(ext)]; ok {
		return contentType
	}
	return "application/octet-stream"
}
```

## S3 Client

The S3 client sits where a repository would — I/O only. Following **backend-logging**, it does not
log per-operation failures; it returns a wrapped error and lets the service classify and log once.
The one exception is the startup Info log in the constructor (analogous to `database.Connect`).

```go
type S3Client struct {
	client  *s3.Client
	bucket  string
	baseURL string
}

func NewS3Client(cfg *config.Config, logger *zap.Logger) (*S3Client, error) {
	if cfg.S3AccessKey == "" || cfg.S3SecretKey == "" {
		return nil, fmt.Errorf("s3 credentials not configured")
	}

	awsCfg := aws.Config{
		Region:      cfg.S3Region,
		Credentials: credentials.NewStaticCredentialsProvider(cfg.S3AccessKey, cfg.S3SecretKey, ""),
	}
	if cfg.S3Endpoint != "" {
		awsCfg.BaseEndpoint = aws.String(cfg.S3Endpoint)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	// Startup log only — never log the access/secret keys.
	logger.Info("s3 client initialized",
		zap.String("bucket", cfg.S3Bucket),
		zap.String("region", cfg.S3Region))

	return &S3Client{
		client:  client,
		bucket:  cfg.S3Bucket,
		baseURL: cfg.S3BaseURL,
	}, nil
}

func (s *S3Client) UploadFile(ctx context.Context, file io.Reader, originalFilename string, options UploadOptions) (string, string, error) {
	fileUUID := uuid.New().String()
	ext := filepath.Ext(originalFilename)

	// UUID prefix so two users' "report.pdf" can't overwrite each other.
	key := fmt.Sprintf("assets/%s/%s/%s_%s",
		options.Module, options.Subfolder, fileUUID, originalFilename)

	contentType := options.ContentType
	if contentType == "" {
		contentType = detectContentType(ext)
	}

	input := &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
		// public-read makes the object world-readable. Only set this for genuinely public
		// assets; for private files, drop the ACL and hand out presigned URLs instead.
		ACL: types.ObjectCannedACLPublicRead,
	}

	if _, err := s.client.PutObject(ctx, input); err != nil {
		return "", "", fmt.Errorf("put object %q in %q: %w", key, s.bucket, err) // service logs + translates
	}

	fileURL := fmt.Sprintf("%s/%s", strings.TrimRight(s.baseURL, "/"), key)
	return key, fileURL, nil
}

func (s *S3Client) DeleteFile(ctx context.Context, key string) error {
	input := &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}

	if _, err := s.client.DeleteObject(ctx, input); err != nil {
		return fmt.Errorf("delete object %q in %q: %w", key, s.bucket, err) // service logs + translates
	}
	return nil
}
```

## Route Registration

```go
// In routes.go — mount under the protected API group.
func RegisterUploadRoutes(app *fiber.App, h *handlers.UploadHandler) {
	upload := app.Group("/api/v1/upload", middleware.Auth(nil))
	upload.Post("/temp", h.UploadTemporaryFile)
}
```

## Why these choices

- **422 vs 400 vs 500** — tag validation (missing file/document_type, bad module) is a request-shape
  problem → 422 with field errors; size/type is a content-rule violation → 400 `BusinessError`; a
  failed open or S3 call is infrastructure → 500 `InternalError`. Same mapping as every other
  endpoint (backend-error-validation), so clients handle uploads no differently.
- **No raw error to the client** — S3 errors name your bucket, region, and key layout. They're
  logged server-side at `Error` and replaced with a generic typed error before returning.
- **Log once** — the S3 client returns errors; the service logs them. That's the same
  repository-doesn't-log rule from backend-logging, so an upload failure produces one log line.
