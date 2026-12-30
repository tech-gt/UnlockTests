package transnation

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/imroc/req/v3"
	"github.com/oneclickvirt/UnlockTests/model"
	"github.com/oneclickvirt/UnlockTests/utils"
)

const metaLegalURL = "https://www.meta.com/legal/"

// 非美国 IP 会被 302 到带国家码的地址，如 /cn/legal/、/jp/en/legal/
var metaLegalPath = regexp.MustCompile(`^/([a-z]{2})(?:/[a-z]{2})?/legal/?$`)

// 美国 IP 不跳转，直接返回 200，页面里带 "country":"US"
var metaPageCountry = regexp.MustCompile(`"country"\s*:\s*"([A-Z]{2})"`)

// 明确不开放 Meta AI / Muse 的地区。只收确定的，拿不准的地区（如 HK）仍算可用并带上国家码
var metaAIBlockedRegions = map[string]bool{"cn": true, "ru": true, "ir": true, "kp": true}

// metaRegion 从 www.meta.com/legal/ 的响应里取 Meta 给出口 IP 判定的国家（两位小写），认不出时返回空
func metaRegion(statusCode int, location, body string) string {
	switch {
	case statusCode >= 300 && statusCode < 400:
		u, err := url.Parse(location)
		if err != nil {
			return ""
		}
		// 可能是相对地址；跳到别的站点则不算
		if u.Host != "" && u.Host != "www.meta.com" {
			return ""
		}
		if m := metaLegalPath.FindStringSubmatch(strings.ToLower(u.Path)); m != nil {
			return m[1]
		}
	case statusCode == 200:
		if m := metaPageCountry.FindStringSubmatch(body); m != nil {
			return strings.ToLower(m[1])
		}
	}
	return ""
}

// MetaAI
// 按 Meta 对出口 IP 的国家判定给结果，双栈 且 get 请求。
// 不能看 www.meta.ai 能不能打开：它对所有 IP 都返回 403 的 JS 校验页，旧逻辑把 403 当可用，
// 于是被判成中国、俄罗斯的美国节点也一直显示 Yes（2026-12-30 us-lisa03 / us-lisa07）
func MetaAI(c *http.Client) model.Result {
	name := "MetaAI"
	hostname := "www.meta.ai"
	if c == nil {
		return model.Result{Name: name}
	}
	// 请求头不全会返回 400
	headers := map[string]string{
		"User-Agent":                model.UA_Browser,
		"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
		"Accept-Language":           "en-US,en;q=0.9",
		"sec-ch-ua-mobile":          "?0",
		"sec-ch-ua-platform":        "Windows",
		"sec-fetch-dest":            "document",
		"sec-fetch-mode":            "navigate",
		"sec-fetch-site":            "none",
		"sec-fetch-user":            "?1",
		"upgrade-insecure-requests": "1",
	}
	client := utils.SetReqHeaders(utils.Req(c), headers)
	// 国家码在 302 的 Location 里，不能跟随跳转
	client.SetRedirectPolicy(req.NoRedirectPolicy())
	resp, err := client.R().Get(metaLegalURL)
	if err != nil {
		return utils.HandleNetworkError(c, "www.meta.com", err, name)
	}
	defer resp.Body.Close()
	body := ""
	if resp.StatusCode == 200 {
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return utils.HandleNetworkError(c, "www.meta.com", err, name)
		}
		body = string(b)
	}
	region := metaRegion(resp.StatusCode, resp.Header.Get("Location"), body)
	if region == "" {
		return model.Result{Name: name, Status: model.StatusUnexpected,
			Err: fmt.Errorf("www.meta.com/legal/ can not find region with resp code: %d", resp.StatusCode)}
	}
	if metaAIBlockedRegions[region] {
		return model.Result{Name: name, Status: model.StatusNo, Region: region}
	}
	result1, result2, result3 := utils.CheckDNS(hostname)
	unlockType := utils.GetUnlockType(result1, result2, result3)
	return model.Result{Name: name, Status: model.StatusYes, UnlockType: unlockType, Region: region}
}
