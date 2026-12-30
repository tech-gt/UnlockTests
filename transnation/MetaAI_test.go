package transnation

import (
	"testing"

	"github.com/oneclickvirt/UnlockTests/model"
)

func TestMetaRegion(t *testing.T) {
	cases := []struct {
		status   int
		location string
		body     string
		want     string
	}{
		// 2026-12-30 在节点上实测到的响应
		{302, "https://www.meta.com/cn/legal/", "", "cn"},
		{302, "https://www.meta.com/ru/legal/", "", "ru"},
		{302, "https://www.meta.com/jp/en/legal/", "", "jp"},
		{302, "https://www.meta.com/sg/legal/", "", "sg"},
		{200, "", `{"country":"US","locale":"en_US"}`, "us"},
		{302, "/hk/legal/", "", "hk"},
		// 认不出的一律为空，不能当成可用
		{200, "", "<html></html>", ""},
		{302, "https://www.meta.com/login/", "", ""},
		{302, "https://www.facebook.com/cn/legal/", "", ""},
		{302, "", "", ""},
		{400, "", `{"country":"US"}`, ""},
		{403, "", "", ""},
	}
	for _, c := range cases {
		if got := metaRegion(c.status, c.location, c.body); got != c.want {
			t.Errorf("metaRegion(%d, %q, %q) = %q, want %q", c.status, c.location, c.body, got, c.want)
		}
	}
}

// 判成哪个国家都只给信息，不能再报 Yes / No
func TestMetaAIResultOnlyReportsRegion(t *testing.T) {
	for _, region := range []string{"cn", "ru", "sg"} {
		got := metaAIResult("MetaAI", 302, "https://www.meta.com/"+region+"/legal/", "")
		if got.Status != model.StatusInfo || got.Region != region || got.UnlockType != "" {
			t.Errorf("%s: unexpected result: %+v", region, got)
		}
	}
	if got := metaAIResult("MetaAI", 403, "", ""); got.Status != model.StatusUnexpected || got.Err == nil {
		t.Errorf("unexpected result: %+v", got)
	}
}

func TestMetaAINilClient(t *testing.T) {
	if got := MetaAI(nil); got.Name != "MetaAI" || got.Status != "" {
		t.Errorf("unexpected result: %+v", got)
	}
}
