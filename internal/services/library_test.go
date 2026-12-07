package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/milan/ipagui/internal/ipa"
	"github.com/milan/ipagui/internal/store"
)

// 文件已经不在磁盘上的账本记录：不展示，并顺手删掉。
// 权限等其它 Stat 错误必须保留，免得网络盘暂时不可用就误删记录。
func TestLibraryListDropsMissingFiles(t *testing.T) {
	lib, err := store.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatalf("打开账本失败: %v", err)
	}

	defer func() { _ = lib.Close() }()

	service := NewLibraryService(&Runtime{lib: lib, deps: &ipa.Deps{}, svc: &ipa.Services{}})
	ctx := context.Background()

	dir := t.TempDir()
	present := filepath.Join(dir, "present.ipa")
	if err := os.WriteFile(present, []byte("ipa"), 0o600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}

	keep, err := lib.UpsertEntry(ctx, store.Entry{BundleID: "com.example.keep", Name: "Keep", Path: present})
	if err != nil {
		t.Fatalf("写入账本失败: %v", err)
	}

	gone, err := lib.UpsertEntry(ctx, store.Entry{
		BundleID: "com.example.gone",
		Name:     "Gone",
		Path:     filepath.Join(dir, "missing.ipa"),
	})
	if err != nil {
		t.Fatalf("写入账本失败: %v", err)
	}

	entries, err := service.List(store.EntryFilter{})
	if err != nil {
		t.Fatalf("列出账本失败: %v", err)
	}

	if len(entries) != 1 || entries[0].ID != keep.ID {
		t.Fatalf("只剩文件还在的记录，实际: %+v", entries)
	}

	if !entries[0].Exists {
		t.Fatal("文件还在时 Exists 应为 true")
	}

	// 丢失的记录应当已经从账本里删掉，而不是仅仅从结果里过滤掉。
	if _, err := lib.GetEntry(ctx, gone.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("丢失的记录应已删除，实际 GetEntry 返回: %v", err)
	}
}
