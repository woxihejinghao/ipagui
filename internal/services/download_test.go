package services

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"github.com/milan/ipagui/internal/ipa"
	"github.com/milan/ipagui/internal/store"
)

// 账本里记哪个版本号，决定了本地库那一列可不可读：
//   - 指定历史版本时必须是 Apple 的版本标识，SearchView 的「已下载」交叉引用按它匹配；
//   - 下载最新时没有版本标识，只能是 App Store 返回的显示版本号（8.0.50 这种），
//     否则用户最常走的那条路会在账本里留下一个空版本。
func TestLedgerVersion(t *testing.T) {
	service := NewDownloadService(nil)

	service.mu.Lock()
	service.labels["latest"] = "8.0.50"
	service.mu.Unlock()

	cases := []struct {
		name            string
		taskID          string
		externalVersion string
		expected        string
	}{
		{name: "指定历史版本时记 Apple 的版本标识", taskID: "latest", externalVersion: "857109923", expected: "857109923"},
		{name: "下载最新时记显示版本号", taskID: "latest", externalVersion: "", expected: "8.0.50"},
		{name: "没有记录的任务退回空串而不是 panic", taskID: "unknown", externalVersion: "", expected: ""},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := service.ledgerVersion(testCase.taskID, testCase.externalVersion)
			if got != testCase.expected {
				t.Fatalf("ledgerVersion(%q, %q) = %q, want %q",
					testCase.taskID, testCase.externalVersion, got, testCase.expected)
			}
		})
	}
}

// timeoutError 模拟「网络读超时」这类错误（net.Error 接口的最小实现）。
type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

// 自动重试只对「再试一次有意义」的错误生效：
// 网络抖动值得重试；没登录 / 没许可 / 磁盘满重试一百次也一样，白等 15 秒更糟。
func TestRetryableDownloadError(t *testing.T) {
	cases := []struct {
		name     string
		failure  error
		expected bool
	}{
		{name: "网络错误", failure: &ipa.AppError{Code: ipa.CodeNetwork}, expected: true},
		{name: "临时不可用", failure: &ipa.AppError{Code: ipa.CodeTemporarilyUnavailable}, expected: true},
		{name: "没登录", failure: &ipa.AppError{Code: ipa.CodeNotLoggedIn}, expected: false},
		{name: "没许可", failure: &ipa.AppError{Code: ipa.CodeLicenseRequired}, expected: false},
		{name: "令牌过期", failure: &ipa.AppError{Code: ipa.CodePasswordTokenExpired}, expected: false},
		{name: "会话失效", failure: &ipa.AppError{Code: ipa.CodeSignInRequired}, expected: false},
		{name: "设备校验失败", failure: &ipa.AppError{Code: ipa.CodeDeviceVerificationFailed}, expected: false},
		{name: "许可已存在", failure: &ipa.AppError{Code: ipa.CodeLicenseAlreadyExists}, expected: false},
		{name: "磁盘满", failure: &ipa.AppError{Code: ipa.CodeDiskFull}, expected: false},
		{name: "用户取消", failure: context.Canceled, expected: false},
		{name: "传输断在半路", failure: io.ErrUnexpectedEOF, expected: true},
		{name: "读超时", failure: timeoutError{}, expected: true},
		{name: "没有错误", failure: nil, expected: false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := retryableDownloadError(testCase.failure); got != testCase.expected {
				t.Fatalf("retryableDownloadError(%v) = %v, want %v", testCase.failure, got, testCase.expected)
			}
		})
	}
}

// 账本里停在 running/pending、内存里却没有协程的「孤儿任务」，以前既取消不掉
// （报「不在运行中」）界面上又没有「移除」入口 —— 于是它一直卡着，同一个 App 的
// 下载按钮永远显示「下载中」，再也下不了新版。Cancel 必须能把它收尾。
func TestCancelOrphanTask(t *testing.T) {
	lib, err := store.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatalf("打开账本失败: %v", err)
	}

	defer func() { _ = lib.Close() }()

	runtimeInstance := &Runtime{lib: lib}
	service := NewDownloadService(runtimeInstance)
	ctx := context.Background()

	if _, err := lib.SaveTask(ctx, store.Task{ID: "orphan", State: store.TaskRunning}); err != nil {
		t.Fatalf("写入任务失败: %v", err)
	}

	if err := service.Cancel("orphan"); err != nil {
		t.Fatalf("取消孤儿任务应当成功，实际报错: %v", err)
	}

	task, err := lib.GetTask(ctx, "orphan")
	if err != nil {
		t.Fatalf("读取任务失败: %v", err)
	}

	if task.State != store.TaskCanceled {
		t.Fatalf("孤儿任务状态 = %q, want %q", task.State, store.TaskCanceled)
	}

	// 已经结束的任务不该再被「取消」：那只是误导用户的假动作。
	if _, err := lib.SaveTask(ctx, store.Task{ID: "done", State: store.TaskDone}); err != nil {
		t.Fatalf("写入任务失败: %v", err)
	}

	if err := service.Cancel("done"); err == nil {
		t.Fatal("取消已完成的任务应当报错")
	}
}

// 移除任务后，后台协程还会再写一次状态（SaveTask 是 upsert）。墓碑没挡住的话，
// 记录会「删掉又自己冒出来」，用户看到的就是「移除不了」。
func TestPersistAndEmitSkipsRemovedTask(t *testing.T) {
	service := NewDownloadService(nil)

	service.mu.Lock()
	service.removed["gone"] = struct{}{}
	service.mu.Unlock()

	// 走到 SaveTask 就会因为 runtime 为 nil 而 panic，能回来就说明被墓碑挡掉了。
	service.persistAndEmit(store.Task{ID: "gone", State: store.TaskCanceled}, "已取消")
}
