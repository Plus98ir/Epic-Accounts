//go:build windows

// Update check + self-update. The site mirrors the latest GitHub release (pages.yml) because GitHub's
// download host is blocked in Iran: dl/windows.json first, GitHub's API only as a fallback.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	repo        = "Plus98ir/Epic-Accounts"
	releasesAPI = "https://api.github.com/repos/" + repo + "/releases?per_page=20"
	exeAsset    = "Epic-Accounts.exe" // fixed name in every release, next to Epic-Accounts-v1.0-build7.exe
	siteDL      = "https://corenetbase.com/Epic-Accounts/dl/"
	sitePage    = "https://corenetbase.com/Epic-Accounts/"
)

// Set at build time (build.ps1): -X main.appVersion=1.0 -X main.appBuild=7
// version = 1.<build/10>, build = commit count.
var (
	appVersion = "1.0"
	appBuild   = "0"
)

func buildNum(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return n }

func versionLabel() string { return "v" + appVersion + " build " + appBuild }

type updateInfo struct {
	Current string `json:"current"` // "v1.0 build 7"
	Latest  string `json:"latest"`
	Newer   bool   `json:"newer"`
	Notes   string `json:"notes,omitempty"`
	URL     string `json:"url,omitempty"`
	Page    string `json:"page,omitempty"`
	Err     string `json:"err,omitempty"`
}

func checkUpdate() updateInfo {
	if in := checkSite(); in.Err == "" {
		return in
	}
	return checkGitHub()
}

func httpGet(url string, timeout time.Duration) (*http.Response, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Epic-Accounts")
	req.Header.Set("Cache-Control", "no-cache")
	res, err := (&http.Client{Timeout: timeout}).Do(req)
	if err == nil && res.StatusCode != 200 {
		res.Body.Close()
		return nil, errors.New(res.Status)
	}
	return res, err
}

func checkSite() updateInfo {
	in := updateInfo{Current: versionLabel()}
	res, err := httpGet(siteDL+"windows.json?t="+strconv.FormatInt(time.Now().Unix(), 10), 15*time.Second)
	if err != nil {
		in.Err = err.Error()
		return in
	}
	defer res.Body.Close()
	var v struct {
		Version string `json:"version"`
		Build   int    `json:"build"`
		Notes   string `json:"notes"`
		File    string `json:"file"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&v); err != nil || v.Build == 0 {
		in.Err = "bad windows.json"
		return in
	}
	if v.File == "" || strings.ContainsAny(v.File, `/\?#`) {
		v.File = exeAsset
	}
	in.Latest = fmt.Sprintf("v%s build %d", strings.TrimPrefix(v.Version, "v"), v.Build)
	in.Notes, in.Page, in.URL = v.Notes, sitePage, siteDL+v.File
	in.Newer = v.Build > buildNum(appBuild)
	return in
}

var assetRe = regexp.MustCompile(`^Epic-Accounts-v([0-9.]+)-build([0-9]+)\.exe$`)

func checkGitHub() updateInfo {
	in := updateInfo{Current: versionLabel()}
	res, err := httpGet(releasesAPI, 20*time.Second)
	if err != nil {
		in.Err = err.Error()
		return in
	}
	defer res.Body.Close()
	var rels []struct {
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Body       string `json:"body"`
		Page       string `json:"html_url"`
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(res.Body).Decode(&rels); err != nil {
		in.Err = err.Error()
		return in
	}
	for _, r := range rels {
		if r.Draft || r.Prerelease {
			continue
		}
		build := 0
		for _, a := range r.Assets {
			if m := assetRe.FindStringSubmatch(a.Name); m != nil {
				build = buildNum(m[2])
				in.Latest = "v" + m[1] + " build " + m[2]
			}
			if a.Name == exeAsset {
				in.URL = a.URL
			}
		}
		in.Notes, in.Page = r.Body, r.Page
		in.Newer = build > buildNum(appBuild) && in.URL != ""
		return in
	}
	in.Err = "no release"
	return in
}

// selfUpdate downloads the new exe, swaps it in (a running exe can be renamed) and starts it.
func selfUpdate(url string, quit func()) error {
	if !strings.HasPrefix(url, siteDL) && !strings.HasPrefix(url, "https://github.com/"+repo+"/") {
		return errors.New("bad url")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	res, err := httpGet(url, 5*time.Minute)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	tmp := exe + ".new"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, res.Body)
	f.Close()
	if err == nil && (n < 1<<20 || !isExe(tmp)) {
		err = errors.New("downloaded file is not a Windows program")
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	c := exec.Command(exe)
	c.Dir = filepath.Dir(exe)
	if err := c.Start(); err != nil {
		return err
	}
	quit()
	return nil
}

func isExe(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, 2)
	_, err = io.ReadFull(f, b)
	return err == nil && b[0] == 'M' && b[1] == 'Z'
}

// cleanupOld removes the previous exe left by a self-update.
func cleanupOld() {
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe + ".old")
	}
}

// autoCheck runs at start: asks the site at most every 12 hours, otherwise reuses the last answer.
func autoCheck(notify func(updateInfo)) {
	cfgMu.Lock()
	last, cached := cfg.UpdateCheck, cfg.Update
	cfgMu.Unlock()
	if time.Since(time.UnixMilli(last)) < 12*time.Hour {
		if cached != nil && cached.Newer && cached.URL != "" && cached.Current == versionLabel() {
			time.Sleep(1500 * time.Millisecond)
			notify(*cached)
		}
		return
	}
	time.Sleep(3 * time.Second)
	in := checkUpdate()
	if in.Err != "" {
		return
	}
	cfgMu.Lock()
	cfg.UpdateCheck, cfg.Update = time.Now().UnixMilli(), &in
	saveSettings()
	cfgMu.Unlock()
	if in.Newer {
		notify(in)
	}
}
