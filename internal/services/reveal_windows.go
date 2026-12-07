//go:build windows

package services

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"syscall"
)

// revealInFileManager 在资源管理器里高亮一个文件。
//
// 为什么不用 Wails 自带的 OpenInBrowserURL：那会在浏览器里打开，而这里的意图是
// 「帮我在资源管理器里定位到这个文件」，两者体验完全不同。
//
// 不能直接用 exec.Command("explorer", "/select,"+path)：explorer 不按标准 argv
// 规则解析命令行，而 Go 遇到带空格的参数会把整个参数加引号，拼出来是
// explorer "/select,C:\My App\x.ipa"。explorer 认不出开头的引号，会静默退回默认
// 目录（「文档」/「此电脑」之类）—— 这就是「点打开位置却跳到别处」的原因。
// 这里自己拼命令行，让引号只包住路径：explorer /select,"C:\My App\x.ipa"。
func revealInFileManager(path string) error {
	if path == "" {
		return errors.New("路径为空")
	}

	// Clean 顺手把可能混进来的 / 统一成 \，也去掉末尾的分隔符。
	path = filepath.Clean(path)

	command := exec.Command("explorer")
	command.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: `explorer /select,"` + path + `"`,
	}

	// 刻意不 Wait：explorer 会很快返回（而且成功也常返回 1），
	// 我们只需要把窗口唤起来，不需要等它退出。
	if err := command.Start(); err != nil {
		return fmt.Errorf("打开文件管理器失败: %w", err)
	}

	return nil
}
