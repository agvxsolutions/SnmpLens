package updater

import (
	"slices"
	"testing"
)

// This build is updated from its own repository and by its own key alone. A merge from the
// original that brought either back would have its next release replace this one.
func TestUpdatesComeFromThisRepositoryAlone(t *testing.T) {
	if Owner != "agvxsolutions" || Repo != "SnmpLens" {
		t.Errorf("updates come from %s/%s", Owner, Repo)
	}
	if want := []string{"zqTV+847nzYBZO0TaFn+KPVSv/jPiHLVix8TrUCq3sU="}; !slices.Equal(updaterPublicKeys, want) {
		t.Errorf("the keys trusted are %v, want %v", updaterPublicKeys, want)
	}
	if !isNewer("v1.19.0", "v1.19.100") || !isNewer("v1.19.100", "v1.19.101") || !isNewer("v1.19.101", "v1.20.100") {
		t.Error("the numbers of this repository's releases do not follow each other")
	}
}
