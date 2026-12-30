package executor

import (
	"strings"
	"testing"

	"github.com/oneclickvirt/UnlockTests/model"
)

func TestShowResultInfoOnlyShowsRegion(t *testing.T) {
	got := ShowResult(&model.Result{Name: "MetaAI", Status: model.StatusInfo, Region: "us"})
	if !strings.Contains(got, "Region: US") || strings.Contains(got, "YES") || strings.Contains(got, "NO") {
		t.Errorf("unexpected output: %q", got)
	}
}
