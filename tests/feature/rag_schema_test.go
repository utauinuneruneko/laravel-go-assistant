package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestRAGTablesApplyDefaults(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	workspaceID, err := db.Table("workspaces").InsertGetID(ctx, db.Values{
		"name": "Documentation",
	})
	if err != nil {
		t.Fatal(err)
	}

	fileID, err := db.Table("files").InsertGetID(ctx, db.Values{
		"workspace_id": workspaceID,
		"filename":     "guide.txt",
		"size":         128,
		"path":         "uploads/guide.txt",
	})
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("files", db.Values{
		"id":                fileID,
		"chunk_count":       0,
		"embedding_status":  0,
		"embedding_version": 0,
	})

	count, err := db.Table("files").
		WhereEq("id", fileID).
		WhereNotNull("created_at").
		WhereNotNull("updated_at").
		Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected file timestamps to use database defaults, matched %d rows", count)
	}
}

func TestChunksHaveUniqueIndexWithinFile(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	workspaceID, err := db.Table("workspaces").InsertGetID(ctx, db.Values{"name": "Documentation"})
	if err != nil {
		t.Fatal(err)
	}
	fileID, err := db.Table("files").InsertGetID(ctx, db.Values{
		"workspace_id": workspaceID,
		"filename":     "guide.txt",
		"size":         128,
		"path":         "uploads/guide.txt",
	})
	if err != nil {
		t.Fatal(err)
	}

	chunk := db.Values{
		"file_id":      fileID,
		"workspace_id": workspaceID,
		"chunk_index":  0,
		"content":      "First chunk",
		"char_count":   11,
	}
	if err := db.Table("chunks").Insert(ctx, chunk); err != nil {
		t.Fatal(err)
	}

	err = db.Table("chunks").Insert(ctx, db.Values{
		"file_id":      fileID,
		"workspace_id": workspaceID,
		"chunk_index":  0,
		"content":      "Duplicate chunk",
		"char_count":   15,
	})
	if err == nil {
		t.Fatal("expected duplicate file_id and chunk_index to violate the unique index")
	}
}

func TestDeletingWorkspaceCascadesFilesAndChunks(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	workspaceID, err := db.Table("workspaces").InsertGetID(ctx, db.Values{"name": "Documentation"})
	if err != nil {
		t.Fatal(err)
	}
	fileID, err := db.Table("files").InsertGetID(ctx, db.Values{
		"workspace_id": workspaceID,
		"filename":     "guide.txt",
		"size":         128,
		"path":         "uploads/guide.txt",
	})
	if err != nil {
		t.Fatal(err)
	}
	chunkID, err := db.Table("chunks").InsertGetID(ctx, db.Values{
		"file_id":      fileID,
		"workspace_id": workspaceID,
		"chunk_index":  0,
		"content":      "First chunk",
		"char_count":   11,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Table("workspaces").WhereEq("id", workspaceID).Delete(ctx); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("files", db.Values{"id": fileID})
	client.AssertDatabaseMissing("chunks", db.Values{"id": chunkID})
}
