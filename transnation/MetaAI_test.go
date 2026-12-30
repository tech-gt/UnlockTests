package transnation

import "testing"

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

func TestMetaAIBlockedRegions(t *testing.T) {
	for region, want := range map[string]bool{"cn": true, "ru": true, "ir": true, "kp": true,
		"us": false, "jp": false, "sg": false, "hk": false} {
		if metaAIBlockedRegions[region] != want {
			t.Errorf("blocked[%s] = %v, want %v", region, !want, want)
		}
	}
}

func TestMetaAINilClient(t *testing.T) {
	if got := MetaAI(nil); got.Name != "MetaAI" || got.Status != "" {
		t.Errorf("unexpected result: %+v", got)
	}
}
