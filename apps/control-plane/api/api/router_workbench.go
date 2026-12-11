package api

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"trojan-panel/dao"
	"trojan-panel/model/constant"
	"trojan-panel/model/vo"
	"trojan-panel/service"
	workbench "trojan-panel/service/routerworkbench"
)

func RouterAdmin(handler func(*gin.Context) (any, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		if !requireCurrentSysAdmin(c) {
			return
		}
		data, err := handler(c)
		if errors.Is(err, sql.ErrNoRows) {
			vo.Fail("未找到指定资源", c)
		} else if err != nil {
			vo.Fail(err.Error(), c)
		} else {
			vo.Success(data, c)
		}
	}
}

func RouterBootstrap(c *gin.Context) (any, error) {
	profiles, err := dao.RouterProfiles()
	if err != nil {
		return nil, err
	}
	active := ""
	for _, profile := range profiles {
		if profile.IsActive {
			active = profile.ID
			break
		}
	}
	nodes, err := service.RouterAdminPool()
	if err != nil {
		return nil, err
	}
	sources, err := dao.RouterGeoSources()
	if err != nil {
		return nil, err
	}
	return gin.H{"profiles": profiles, "active_profile_id": active, "nodes": nodes, "geo_sources": sources,
		"default_templates": workbench.DefaultTemplates()}, nil
}

func RouterProfile(c *gin.Context) (any, error) {
	id := c.Query("id")
	if !workbench.ValidID(id) {
		return nil, errors.New(constant.ValidateFailed)
	}
	draft, err := dao.RouterDraft(id)
	if err != nil {
		return nil, err
	}
	return routerDraftWithNodes(draft)
}

func routerDraftWithNodes(draft workbench.Draft) (workbench.Draft, error) {
	pool, err := service.RouterAdminPool()
	if err != nil {
		return draft, err
	}
	draft.Nodes = workbench.SelectNodes(draft.Profile, pool)
	return draft, nil
}

func RouterSaveProfile(c *gin.Context) (any, error) {
	var draft workbench.Draft
	if err := c.ShouldBindJSON(&draft); err != nil {
		return nil, errors.New(constant.ValidateFailed)
	}
	draft.Normalize()
	if err := workbench.ValidateDraft(draft); err != nil {
		return nil, err
	}
	saved, err := dao.SaveRouterDraft(draft, false)
	if err != nil {
		return nil, err
	}
	return routerDraftWithNodes(saved)
}

func routerBodyID(c *gin.Context) (string, error) {
	var body struct {
		ID string `json:"id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || !workbench.ValidID(body.ID) {
		return "", errors.New(constant.ValidateFailed)
	}
	return body.ID, nil
}

func RouterActivateProfile(c *gin.Context) (any, error) {
	id, err := routerBodyID(c)
	if err != nil {
		return nil, err
	}
	return gin.H{"active_profile_id": id}, dao.ActivateRouterProfile(id)
}

func RouterDeleteProfile(c *gin.Context) (any, error) {
	id, err := routerBodyID(c)
	if err != nil {
		return nil, err
	}
	return nil, dao.DeleteRouterProfile(id)
}

func RouterSaveNode(c *gin.Context) (any, error) {
	var node workbench.Node
	if err := c.ShouldBindJSON(&node); err != nil {
		return nil, errors.New(constant.ValidateFailed)
	}
	if err := workbench.ValidateNode(node); err != nil {
		return nil, err
	}
	if node.Source == "panel" || strings.HasPrefix(node.ID, "tp-") {
		pool, err := service.RouterAdminPool()
		if err != nil {
			return nil, err
		}
		for _, panel := range pool {
			if panel.ID == node.ID && panel.Source == "panel" {
				panel.Platforms, panel.IsLocalOnly, panel.Enabled = workbench.Array(node.Platforms), node.IsLocalOnly, node.Enabled
				return panel, dao.SaveRouterNode(panel)
			}
		}
		return nil, sql.ErrNoRows
	}
	node.PanelNodeID, node.ServerName = nil, ""
	node.Platforms = workbench.Array(node.Platforms)
	if node.Params == nil {
		node.Params = map[string]any{}
	}
	return node, dao.SaveRouterNode(node)
}

func RouterDeleteNode(c *gin.Context) (any, error) {
	id, err := routerBodyID(c)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(id, "tp-") {
		return nil, fmt.Errorf("请在节点管理中删除面板节点")
	}
	return nil, dao.DeleteRouterCustomNode(id)
}

func RouterSaveGeo(c *gin.Context) (any, error) {
	source := workbench.GeoSource{AutoSyncHours: 24}
	if err := c.ShouldBindJSON(&source); err != nil || !workbench.ValidID(source.ID) || source.AutoSyncHours <= 0 {
		return nil, errors.New(constant.ValidateFailed)
	}
	return service.SaveRouterGeo(source)
}

func RouterDeleteGeo(c *gin.Context) (any, error) {
	id, err := routerBodyID(c)
	if err != nil {
		return nil, err
	}
	return nil, service.DeleteRouterGeo(id)
}

func RouterSyncGeo(c *gin.Context) (any, error) {
	id, err := routerBodyID(c)
	if err != nil {
		return nil, err
	}
	source, err := service.SyncRouterGeo(c.Request.Context(), id)
	if err != nil {
		return nil, err
	}
	return gin.H{"geo_source": source, "geosite_tags_count": len(source.AvailableGeoSiteTags),
		"geoip_tags_count": len(source.AvailableGeoIPTags)}, nil
}

func RouterGeoTags(c *gin.Context) (any, error) {
	id := c.Query("id")
	if !workbench.ValidID(id) {
		return nil, errors.New(constant.ValidateFailed)
	}
	source, err := dao.RouterGeoSource(id)
	if err != nil {
		return nil, err
	}
	keyword := strings.ToLower(strings.TrimSpace(c.Query("q")))
	filter := func(tags []string) []string {
		matches := []string{}
		for _, tag := range tags {
			if strings.Contains(tag, keyword) {
				matches = append(matches, tag)
				if len(matches) == 100 {
					break
				}
			}
		}
		return matches
	}
	return gin.H{"geosite": filter(source.AvailableGeoSiteTags), "geoip": filter(source.AvailableGeoIPTags)}, nil
}

func RouterImportDAE(c *gin.Context) (any, error) {
	body := struct {
		ProfileID string `json:"profile_id"`
		Name      string `json:"name"`
		Content   string `json:"content"`
	}{ProfileID: "default", Name: "dae 导入"}
	if err := c.ShouldBindJSON(&body); err != nil || !workbench.ValidID(body.ProfileID) || strings.TrimSpace(body.Content) == "" {
		return nil, errors.New(constant.ValidateFailed)
	}
	result := workbench.ParseDAE(body.Content, body.ProfileID, body.Name)
	saved, err := dao.SaveRouterDraft(result.Draft, true)
	if err != nil {
		return nil, err
	}
	result.Draft, err = routerDraftWithNodes(saved)
	return result, err
}

type routerSelection struct {
	ProfileID string           `json:"profile_id"`
	Draft     *workbench.Draft `json:"draft_ir"`
}

func (selection routerSelection) load() (workbench.Draft, *workbench.GeoSource, error) {
	var draft workbench.Draft
	if selection.Draft != nil {
		draft = *selection.Draft
		draft.Normalize()
		if err := workbench.ValidateDraft(draft); err != nil {
			return draft, nil, err
		}
	} else {
		if !workbench.ValidID(selection.ProfileID) {
			return draft, nil, errors.New(constant.ValidateFailed)
		}
		var err error
		if draft, err = dao.RouterDraft(selection.ProfileID); err != nil {
			return draft, nil, err
		}
	}
	geo, err := service.RouterGeoForProfile(draft.Profile)
	return draft, geo, err
}

func RouterPreview(c *gin.Context) (any, error) {
	var body struct {
		routerSelection
		Target   string `json:"target"`
		Platform string `json:"platform"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || workbench.Extensions[body.Target] == "" ||
		(body.Platform != "" && !workbench.ValidPlatform(body.Platform)) {
		return nil, errors.New(constant.ValidateFailed)
	}
	draft, geo, err := body.load()
	if err != nil {
		return nil, err
	}
	pool, err := service.RouterAdminPool()
	if err != nil {
		return nil, err
	}
	if body.Draft != nil {
		positions := map[string]int{}
		for i, n := range pool {
			positions[n.ID] = i
		}
		for _, node := range draft.Nodes {
			if err := workbench.ValidateNode(node); err != nil {
				return nil, err
			}
			i, exists := positions[node.ID]
			switch {
			case exists && pool[i].Source == "panel":
				pool[i].Platforms, pool[i].Enabled, pool[i].IsLocalOnly = node.Platforms, node.Enabled, node.IsLocalOnly
			case node.Source == "panel" || strings.HasPrefix(node.ID, "tp-"):
				continue
			case exists:
				pool[i] = node
			default:
				positions[node.ID] = len(pool)
				pool = append(pool, node)
			}
		}
	}
	return workbench.Render(draft, pool, geo, body.Target, body.Platform, subscriptionQRCodeURL(c.Request, ""), ""), nil
}

func RouterSimulate(c *gin.Context) (any, error) {
	var body struct {
		routerSelection
		Flow *workbench.Flow `json:"flow"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Flow == nil {
		return nil, errors.New(constant.ValidateFailed)
	}
	flow := *body.Flow
	if flow.Destination != "" {
		if _, err := netip.ParseAddr(flow.Destination); err != nil {
			return nil, errors.New("目的 IP 无效")
		}
	}
	if (flow.IPVersion != 0 && flow.IPVersion != 4 && flow.IPVersion != 6) || flow.Port < 0 || flow.Port > 65535 {
		return nil, errors.New(constant.ValidateFailed)
	}
	draft, source, err := body.load()
	if err != nil {
		return nil, err
	}
	var geo workbench.GeoIndex
	if source != nil {
		if geo, err = workbench.LoadGeoIndex(source.ID); err != nil {
			return nil, err
		}
	}
	return workbench.Simulate(draft, flow, geo), nil
}

func RouterGeoSlice(c *gin.Context) {
	content, err := workbench.GeoSlice(c.Param("source_id"), c.Param("kind"), c.Param("tag"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(content)))
	c.Header("Cache-Control", "public, max-age=300")
	c.Header("Content-Type", "text/plain; charset=utf-8")
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, bytes.NewReader(content))
}

func RouterGeoRaw(c *gin.Context) {
	filename := c.Param("filename")
	content, err := workbench.ReadGeoFile(c.Param("source_id"), filename)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Content-Type", "application/octet-stream")
	http.ServeContent(c.Writer, c.Request, filename, time.Time{}, bytes.NewReader(content))
}
