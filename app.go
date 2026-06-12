package main
import "syscall"
import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx       context.Context
	depsReady bool
}

func NewApp() *App {
	return &App{}
}

// ---------- STARTUP ----------

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	go a.prepareDependencies()
}

// ---------- PATHS (PORTABLE) ----------

func baseBinDir() string {
	// DEV MODE
	if cwd, err := os.Getwd(); err == nil {
		dev := filepath.Join(cwd, "build", "bin")
		if _, err := os.Stat(dev); err == nil {
			return dev
		}
	}

	// PROD MODE
	exe, _ := os.Executable()
	return filepath.Dir(exe)
}

func ytDlpPath() string {
	return filepath.Join(baseBinDir(), "yt-dlp.exe")
}

func ffmpegPath() string {
	return filepath.Join(baseBinDir(), "ffmpeg.exe")
}

// ---------- DEPENDENCIES ----------

func (a *App) prepareDependencies() {
	a.emitStatus("Checking dependencies...")

	os.MkdirAll(baseBinDir(), os.ModePerm)

	// yt-dlp
	if !fileExists(ytDlpPath()) {
		a.emitStatus("Downloading yt-dlp...")
		err := downloadFileWithProgress(a.ctx,
			"https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe",
			ytDlpPath(),
		)
		if err != nil {
			a.emitError(err)
			return
		}
	} else {
		updateYtDlp()
	}

	// ffmpeg
	if !fileExists(ffmpegPath()) {
		a.emitStatus("Downloading ffmpeg...")
		err := a.downloadAndExtractFFmpeg()
		if err != nil {
			a.emitError(err)
			return
		}
	} else {
		fmt.Println("ffmpeg exists → using local")
	}

	a.depsReady = true
	a.emitDone()
}

// ---------- DOWNLOAD ----------

func downloadFileWithProgress(ctx context.Context, url, target string) error {
	os.Remove(target)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	ct := resp.Header.Get("Content-Type")
	if !strings.Contains(ct, "zip") && !strings.Contains(ct, "octet-stream") {
		return fmt.Errorf("invalid response type: %s", ct)
	}

	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()

	total := resp.ContentLength
	var downloaded int64

	buf := make([]byte, 32*1024)

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			out.Write(buf[:n])
			downloaded += int64(n)

			if total > 0 {
				p := int(float64(downloaded) / float64(total) * 100)
				wailsRuntime.EventsEmit(ctx, "download:progress", p)
			}
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			os.Remove(target)
			return err
		}
	}

	return nil
}

// ---------- YT-DLP ----------

func updateYtDlp() {
	cmd := exec.Command(ytDlpPath(), "-U")
	cmd.CombinedOutput()
}

// ---------- FFMPEG ----------

func ffmpegDownloadURL() (string, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/BtbN/FFmpeg-Builds/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "YouTubeAudioFetcherGo")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch ffmpeg release info: status %d", resp.StatusCode)
	}

	var release struct {
		Assets []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", err
	}

	for _, asset := range release.Assets {
		name := asset.Name
		if strings.HasSuffix(name, "-win64-gpl.zip") && !strings.Contains(name, "shared") {
			return asset.BrowserDownloadURL, nil
		}
	}

	return "", fmt.Errorf("no suitable ffmpeg win64 build found in latest release")
}

func (a *App) downloadAndExtractFFmpeg() error {
	url, err := ffmpegDownloadURL()
	if err != nil {
		return err
	}

	tmpZip := filepath.Join(os.TempDir(), "ffmpeg.zip")
	os.Remove(tmpZip)

	if err := downloadFileWithProgress(a.ctx, url, tmpZip); err != nil {
		return err
	}

	a.emitStatus("Extracting ffmpeg...")

	err = unzipFFmpeg(tmpZip)
	if err != nil {
		os.Remove(tmpZip)
		return err
	}

	os.Remove(tmpZip)
	return nil
}

func unzipFFmpeg(zipPath string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	target := ffmpegPath()

	for _, f := range r.File {
		if filepath.Base(f.Name) == "ffmpeg.exe" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()

			out, err := os.Create(target)
			if err != nil {
				return err
			}
			defer out.Close()

			_, err = io.Copy(out, rc)
			return err
		}
	}

	return fmt.Errorf("ffmpeg.exe not found in archive")
}

// ---------- MAIN FEATURE ----------

func (a *App) FetchAudioFromVideo(url string, output string) (string, error) {

	if !a.depsReady {
		return "", fmt.Errorf("Dependencies still downloading")
	}

	outTemplate := filepath.Join(output, "%(title)s.%(ext)s")

	cmd := exec.Command(
	ytDlpPath(),
	"-x",
	"--audio-format", "mp3",
	"--audio-quality", "320K",
	"--ffmpeg-location", baseBinDir(),
	"--extractor-args", "youtube:player_client=android",
	"-o", outTemplate,
	url,
)

    // 🔥 HIDE CONSOLE WINDOW (IMPORTANT)
    cmd.SysProcAttr = &syscall.SysProcAttr{
        HideWindow: true,
    }

	out, err := cmd.CombinedOutput()

	if err != nil {
		return string(out), fmt.Errorf(string(out))
	}

	return string(out), nil
}

// ---------- HELPERS ----------

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func (a *App) emitStatus(msg string) {
	wailsRuntime.EventsEmit(a.ctx, "download:status", msg)
}

func (a *App) emitDone() {
	wailsRuntime.EventsEmit(a.ctx, "download:done")
}

func (a *App) emitError(err error) {
	wailsRuntime.EventsEmit(a.ctx, "download:error", err.Error())
}

// ---------- UI ----------

func (a *App) ChooseFolder() (string, error) {
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select output folder",
	})
}

func (a *App) Quit() {
	wailsRuntime.Quit(a.ctx)
}