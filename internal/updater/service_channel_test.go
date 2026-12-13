package updater

import "testing"

// Китайский форк: changelog для любого канала — из репозитория форка.
func TestChangelogURLForChannel(t *testing.T) {
	for _, channel := range []string{"stable", "develop", ""} {
		if got := changelogURLForChannel(channel); got != forkChangelogURL {
			t.Errorf("changelogURLForChannel(%q) = %q, want %q", channel, got, forkChangelogURL)
		}
	}
}
