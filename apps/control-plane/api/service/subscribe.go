package service

import (
	"errors"
	"fmt"
	"strings"

	"trojan-panel/dao"
	"trojan-panel/model"
	"trojan-panel/model/vo"
	workbench "trojan-panel/service/routerworkbench"
)

type SubscriptionRequest struct {
	Target, Platform, Profile, PublicBaseURL, Token string
}

func SubscriptionTarget(path, target, client, template, agent string) (string, bool) {
	for _, explicit := range []string{path, target} {
		if explicit != "" {
			value := strings.ToLower(explicit)
			return value, workbench.Extensions[value] != ""
		}
	}
	switch strings.ToLower(client) {
	case "clash", "clash-meta":
		return "clash", true
	case "xray", "v2ray":
		switch strings.ToLower(template) {
		case "v2ray-rules", "rules":
			return "v2ray-rules", true
		case "v2ray-links", "links":
			return "v2ray-links", true
		default:
			return "xray", true
		}
	case "dae", "shadowrocket":
		return strings.ToLower(client), true
	case "", "auto":
		agent = strings.ToLower(agent)
		for _, match := range []struct {
			target string
			names  []string
		}{
			{"shadowrocket", []string{"shadowrocket"}},
			{"clash", []string{"clash-verge", "mihomo", "clashmeta", "clash", "flclash"}},
			{"xray", []string{"v2rayn", "v2rayng", "xray"}},
			{"dae", []string{"dae"}},
		} {
			for _, name := range match.names {
				if strings.Contains(agent, name) {
					return match.target, true
				}
			}
		}
		return "clash", true
	default:
		return "", false
	}
}

func SubscriptionPlatform(agent, target string) string {
	agent = strings.ToLower(agent)
	switch {
	case strings.Contains(agent, "v2rayng"), strings.Contains(agent, "android"):
		return "android"
	case strings.Contains(agent, "shadowrocket"), strings.Contains(agent, "iphone"), strings.Contains(agent, "ipad"), strings.Contains(agent, "ios"):
		return "ios"
	case strings.Contains(agent, "windows"), strings.Contains(agent, "v2rayn"):
		return "windows"
	case strings.Contains(agent, "linux"):
		return "linux"
	default:
		return workbench.DefaultPlatform(target)
	}
}

func SubscribeRouter(pass string, request SubscriptionRequest) (*model.Account, string, workbench.Preview, error) {
	account, err := dao.SelectAccountClashSubscribe(pass)
	if err != nil {
		return nil, "", workbench.Preview{}, err
	}
	panel, err := selectSubscriptionNodes(*account.Id)
	if err != nil {
		return nil, "", workbench.Preview{}, err
	}
	draft, err := dao.RouterDraft(request.Profile)
	if err != nil {
		return nil, "", workbench.Preview{}, err
	}
	pool, err := routerNodePool(panel, account)
	if err != nil {
		return nil, "", workbench.Preview{}, err
	}
	geo, err := RouterGeoForProfile(draft.Profile)
	if err != nil {
		return nil, "", workbench.Preview{}, err
	}
	result := workbench.Render(draft, pool, geo, request.Target, request.Platform, request.PublicBaseURL, request.Token)
	if !result.Valid {
		return nil, "", result, errors.New(strings.Join(result.ValidationErrors, "\n"))
	}
	info := fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d",
		*account.Upload, *account.Download, *account.Quota, *account.ExpireTime/1000)
	return account, info, result, nil
}

func selectSubscriptionNodes(accountID uint) ([]model.Node, error) {
	access, err := dao.SelectAccountNodeAccess(accountID)
	if err != nil {
		return nil, err
	}
	return dao.SelectNodes(access)
}

func ExportOptions() []vo.ClientExportOptionVo {
	return []vo.ClientExportOptionVo{
		{Id: "auto", Name: "智能订阅 (自动识别)", Templates: []vo.ClientTemplateVo{{Id: "default", Name: "按客户端 UA 自动下发"}}, Formats: []string{"link", "qrcode"}},
		{Id: "clash", Name: "Clash / Mihomo", Templates: []vo.ClientTemplateVo{{Id: "default", Name: "完整分流配置 (YAML)"}}, Formats: []string{"link", "file", "qrcode"}},
		{Id: "xray", Name: "v2rayN / Xray", Templates: []vo.ClientTemplateVo{
			{Id: "default", Name: "完整分流配置 (JSON)"}, {Id: "v2ray-rules", Name: "独立路由规则集 (Rules JSON)"},
			{Id: "v2ray-links", Name: "仅节点分享链接 (Base64)"},
		}, Formats: []string{"link", "file", "qrcode"}},
		{Id: "shadowrocket", Name: "Shadowrocket", Templates: []vo.ClientTemplateVo{{Id: "default", Name: "完整分流配置 (.conf)"}}, Formats: []string{"link", "file", "qrcode"}},
		{Id: "dae", Name: "dae", Templates: []vo.ClientTemplateVo{{Id: "default", Name: "完整分流配置 (.dae)"}}, Formats: []string{"link", "file"}},
	}
}
