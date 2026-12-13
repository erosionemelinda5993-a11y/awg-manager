package updater

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/hoaxisr/awg-manager/internal/downloader"
	"github.com/hoaxisr/awg-manager/internal/storage"
)

func newStatsTestService(t *testing.T, enabled bool) (*Service, *[]downloader.Request) {
	t.Helper()
	dir := t.TempDir()
	store := storage.NewSettingsStore(dir)
	if err := store.Update(func(cur *storage.Settings) error { cur.Updates.StatsEnabled = enabled; return nil }); err != nil {
		t.Fatal(err)
	}
	s := New("2.0.0", store, &recordingAppLogger{}, dir, nil)
	var seen []downloader.Request
	s.SetDownloader(&fakeDownloader{
		readAllFn: func(_ context.Context, req downloader.Request) ([]byte, downloader.ResponseMeta, error) {
			seen = append(seen, req)
			return []byte(githubReleaseJSON("1.0.0")), downloader.ResponseMeta{StatusCode: http.StatusOK}, nil
		},
	})
	s.SetFeatures(func() Features {
		return Features{SingboxRouter: true, SingboxMode: "policy-tun", DNSRoute: true, DeviceProxy: true}
	})
	return s, &seen
}

// Китайский форк: проверка обновлений ходит на api.github.com, заголовки
// анонимной статистики туда не отправляются даже при включённой статистике.
func TestStats_NotSentToGitHubForkCheck(t *testing.T) {
	s, seen := newStatsTestService(t, true)
	s.CheckNow(context.Background())
	s.CheckNow(context.Background())
	if len(*seen) != 2 {
		t.Fatalf("запросов %d, want 2", len(*seen))
	}
	for i, req := range *seen {
		if req.URL != forkReleaseAPIURL {
			t.Fatalf("запрос %d URL = %q, want %q", i, req.URL, forkReleaseAPIURL)
		}
		if got := req.Headers.Get(headerInstance); got != "" {
			t.Fatalf("запрос %d: instance ID утёк на GitHub: %q", i, got)
		}
		if got := req.Headers.Get(headerFeatures); got != "" {
			t.Fatalf("запрос %d: features утекли на GitHub: %q", i, got)
		}
	}
}

func TestFeatures_Tokens(t *testing.T) {
	cases := []struct {
		f    Features
		want string
	}{
		{Features{}, "sb-off"},
		{Features{SingboxRouter: true}, "sb-tproxy"},
		{Features{SingboxRouter: true, SingboxMode: "fakeip-tun", ClientRoute: true}, "sb-fakeip-tun,clientroute"},
		{Features{SingboxRouter: true, SingboxMode: "1.2.3.4 secret"}, "sb-other"},
		{Features{SingboxMode: "policy-tun"}, "sb-off"},
	}
	for _, c := range cases {
		if got := strings.Join(c.f.tokens(), ","); got != c.want {
			t.Errorf("%+v → %q, want %q", c.f, got, c.want)
		}
	}
}
