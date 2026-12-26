package updater

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"github.com/hoaxisr/awg-manager/internal/downloader"
	"github.com/hoaxisr/awg-manager/internal/sys/opkg"
)

// --- archSuffix sanity check (the function lives in repo.go now) ---

func TestArchSuffix(t *testing.T) {
	got := archSuffix()
	switch runtime.GOARCH {
	case "mipsle":
		if got != "mipsel-3.4" {
			t.Errorf("archSuffix() = %q, want mipsel-3.4", got)
		}
	case "mips":
		if got != "mips-3.4" {
			t.Errorf("archSuffix() = %q, want mips-3.4", got)
		}
	case "arm64":
		if got != "aarch64-3.10" {
			t.Errorf("archSuffix() = %q, want aarch64-3.10", got)
		}
	default:
		if got != runtime.GOARCH {
			t.Errorf("archSuffix() = %q, want %q (fallback)", got, runtime.GOARCH)
		}
	}
}

// --- Check with mock HTTP server returning gzipped Packages ---

// newMockEntwareServer returns an httptest server that serves gzipped Packages
// content for any /<arch>/Packages.gz path. statusCode is the response code
// (use 200 for success cases). packagesContent is the plain (un-gzipped) text
// of the index — gzipBytes is applied here to match the real server.
func newMockEntwareServer(t *testing.T, packagesContent string, statusCode int) *httptest.Server {
	gzData := gzipBytes(t, packagesContent)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(statusCode)
		if statusCode == http.StatusOK {
			w.Write(gzData)
		}
	}))
}

// githubReleaseJSON собирает ответ GitHub API latest release форка с ipk
// текущей архитектуры (и чужим awgmautolist, который выбирать нельзя).
func githubReleaseJSON(version string) string {
	arch := archSuffix()
	return `{"tag_name":"v` + version + `","assets":[` +
		`{"name":"awgmautolist_` + version + `_` + arch + `-kn.ipk","browser_download_url":"https://example.test/awgmautolist.ipk","digest":"sha256:aaaa"},` +
		`{"name":"awg-manager_` + version + `_` + arch + `-kn.ipk","browser_download_url":"https://example.test/awg-manager_` + version + `_` + arch + `-kn.ipk","digest":"sha256:` + fakeIPKSum + `"}]}`
}

// withMockGitHub points forkReleaseAPIURL at srv.URL for the test duration.
func withMockGitHub(t *testing.T, srv *httptest.Server) {
	t.Helper()
	old := forkReleaseAPIURL
	forkReleaseAPIURL = srv.URL
	t.Cleanup(func() { forkReleaseAPIURL = old })
}

func newMockGitHubServer(t *testing.T, version string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(githubReleaseJSON(version)))
	}))
}

// withMockRepo points entwareRepoURL at srv.URL for the duration of the test.
func withMockRepo(t *testing.T, srv *httptest.Server) {
	t.Helper()
	old := entwareRepoURL
	entwareRepoURL = srv.URL
	t.Cleanup(func() { entwareRepoURL = old })
}

func TestCheck_UpdateAvailable(t *testing.T) {
	arch := archSuffix()
	srv := newMockGitHubServer(t, "9.9.9-zh.1")
	defer srv.Close()
	withMockGitHub(t, srv)

	info := checkWithDownloader(context.Background(), "2.0.0", channelStable, newDefaultDownloader(), nil)

	if !info.Available {
		t.Fatal("expected Available=true")
	}
	if info.LatestVersion != "9.9.9-zh.1" {
		t.Errorf("LatestVersion = %q, want 9.9.9-zh.1", info.LatestVersion)
	}
	wantURL := "https://example.test/awg-manager_9.9.9-zh.1_" + arch + "-kn.ipk"
	if info.DownloadURL != wantURL {
		t.Errorf("DownloadURL = %q, want %q", info.DownloadURL, wantURL)
	}
	if info.SHA256 != fakeIPKSum {
		t.Errorf("SHA256 = %q, want %q (digest без префикса sha256:)", info.SHA256, fakeIPKSum)
	}
	if info.Error != "" {
		t.Errorf("unexpected error: %s", info.Error)
	}
}

func TestCheck_ZhRevisionNewer(t *testing.T) {
	srv := newMockGitHubServer(t, "2.22.0-zh.2")
	defer srv.Close()
	withMockGitHub(t, srv)

	info := checkWithDownloader(context.Background(), "2.22.0-zh.1", channelStable, newDefaultDownloader(), nil)
	if !info.Available {
		t.Fatal("expected Available=true: zh.2 > zh.1 при равной базе")
	}
	if info.LatestVersion != "2.22.0-zh.2" {
		t.Errorf("LatestVersion = %q, want 2.22.0-zh.2", info.LatestVersion)
	}
}

func TestCheck_AlreadyUpToDate(t *testing.T) {
	srv := newMockGitHubServer(t, "2.22.0-zh.1")
	defer srv.Close()
	withMockGitHub(t, srv)

	info := checkWithDownloader(context.Background(), "2.22.0-zh.1", channelStable, newDefaultDownloader(), nil)
	if info.Available {
		t.Fatal("expected Available=false (same version)")
	}
	if info.Error != "" {
		t.Errorf("unexpected error: %s", info.Error)
	}
}

func TestCheck_BuildRevisionSameAsRepoRelease(t *testing.T) {
	srv := newMockGitHubServer(t, "2.11.2-zh.1")
	defer srv.Close()
	withMockGitHub(t, srv)

	info := checkWithDownloader(context.Background(), "2.11.2-zh.1+r70", channelStable, newDefaultDownloader(), nil)
	if info.Available {
		t.Fatal("expected Available=false when fork release matches installed zh revision")
	}
	if info.LatestVersion != "" {
		t.Errorf("LatestVersion = %q, want empty", info.LatestVersion)
	}
}

func TestCheck_NewerThanRepo(t *testing.T) {
	srv := newMockGitHubServer(t, "2.3.10-zh.1")
	defer srv.Close()
	withMockGitHub(t, srv)

	info := checkWithDownloader(context.Background(), "2.3.11-zh.1", channelStable, newDefaultDownloader(), nil)
	if info.Available {
		t.Fatal("expected Available=false (current is newer)")
	}
}

func TestCheck_PackageMissing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"tag_name":"v9.9.9-zh.1","assets":[]}`))
	}))
	defer srv.Close()
	withMockGitHub(t, srv)

	info := checkWithDownloader(context.Background(), "2.0.0", channelStable, newDefaultDownloader(), nil)
	if info.Available {
		t.Fatal("expected Available=false when no ipk asset in release")
	}
	if info.Error == "" {
		t.Fatal("expected error mentioning missing asset")
	}
}

func TestCheck_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	}))
	defer srv.Close()
	withMockGitHub(t, srv)

	info := checkWithDownloader(context.Background(), "2.0.0", channelStable, newDefaultDownloader(), nil)
	if info.Available {
		t.Fatal("expected Available=false on HTTP 500")
	}
	if info.Error == "" {
		t.Fatal("expected error message")
	}
}

func TestCheck_DevelopChannelUsesForkRelease(t *testing.T) {
	var seen downloader.Request
	dl := &fakeDownloader{
		readAllFn: func(_ context.Context, req downloader.Request) ([]byte, downloader.ResponseMeta, error) {
			seen = req
			return []byte(githubReleaseJSON("2.11.2-zh.2")), downloader.ResponseMeta{StatusCode: http.StatusOK}, nil
		},
	}

	info := checkWithDownloader(context.Background(), "2.11.2-zh.1", "develop", dl, nil)

	if seen.URL != forkReleaseAPIURL {
		t.Errorf("request URL %q, want fork release API %q (develop-канал форка не ходит в upstream)", seen.URL, forkReleaseAPIURL)
	}
	if !info.Available {
		t.Fatal("expected Available=true: zh.2 > zh.1")
	}
	if info.LatestVersion != "2.11.2-zh.2" {
		t.Errorf("LatestVersion = %q, want 2.11.2-zh.2", info.LatestVersion)
	}
}

func TestDownloadPackage_DevelopAutolist(t *testing.T) {
	arch := archSuffix()
	archDir := archSuffixToRepoDir(arch)
	ipk := "awgmautolist_2.21.1+r5_" + arch + "-kn.ipk"
	packages := "Package: awgmautolist\nVersion: 2.21.1+r5\nFilename: " + ipk + "\nSHA256sum: " + fakeIPKSum + "\n"
	var indexReq downloader.Request
	var fileReq downloader.FileRequest
	download := fakeIPKDownload(t)
	dl := &fakeDownloader{
		readAllFn: func(_ context.Context, req downloader.Request) ([]byte, downloader.ResponseMeta, error) {
			indexReq = req
			return gzipBytes(t, packages), downloader.ResponseMeta{StatusCode: http.StatusOK}, nil
		},
		downloadFileFn: func(ctx context.Context, req downloader.FileRequest) (downloader.FileResult, error) {
			fileReq = req
			return download(ctx, req)
		},
	}
	svc := &Service{downloader: dl}
	path, err := svc.DownloadPackage(context.Background(), "develop", "awgmautolist")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(indexReq.URL, "/develop/") || !strings.HasSuffix(indexReq.URL, archDir+"/Packages.gz") {
		t.Fatalf("index URL=%q", indexReq.URL)
	}
	wantURL := entwareRepoURL + "/develop/" + archDir + "/" + ipk
	if fileReq.URL != wantURL || path != downloadDir+"/"+ipk {
		t.Fatalf("URL=%q path=%q", fileReq.URL, path)
	}
}

// Имя файла firc в репозитории — как на стенде 10.12; проверка имени раньше
// знала только awg-manager_ и awgmautolist_ и роняла «Обновить» firc.
func TestDownloadPackage_StableFirc(t *testing.T) {
	arch := archSuffix()
	ipk := "firc_0.9.1-1_entware_" + arch + "_kn.ipk"
	packages := "Package: firc\nVersion: 0.9.1-1\nFilename: " + ipk + "\nSHA256sum: " + fakeIPKSum + "\n"
	var fileReq downloader.FileRequest
	download := fakeIPKDownload(t)
	dl := &fakeDownloader{
		readAllFn: func(_ context.Context, _ downloader.Request) ([]byte, downloader.ResponseMeta, error) {
			return gzipBytes(t, packages), downloader.ResponseMeta{StatusCode: http.StatusOK}, nil
		},
		downloadFileFn: func(ctx context.Context, req downloader.FileRequest) (downloader.FileResult, error) {
			fileReq = req
			return download(ctx, req)
		},
	}
	svc := &Service{downloader: dl}
	path, err := svc.DownloadPackage(context.Background(), "stable", "firc")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(fileReq.URL, "/"+ipk) || path != downloadDir+"/"+ipk {
		t.Fatalf("URL=%q path=%q", fileReq.URL, path)
	}
}

// Без контрольной суммы в индексе пакет не скачивается — ни панель, ни модули.
func TestDownloadPackage_RefusesWithoutChecksum(t *testing.T) {
	packages := "Package: firc\nVersion: 0.9.1-1\nFilename: firc_0.9.1-1.ipk\n"
	svc := &Service{downloader: &fakeDownloader{
		readAllFn: func(_ context.Context, _ downloader.Request) ([]byte, downloader.ResponseMeta, error) {
			return gzipBytes(t, packages), downloader.ResponseMeta{StatusCode: http.StatusOK}, nil
		},
		downloadFileFn: func(_ context.Context, _ downloader.FileRequest) (downloader.FileResult, error) {
			t.Error("пакет без суммы скачан")
			return downloader.FileResult{}, nil
		},
	}}
	if _, err := svc.DownloadPackage(context.Background(), "stable", "firc"); !errors.Is(err, opkg.ErrNoChecksum) || !strings.Contains(err.Error(), "firc") {
		t.Fatalf("err = %v, want отказ с причиной", err)
	}
}

// Индекс, подсунувший под именем пакета чужой файл, отвергается.
func TestDownloadPackage_RejectsForeignFilename(t *testing.T) {
	packages := "Package: firc\nVersion: 0.9.1-1\nFilename: awg-manager_9.9.9_x.ipk\nSHA256sum: " + fakeIPKSum + "\n"
	dl := &fakeDownloader{
		readAllFn: func(_ context.Context, _ downloader.Request) ([]byte, downloader.ResponseMeta, error) {
			return gzipBytes(t, packages), downloader.ResponseMeta{StatusCode: http.StatusOK}, nil
		},
		downloadFileFn: func(_ context.Context, _ downloader.FileRequest) (downloader.FileResult, error) {
			t.Fatal("foreign file downloaded")
			return downloader.FileResult{}, nil
		},
	}
	svc := &Service{downloader: dl}
	if _, err := svc.DownloadPackage(context.Background(), "stable", "firc"); err == nil {
		t.Fatal("want error for foreign filename")
	}
}

func TestCheck_DevelopSameRevisionUpToDate(t *testing.T) {
	dl := &fakeDownloader{
		readAllFn: func(_ context.Context, req downloader.Request) ([]byte, downloader.ResponseMeta, error) {
			return []byte(githubReleaseJSON("2.11.2-zh.1")), downloader.ResponseMeta{StatusCode: http.StatusOK}, nil
		},
	}

	info := checkWithDownloader(context.Background(), "2.11.2-zh.1", "develop", dl, nil)

	if info.Available {
		t.Fatal("expected Available=false: same zh revision")
	}
	if info.DownloadURL != "" {
		t.Errorf("DownloadURL = %q, want empty", info.DownloadURL)
	}
}

func TestLatestPackageVersion(t *testing.T) {
	body := "Package: awg-manager\nVersion: 9.9.9\nFilename: a.ipk\n\nPackage: firc\nVersion: 0.9.0-1\nFilename: firc_0.9.0-1.ipk\n\nPackage: firc\nVersion: 0.8.8-1\nFilename: firc_0.8.8-1.ipk\n"
	srv := newMockEntwareServer(t, body, http.StatusOK)
	defer srv.Close()
	withMockRepo(t, srv)
	s := &Service{downloader: newDefaultDownloader()}
	v, err := s.LatestPackageVersion(context.Background(), "firc")
	if err != nil || v != "0.9.0-1" {
		t.Fatalf("v=%q err=%v", v, err)
	}
}
