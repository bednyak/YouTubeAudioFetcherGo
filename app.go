package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	wailsRuntime.EventsEmit(ctx, "backendReady")
}

func (a *App) ChooseFolder() (string, error) {
	folder, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select output folder",
	})
	if err != nil {
		return "", err
	}
	return folder, nil
}

func ytDlpPath() string {
	if runtime.GOOS == "windows" {
		if exePath, err := os.Executable(); err == nil {
			exeDir := filepath.Dir(exePath)
			return filepath.Join(exeDir, "yt-dlp.exe")
		}
		// fallback
		return "yt-dlp.exe"
	}

	// Linux/macOS — очікуємо yt-dlp в PATH
	return "yt-dlp"
}

func (a *App) FetchAudioFromVideo(url string, output string) (string, error) {
	outTemplate := filepath.Join(output, "%(title)s.%(ext)s")

	cmd := exec.Command(
		ytDlpPath(),
		"-x",
		"--audio-format", "mp3",
		"--audio-quality", "320K",
		"-o", outTemplate,
		url,
	)

	stdoutStderr, err := cmd.CombinedOutput()
	return string(stdoutStderr), err
}

func (a *App) Quit() {
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}
