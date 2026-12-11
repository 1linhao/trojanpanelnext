package api

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"trojan-panel/model/constant"
	"trojan-panel/model/vo"
	"trojan-panel/service"
	workbench "trojan-panel/service/routerworkbench"
	"trojan-panel/util"
)

func ExportOptions(c *gin.Context) {
	vo.Success(service.ExportOptions(), c)
}

func ExportSubscribe(c *gin.Context) {
	path, ok := exportPath(c, "link")
	if ok {
		vo.Success(path, c)
	}
}

func ExportQRCode(c *gin.Context) {
	path, ok := exportPath(c, "qrcode")
	if !ok {
		return
	}
	qrCode, err := qrcode.Encode(subscriptionQRCodeURL(c.Request, path), qrcode.Medium, 256)
	if err != nil {
		vo.Fail(constant.SysError, c)
		return
	}
	vo.Success(base64.StdEncoding.EncodeToString(qrCode), c)
}

func exportPath(c *gin.Context, format string) (string, bool) {
	client, template := strings.ToLower(c.Query("client")), c.Query("template")
	if !validExportSelection(client, template) || (format == "qrcode" && client == "dae") {
		vo.Fail(constant.ValidateFailed, c)
		return "", false
	}
	accountID, username, ok := exportAccount(c)
	if !ok {
		return "", false
	}
	password, err := service.SelectConnectPassword(accountID, username)
	if err != nil {
		vo.Fail(err.Error(), c)
		return "", false
	}
	return buildSubscribePath(password, client, template), true
}

func subscriptionQRCodeURL(req *http.Request, path string) string {
	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}
	if forwarded := req.Header.Get("X-Forwarded-Proto"); forwarded == "http" || forwarded == "https" {
		scheme = forwarded
	}
	host := req.Host
	// The bundled UI proxy connects through loopback and rewrites Host to
	// the API listener. Caddy preserves the original authority in this header.
	if loopbackAuthority(req.RemoteAddr) && loopbackAuthority(host) {
		if values := req.Header.Values("X-Forwarded-Host"); len(values) == 1 && validForwardedAuthority(values[0]) {
			host = values[0]
		}
	}
	return scheme + "://" + host + path
}

func loopbackAuthority(authority string) bool {
	host, _, err := net.SplitHostPort(authority)
	if err != nil {
		host = strings.Trim(authority, "[]")
	}
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}

func validForwardedAuthority(authority string) bool {
	if authority == "" || len(authority) > 259 || strings.ContainsAny(authority, ",/\\?#@") || strings.HasSuffix(authority, ":") {
		return false
	}
	parsed, err := url.Parse("//" + authority)
	if err != nil || parsed.Host != authority || parsed.Hostname() == "" {
		return false
	}
	if port := parsed.Port(); port != "" {
		number, err := strconv.ParseUint(port, 10, 16)
		return err == nil && number != 0
	}
	return true
}

func Subscribe(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("Vary", "User-Agent")
	token := c.Param("token")
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) == 0 {
		c.Status(http.StatusNotFound)
		return
	}
	agent := c.GetHeader("User-Agent")
	target, ok := service.SubscriptionTarget(c.Param("target"), c.Query("target"), c.Query("client"), c.Query("template"), agent)
	platform, profile := c.Query("platform"), c.Query("profile")
	if !ok || (platform != "" && !workbench.ValidPlatform(platform)) || (profile != "" && !workbench.ValidID(profile)) {
		c.String(http.StatusBadRequest, constant.ValidateFailed)
		return
	}
	if platform == "" {
		platform = service.SubscriptionPlatform(agent, target)
	}
	account, info, result, err := service.SubscribeRouter(string(decoded), service.SubscriptionRequest{
		Target: target, Platform: platform, Profile: profile, PublicBaseURL: subscriptionQRCodeURL(c.Request, ""), Token: token,
	})
	if err != nil {
		switch {
		case err.Error() == constant.AccountDisabled:
			c.String(http.StatusForbidden, constant.AccountDisabled)
		case errors.Is(err, sql.ErrNoRows), err.Error() == constant.UnauthorizedError:
			c.Status(http.StatusNotFound)
		case len(result.ValidationErrors) > 0:
			c.JSON(http.StatusUnprocessableEntity, result.ValidationErrors)
		default:
			c.String(http.StatusInternalServerError, constant.SysError)
		}
		return
	}
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": *account.Username + "-" + target + "." + workbench.Extensions[target],
	}))
	c.Header("profile-update-interval", "12")
	c.Header("subscription-userinfo", info)
	c.Data(http.StatusOK, result.MediaType+"; charset=utf-8", []byte(result.Content))
}

func exportAccount(c *gin.Context) (*uint, *string, bool) {
	accountVo := service.GetCurrentAccount(c)
	if accountVo == nil {
		return nil, nil, false
	}
	if idStr := c.Query("id"); idStr != "" {
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil || id == 0 {
			vo.Fail(constant.ValidateFailed, c)
			return nil, nil, false
		}
		accountId := uint(id)
		if accountId != accountVo.Id && !util.IsAdmin(accountVo.Roles) {
			vo.Fail(constant.ForbiddenError, c)
			return nil, nil, false
		}
		if accountId == accountVo.Id {
			return &accountId, &accountVo.Username, true
		}
		return &accountId, nil, true
	}
	return &accountVo.Id, &accountVo.Username, true
}

func buildSubscribePath(password, client, template string) string {
	path := "/api/auth/subscribe/" + base64.RawURLEncoding.EncodeToString([]byte(password))
	if client == "auto" {
		return path
	}
	target, _ := service.SubscriptionTarget("", "", client, template, "")
	return path + "/" + target
}

func validExportSelection(client, template string) bool {
	for _, option := range service.ExportOptions() {
		if option.Id == strings.ToLower(client) {
			for _, candidate := range option.Templates {
				if candidate.Id == template {
					return true
				}
			}
		}
	}
	return false
}
