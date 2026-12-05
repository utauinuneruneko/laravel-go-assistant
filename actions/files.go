package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"path"
	"time"

	"app/jobs"
	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
)

type UploadStatus string

const (
	UploadCreated   UploadStatus = "created"
	UploadReplaced  UploadStatus = "replaced"
	UploadUnchanged UploadStatus = "unchanged"
)

type UploadInput struct {
	WorkspaceID int64
	Filename    string
	MimeType    string
	Content     io.Reader
}

type UploadResult struct {
	Status UploadStatus
	File   *models.File
}

type SweepResult struct {
	Scanned int
	Removed int
}

func UploadFile(ctx context.Context, input UploadInput) (*UploadResult, error) {
	if _, err := model.Find[models.Workspace](ctx, input.WorkspaceID); err != nil {
		return nil, err
	}

	blob, err := saveBlob(ctx, input.WorkspaceID, input.Filename, input.Content)
	if err != nil {
		return nil, fmt.Errorf("save blob: %w", err)
	}

	keep := false
	defer func() {
		if !keep {
			deleteBlob(ctx, blob.Path, "cleanup unused upload")
		}
	}()

	existing, err := model.Query[models.File]().
		WhereEq("workspace_id", input.WorkspaceID).
		WhereEq("filename", input.Filename).
		OrderByDesc("id").
		First(ctx)
	if db.IsNotFound(err) {
		mimeType := input.MimeType
		contentHash := blob.Hash
		file := models.File{
			WorkspaceID: input.WorkspaceID,
			Filename:    input.Filename,
			Size:        blob.Size,
			MimeType:    &mimeType,
			Path:        blob.Path,
			ContentHash: &contentHash,
		}
		if err := model.Create(ctx, &file); err != nil {
			return nil, fmt.Errorf("create file: %w", err)
		}

		keep = true
		dispatchIndex(ctx, file.ID)
		return &UploadResult{Status: UploadCreated, File: &file}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find existing file: %w", err)
	}

	if existing.ContentHash != nil && *existing.ContentHash == blob.Hash {
		return &UploadResult{Status: UploadUnchanged, File: &existing}, nil
	}

	oldPath := existing.Path
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Chunk]().WhereEq("file_id", existing.ID).Delete(ctx); err != nil {
			return fmt.Errorf("delete old chunks: %w", err)
		}

		return model.Update(ctx, &existing, db.Values{
			"size":             blob.Size,
			"mime_type":        input.MimeType,
			"path":             blob.Path,
			"content_hash":     blob.Hash,
			"embedding_status": models.EmbeddingStatusPending,
			"chunk_count":      0,
			"embedding_model":  nil,
			"last_embedded_at": nil,
			"embedding_error":  nil,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("replace file: %w", err)
	}

	keep = true
	if oldPath != blob.Path {
		deleteBlob(ctx, oldPath, "delete replaced blob")
	}
	dispatchIndex(ctx, existing.ID)

	return &UploadResult{Status: UploadReplaced, File: &existing}, nil
}

func DeleteFile(ctx context.Context, fileID int64) error {
	file, err := model.Find[models.File](ctx, fileID)
	if err != nil {
		return err
	}

	if err := model.Delete(ctx, &file); err != nil {
		return err
	}

	deleteBlob(ctx, file.Path, "delete file blob")
	return nil
}

func ReindexFile(ctx context.Context, fileID int64) (bool, error) {
	file, err := model.Find[models.File](ctx, fileID)
	if err != nil {
		return false, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Chunk]().WhereEq("file_id", file.ID).Delete(ctx); err != nil {
			return fmt.Errorf("delete old chunks: %w", err)
		}

		return model.Update(ctx, &file, db.Values{
			"embedding_status": models.EmbeddingStatusPending,
			"chunk_count":      0,
			"last_embedded_at": nil,
			"embedding_error":  nil,
		})
	})
	if err != nil {
		return false, fmt.Errorf("reset file for reindex: %w", err)
	}

	return dispatchIndex(ctx, file.ID), nil
}

func SweepOrphans(ctx context.Context, minAge time.Duration) (SweepResult, error) {
	files, err := model.Query[models.File]().Where("path", "!=", "").Get(ctx)
	if err != nil {
		return SweepResult{}, fmt.Errorf("list referenced paths: %w", err)
	}

	referenced := make(map[string]struct{}, len(files))
	for _, file := range files {
		referenced[file.Path] = struct{}{}
	}

	var result SweepResult
	disk := storage.Use("documents")
	cutoff := date.Now(ctx).Add(-minAge)
	for filePath, err := range disk.AllFiles(ctx, "") {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return result, nil
			}
			return result, fmt.Errorf("list blobs: %w", err)
		}
		if err := ctx.Err(); err != nil {
			return result, err
		}

		result.Scanned++
		if _, ok := referenced[filePath]; ok {
			continue
		}

		metadata, err := disk.Stat(ctx, filePath)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return result, fmt.Errorf("stat blob %q: %w", filePath, err)
		}
		if metadata.LastModified.After(cutoff) {
			continue
		}

		if err := disk.Delete(ctx, filePath); err != nil {
			slog.ErrorContext(ctx, "delete orphan blob", "path", filePath, "error", err)
			continue
		}
		result.Removed++
	}

	return result, nil
}

type storedBlob struct {
	Path string
	Size int64
	Hash string
}

func saveBlob(ctx context.Context, workspaceID int64, filename string, content io.Reader) (storedBlob, error) {
	disk := storage.Use("documents")
	blobPath := fmt.Sprintf("%d_%d%s", workspaceID, date.Now(ctx).UnixNano(), path.Ext(filename))
	hasher := sha256.New()

	if err := disk.WriteStream(ctx, blobPath, io.TeeReader(content, hasher)); err != nil {
		deleteBlob(ctx, blobPath, "cleanup partial upload")
		return storedBlob{}, err
	}

	metadata, err := disk.Stat(ctx, blobPath)
	if err != nil {
		deleteBlob(ctx, blobPath, "cleanup unverified upload")
		return storedBlob{}, err
	}

	return storedBlob{
		Path: blobPath,
		Size: metadata.Size,
		Hash: hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func dispatchIndex(ctx context.Context, fileID int64) bool {
	if _, err := queue.Dispatch(ctx, jobs.IndexFile{FileID: fileID}); err != nil {
		slog.ErrorContext(ctx, "dispatch file indexing", "file_id", fileID, "error", err)
		return false
	}

	return true
}

func deleteBlob(ctx context.Context, filePath, operation string) {
	if filePath == "" {
		return
	}

	if err := storage.Use("documents").Delete(context.WithoutCancel(ctx), filePath); err != nil {
		slog.ErrorContext(ctx, operation, "path", filePath, "error", err)
	}
}
