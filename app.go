package main

import (
	"context"
	"encoding/base64"
	"os"
	"os/exec"
	"runtime"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App は Wails のライフサイクルとクリップボード / ファイル保存 / URL オープンを担う。
type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// CopyToClipboard はテキストを OS のクリップボードへコピーする。
func (a *App) CopyToClipboard(text string) error {
	return wailsruntime.ClipboardSetText(a.ctx, text)
}

// SaveMarkdown はマークダウンをファイルとして保存する（保存ダイアログ）。
// 戻り値は保存先パス（キャンセル時は空文字）。
func (a *App) SaveMarkdown(content string) (string, error) {
	return a.saveText(content, "gitgraph.md", "Markdown (*.md)", "*.md")
}

// SaveSVG は SVG をファイルとして保存する（保存ダイアログ）。
func (a *App) SaveSVG(content string) (string, error) {
	return a.saveText(content, "gitgraph.svg", "SVG (*.svg)", "*.svg")
}

// SavePNG は Base64 エンコードされた PNG をファイルとして保存する（保存ダイアログ）。
// dataB64 は data: プレフィックスを含まない生の Base64 文字列。
func (a *App) SavePNG(dataB64 string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(dataB64)
	if err != nil {
		return "", err
	}
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "PNG を保存",
		DefaultFilename: "gitgraph.png",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "PNG (*.png)", Pattern: "*.png"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // キャンセル
	}
	if err := os.WriteFile(path, raw, 0644); err != nil {
		return "", err
	}
	return path, nil
}

// saveText は保存ダイアログを表示し、テキストをファイルへ書き出す共通処理。
func (a *App) saveText(content, defaultName, filterName, pattern string) (string, error) {
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "ファイルを保存",
		DefaultFilename: defaultName,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: filterName, Pattern: pattern},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // キャンセル
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", err
	}
	return path, nil
}

// OpenURL は OS 既定のブラウザで URL を開く。
func (a *App) OpenURL(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		return os.ErrInvalid
	}
	return cmd.Run()
}
