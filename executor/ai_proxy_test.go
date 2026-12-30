package executor

import (
	"net/http"
	"strings"
	"testing"
)

func TestAISocksProxyOnlyAppliesToGoogleAndMetaTests(t *testing.T) {
	defer func() { aiClient = nil }()
	base := &http.Client{}

	if clientFor("MetaAI", base) != base {
		t.Error("without -ai-socks-proxy every test must use the default client")
	}
	if err := SetupAISocksProxy("socks5://u:p@127.0.0.1:1080"); err != nil {
		t.Fatal(err)
	}
	viaProxy := 0
	for _, f := range Multination() {
		name := f(nil).Name
		if clientFor(name, base) != base {
			viaProxy++
			if !aiProxyTests[name] {
				t.Errorf("%s must not use the proxy", name)
			}
		}
	}
	// 4 项都要在检测列表里，改名后漏掉会在这里发现
	if viaProxy != 4 {
		t.Errorf("tests via proxy = %d, want 4 (%v)", viaProxy, aiProxyTests)
	}
}

func TestAISocksProxyRejectsInvalidAddressWithoutLeakingPassword(t *testing.T) {
	defer func() { aiClient = nil }()
	for _, raw := range []string{"socks5://u:s3cret@[bad", "", "u:s3cret"} {
		err := SetupAISocksProxy(raw)
		if err == nil {
			t.Errorf("%q should be rejected", raw)
			continue
		}
		if strings.Contains(err.Error(), "s3cret") {
			t.Errorf("error leaks password: %v", err)
		}
		if aiClient != nil {
			t.Error("aiClient must stay nil on error")
		}
	}
}
