package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const releaseAPIURL = "https://api.github.com/repos/HappyNewYear1995/ai-workspace/releases/latest"

const updateUsage = `用法: aiw update [--check] [--force]
  读取 GitHub Release 最新发布，下载当前平台发布包，校验版本后替换 aiw 二进制。
  --check   仅检查是否有新版本，不下载
  --force   同版本或当前版本更高时仍强制安装最新发布版
更新二进制后，用 aiw install <工作区或仓库> --update --hooks 更新工作区结构模板。`

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
}

type releaseInfo struct {
	TagName string         `json:"tag_name"`
	Name    string         `json:"name"`
	HTMLURL string         `json:"html_url"`
	Assets  []releaseAsset `json:"assets"`
}

func runUpdateCmd(args []string) error {
	var check, force bool
	for _, a := range args {
		switch a {
		case "--check":
			check = true
		case "--force":
			force = true
		case "-h", "--help":
			fmt.Println(updateUsage)
			return nil
		default:
			return fmt.Errorf("未知参数: %s（用法: aiw update [--check] [--force]）", a)
		}
	}
	return runUpdate(check, force)
}

func runUpdate(check, force bool) error {
	rel, err := fetchLatestRelease()
	if err != nil {
		return err
	}
	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	if latest == "" {
		return fmt.Errorf("最新 Release 缺少 tag_name")
	}
	plat, err := platformKey(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	asset, err := findReleaseAsset(rel, latest, plat)
	if err != nil {
		return err
	}
	fmt.Printf("[aiw update] 当前 aiw %s，最新发布 %s（%s）\n", version, rel.TagName, asset.Name)

	cmp, err := compareVersions(latest, version)
	if err != nil {
		return err
	}
	if check {
		switch {
		case cmp > 0:
			fmt.Printf("[aiw update] 发现新版本 %s（当前 %s），运行 aiw update 自动更新\n", latest, version)
		case cmp == 0:
			fmt.Printf("[aiw update] 已是最新发布 %s，无需更新\n", rel.TagName)
		default:
			fmt.Printf("[aiw update] 当前 aiw %s 高于最新发布 %s，无需更新\n", version, latest)
		}
		return nil
	}
	if !force {
		if cmp == 0 {
			fmt.Printf("[aiw update] 当前 aiw %s 已是最新发布 %s，无需更新（--force 可强制重装）\n", version, latest)
			return nil
		}
		if cmp < 0 {
			fmt.Printf("[aiw update] 当前 aiw %s 高于最新发布 %s，无需更新（--force 可强制安装最新发布版）\n", version, latest)
			return nil
		}
	}

	tmpDir, err := os.MkdirTemp("", "aiw-update-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	fmt.Printf("[aiw update] 下载 %s ...\n", asset.Name)
	zipPath := filepath.Join(tmpDir, asset.Name)
	if err := downloadReleaseAsset(asset, zipPath); err != nil {
		return err
	}

	binName := "aiw"
	if runtime.GOOS == "windows" {
		binName = "aiw.exe"
	}
	newPath := filepath.Join(tmpDir, "new-"+binName)
	if err := extractBinaryFromZip(zipPath, newPath, binName); err != nil {
		return err
	}
	if err := verifyUpdatedBinary(newPath, latest); err != nil {
		return err
	}
	fmt.Printf("[aiw update] 校验通过：aiw %s\n", latest)

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("定位当前 aiw 路径失败: %w", err)
	}
	exe, err = replaceBinary(exe, newPath)
	if err != nil {
		return err
	}
	fmt.Printf("[aiw update] 已更新：%s → aiw %s\n", exe, latest)
	fmt.Println("[aiw update] 下一步：aiw install <工作区或仓库> --update --hooks 更新工作区结构模板")
	return nil
}

func fetchLatestRelease() (releaseInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseAPIURL, nil)
	if err != nil {
		return releaseInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "aiw/"+version)
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return releaseInfo{}, fmt.Errorf("读取最新 Release 失败（%s）: %w；请检查网络或代理（HTTPS_PROXY）", releaseAPIURL, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return releaseInfo{}, fmt.Errorf("读取最新 Release 响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 300 {
			msg = msg[:300] + "..."
		}
		hint := ""
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			hint = "；可设置 GITHUB_TOKEN 环境变量提高 API 限额"
		}
		return releaseInfo{}, fmt.Errorf("读取最新 Release 失败（HTTP %d）%s：%s", resp.StatusCode, hint, msg)
	}
	var rel releaseInfo
	if err := json.Unmarshal(body, &rel); err != nil {
		return releaseInfo{}, fmt.Errorf("解析最新 Release 响应失败: %w", err)
	}
	return rel, nil
}

func platformKey(goos, goarch string) (string, error) {
	switch goos + "/" + goarch {
	case "windows/amd64":
		return "windows-amd64", nil
	case "linux/amd64":
		return "linux-amd64", nil
	case "darwin/arm64":
		return "darwin-arm64", nil
	case "darwin/amd64":
		return "darwin-amd64", nil
	}
	return "", fmt.Errorf("当前平台 %s/%s 暂无官方发布包（支持 windows/amd64、linux/amd64、darwin/arm64、darwin/amd64）", goos, goarch)
}

func findReleaseAsset(rel releaseInfo, latest, platform string) (releaseAsset, error) {
	want := fmt.Sprintf("aiw-%s-%s.zip", latest, platform)
	var names []string
	for _, a := range rel.Assets {
		names = append(names, a.Name)
		if a.Name == want && a.BrowserDownloadURL != "" {
			return a, nil
		}
	}
	for _, a := range rel.Assets {
		if strings.HasSuffix(a.Name, "-"+platform+".zip") && a.BrowserDownloadURL != "" {
			return a, nil
		}
	}
	return releaseAsset{}, fmt.Errorf("Release %s 缺少当前平台发布包 %s（现有资产: %s）", rel.TagName, want, strings.Join(names, ", "))
}

func downloadReleaseAsset(asset releaseAsset, dst string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.BrowserDownloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "aiw/"+version)
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return fmt.Errorf("下载 %s 失败: %w；请检查网络或代理（HTTPS_PROXY）", asset.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载 %s 失败: HTTP %d", asset.Name, resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("创建下载文件失败: %w", err)
	}
	hasher := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, hasher), resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		return fmt.Errorf("下载 %s 失败: %w", asset.Name, copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("写入下载文件失败: %w", closeErr)
	}
	if asset.Size > 0 && n != asset.Size {
		return fmt.Errorf("下载 %s 不完整：期望 %d 字节，实际 %d 字节", asset.Name, asset.Size, n)
	}
	if err := verifySHA256(hex.EncodeToString(hasher.Sum(nil)), asset.Digest); err != nil {
		return err
	}
	return nil
}

func verifySHA256(gotHex, digest string) error {
	d := strings.ToLower(strings.TrimSpace(digest))
	if d == "" || !strings.HasPrefix(d, "sha256:") {
		return nil
	}
	want := strings.TrimPrefix(d, "sha256:")
	if !strings.EqualFold(gotHex, want) {
		return fmt.Errorf("发布包 SHA256 校验失败：期望 %s，实际 %s", want, gotHex)
	}
	return nil
}

func extractBinaryFromZip(zipPath, outPath, binName string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("打开发布包失败: %w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		entry := strings.ReplaceAll(f.Name, "\\", "/")
		if path.Base(entry) != binName {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("读取发布包内 %s 失败: %w", f.Name, err)
		}
		out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			rc.Close()
			return fmt.Errorf("写入新版本二进制失败: %w", err)
		}
		_, copyErr := io.Copy(out, io.LimitReader(rc, 512<<20))
		rc.Close()
		closeErr := out.Close()
		if copyErr != nil {
			return fmt.Errorf("解压新版本二进制失败: %w", copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("写入新版本二进制失败: %w", closeErr)
		}
		return os.Chmod(outPath, 0o755)
	}
	return fmt.Errorf("发布包 %s 中未找到 %s", filepath.Base(zipPath), binName)
}

func verifyUpdatedBinary(binPath, expected string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, binPath, "version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("新版本二进制无法运行: %v（输出: %s）", err, strings.TrimSpace(string(out)))
	}
	want := "aiw " + expected
	if got := strings.TrimSpace(string(out)); got != want {
		return fmt.Errorf("新版本二进制版本校验失败：期望 %q，实际 %q", want, got)
	}
	return nil
}

func replaceBinary(exePath, newBinary string) (string, error) {
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	dir := filepath.Dir(exePath)
	tmp, err := os.CreateTemp(dir, ".aiw-new-*"+filepath.Ext(exePath))
	if err != nil {
		return "", fmt.Errorf("无法写入 aiw 所在目录 %s（%v）；请使用有目录写权限的账号重试", dir, err)
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			os.Remove(tmpPath)
		}
	}()
	src, err := os.Open(newBinary)
	if err != nil {
		tmp.Close()
		return "", err
	}
	_, copyErr := io.Copy(tmp, src)
	src.Close()
	if closeErr := tmp.Close(); copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		return "", fmt.Errorf("写入新版本临时文件失败: %w", copyErr)
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return "", fmt.Errorf("设置新版本可执行权限失败: %w", err)
	}
	backup := exePath + ".old"
	if err := os.Remove(backup); err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("清理旧版本备份 %s 失败: %w", backup, err)
	}
	if err := os.Rename(exePath, backup); err != nil {
		return "", fmt.Errorf("无法替换正在运行的 %s: %w；请确认目录写权限或管理员身份后重试", exePath, err)
	}
	if err := os.Rename(tmpPath, exePath); err != nil {
		_ = os.Rename(backup, exePath)
		return "", fmt.Errorf("写入新版本失败，已恢复旧版本: %w", err)
	}
	cleanupTmp = false
	_ = os.Remove(backup)
	return exePath, nil
}

func cleanupStaleBinary() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	_ = os.Remove(exe + ".old")
}

type parsedVersion struct {
	core [3]int
	pre  string
}

func parseVersion(s string) (parsedVersion, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(s), "v")
	if i := strings.IndexByte(raw, '+'); i >= 0 {
		raw = raw[:i]
	}
	var v parsedVersion
	if i := strings.IndexByte(raw, '-'); i >= 0 {
		v.pre = raw[i+1:]
		raw = raw[:i]
	}
	if raw == "" {
		return v, fmt.Errorf("无效版本号 %q", s)
	}
	parts := strings.Split(raw, ".")
	if len(parts) > 3 {
		return v, fmt.Errorf("无效版本号 %q", s)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, fmt.Errorf("无效版本号 %q", s)
		}
		v.core[i] = n
	}
	return v, nil
}

func compareVersions(a, b string) (int, error) {
	va, err := parseVersion(a)
	if err != nil {
		return 0, err
	}
	vb, err := parseVersion(b)
	if err != nil {
		return 0, err
	}
	for i := 0; i < 3; i++ {
		if va.core[i] != vb.core[i] {
			if va.core[i] > vb.core[i] {
				return 1, nil
			}
			return -1, nil
		}
	}
	if va.pre == vb.pre {
		return 0, nil
	}
	if va.pre == "" {
		return 1, nil
	}
	if vb.pre == "" {
		return -1, nil
	}
	return strings.Compare(va.pre, vb.pre), nil
}
