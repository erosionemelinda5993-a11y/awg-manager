package updater

// Китайский форк: панель обновляется НЕ из upstream entware-репозитория
// (repo.hoaxisr.ru отдаёт русскую сборку и молча заменил бы китайскую),
// а из GitHub Release форка erosionemelinda5993-a11y/awg-manager.
// Entware-репозиторий upstream по-прежнему используется только для
// языконезависимых компонентов (firc, awgmautolist) — см. DownloadPackage
// и LatestPackageVersion в service.go.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/hoaxisr/awg-manager/internal/downloader"
	"github.com/hoaxisr/awg-manager/internal/sys/appver"
	"github.com/hoaxisr/awg-manager/internal/sys/semver"
)

// forkReleaseAPIURL — latest release китайского форка. Переменная, чтобы
// тесты подменяли её httptest-сервером.
var forkReleaseAPIURL = "https://api.github.com/repos/erosionemelinda5993-a11y/awg-manager/releases/latest"

// forkChangelogURL — CHANGELOG.md форка (ветка develop) для «Что нового».
const forkChangelogURL = "https://raw.githubusercontent.com/erosionemelinda5993-a11y/awg-manager/develop/CHANGELOG.md"

type githubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Digest             string `json:"digest"`
	} `json:"assets"`
}

// compareForkVersion сравнивает версии вида "2.22.0-zh.1": сначала база
// (semver.Compare игнорирует суффикс), при равной базе — номер после
// "-zh.". Отсутствующий суффикс считается zh.0, поэтому upstream-база
// "2.22.0" старше установленной "2.22.0-zh.1" только при росте базы;
// "2.22.0-zh.2" новее "2.22.0-zh.1".
func compareForkVersion(a, b string) int {
	if c := semver.Compare(a, b); c != 0 {
		return c
	}
	za, zb := zhRevision(a), zhRevision(b)
	switch {
	case za < zb:
		return -1
	case za > zb:
		return 1
	default:
		return 0
	}
}

func zhRevision(v string) int {
	i := strings.Index(v, "-zh.")
	if i < 0 {
		return 0
	}
	rest := v[i+len("-zh."):]
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	n, err := strconv.Atoi(rest[:end])
	if err != nil {
		return 0
	}
	return n
}

// checkForkRelease запрашивает latest release форка и ищет в нём ipk
// текущей архитектуры. Канал (stable/develop) для форка не различается:
// публикуется один релизный поток, develop-сборки upstream сюда не попадают.
func checkForkRelease(ctx context.Context, currentVersion string, dl Downloader) *UpdateInfo {
	info := &UpdateInfo{CurrentVersion: currentVersion}
	if dl == nil {
		dl = newDefaultDownloader()
	}
	headers := http.Header{}
	headers.Set("Accept", "application/vnd.github+json")
	body, _, err := dl.ReadAll(ctx, downloader.Request{
		Purpose:      "awgm-update-check",
		UserAgent:    appver.UA(),
		Headers:      headers,
		URL:          forkReleaseAPIURL,
		MaxBodyBytes: packagesMaxBytes,
		Timeout:      repoTimeout,
	})
	if err != nil {
		info.Error = fmt.Sprintf("github fork release: %s", err)
		return info
	}
	var rel githubRelease
	if err := json.Unmarshal(body, &rel); err != nil {
		info.Error = fmt.Sprintf("github fork release: parse: %s", err)
		return info
	}
	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	if latest == "" {
		info.Error = "github fork release: empty tag_name"
		return info
	}
	if compareForkVersion(currentVersion, latest) >= 0 {
		return info
	}
	wantSuffix := "_" + archSuffix() + "-kn.ipk"
	for _, asset := range rel.Assets {
		if strings.HasPrefix(asset.Name, pkgName+"_") && strings.HasSuffix(asset.Name, wantSuffix) {
			info.Available = true
			info.LatestVersion = latest
			info.DownloadURL = asset.BrowserDownloadURL
			info.SHA256 = strings.TrimPrefix(asset.Digest, "sha256:")
			return info
		}
	}
	info.Error = fmt.Sprintf("github fork release %s: no %s asset for %s", rel.TagName, pkgName, archSuffix())
	return info
}
