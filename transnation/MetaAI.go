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

// metaAIResult 把响应转成结果：认出国家就只给信息，认不出算 Unknown
func metaAIResult(name string, statusCode int, location, body string) model.Result {
	region := metaRegion(statusCode, location, body)
	if region == "" {
		return model.Result{Name: name, Status: model.StatusUnexpected,
			Err: fmt.Errorf("www.meta.com/legal/ can not find region with resp code: %d", statusCode)}
	}
	return model.Result{Name: name, Status: model.StatusInfo, Region: region}
}

// MetaAI
// 只报告 Meta 把出口 IP 判成哪个国家，不判断 Meta AI / Muse 能不能用，双栈 且 get 请求。
// 判对国家不等于能用：2026-12-30 判成 US 的 us-rack02、us-inet53，判成 SG 的 sg-my，
// 真实浏览器打开 www.meta.ai 都提示地区未开放；而 www.meta.ai 对所有 IP 都先返回 403 的
// JS 校验页，纯 HTTP 请求区分不出来，要确认只能用浏览器。
func MetaAI(c *http.Client) model.Result {
	name := "MetaAI"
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
	return metaAIResult(name, resp.StatusCode, resp.Header.Get("Location"), body)
}
