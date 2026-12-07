//go:build !windows

package services

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
)

// revealInFileManager 在系统文件管理器里高亮一个文件。
//
// 为什么不用 Wails 自带的 OpenInBrowserURL：那会在浏览器里打开，而这里的意图是
// 「帮我在访达里定位到这个文件」，两者体验完全不同。
func revealInFileManager(path string) error {
	if path == "" {
		return errors.New("路径为空")
	}

	var command *exec.Cmd

	if runtime.GOOS == "darwin" {
		command = exec.Command("open", "-R", path)
	} else {
		command = exec.Command("xdg-open", filepath.Dir(path))
	}

	// 刻意不 Wait：这些命令有的会立刻返回、有的会一直挂着，
	// 我们只需要把窗口唤起来，不需要等它退出。
	if err := command.Start(); err != nil {
		return fmt.Errorf("打开文件管理器失败: %w", err)
	}

	return nil
}
