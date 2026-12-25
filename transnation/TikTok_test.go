package transnation

import (
	"net/url"
	"testing"
)

func TestTiktokBlocked(t *testing.T) {
	cases := []struct {
		url     string
		region  string
		blocked bool
	}{
		// 2026-12-25 在节点上实测到的最终地址
		{"https://www.tiktok.com/hk/about", "hk", true},
		{"https://www.tiktok.com/hk/notfound", "hk", true},
		{"https://www.tiktok.com/in/about", "in", true},
		{"https://www.tiktok.com/about?lang=en", "", true},
		{"https://www.tiktok.com/explore", "", false},
		{"https://www.tiktok.com/", "", false},
		// 用户名、视频页里出现 about 不算
		{"https://www.tiktok.com/@about", "", false},
		{"https://www.tiktok.com/@user/about", "", false},
	}
	for _, c := range cases {
		u, err := url.Parse(c.url)
		if err != nil {
			t.Fatal(err)
		}
		region, blocked := tiktokBlocked(u)
		if region != c.region || blocked != c.blocked {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", c.url, region, blocked, c.region, c.blocked)
		}
	}
	if _, blocked := tiktokBlocked(nil); blocked {
		t.Error("nil URL should not be blocked")
	}
}
