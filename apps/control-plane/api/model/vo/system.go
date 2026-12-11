package vo

import "trojan-panel/model"

type SystemVo struct {
	Id                          uint `json:"id" redis:"id"`
	RegisterEnable              uint `json:"registerEnable" redis:"registerEnable"`
	RegisterQuota               int  `json:"registerQuota" redis:"registerQuota"`
	RegisterExpireDays          uint `json:"registerExpireDays" redis:"registerExpireDays"`
	ResetDownloadAndUploadMonth uint `json:"resetDownloadAndUploadMonth" redis:"resetDownloadAndUploadMonth"`
	TrafficRankEnable           uint `json:"trafficRankEnable" redis:"trafficRankEnable"`
	CaptchaEnable               uint `json:"captchaEnable" redis:"captchaEnable"`

	ExpireWarnEnable uint   `json:"expireWarnEnable" redis:"expireWarnEnable"`
	ExpireWarnDay    uint   `json:"expireWarnDay" redis:"expireWarnDay"`
	EmailEnable      uint   `json:"emailEnable"`
	EmailHost        string `json:"emailHost" redis:"emailHost"`
	EmailPort        uint   `json:"emailPort" redis:"emailPort"`
	EmailUsername    string `json:"emailUsername" redis:"emailUsername"`
	EmailPassword    string `json:"emailPassword" redis:"emailPassword"`

	SystemName   string `json:"systemName" redis:"systemName"`
	XrayTemplate string `json:"xrayTemplate" redis:"xrayTemplate"`

	TemplateLibrary model.TemplateLibrary `json:"templateLibrary"`
}

type ClientTemplateVo struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type ClientExportOptionVo struct {
	Id        string             `json:"id"`
	Name      string             `json:"name"`
	Templates []ClientTemplateVo `json:"templates"`
	Formats   []string           `json:"formats"`
}

type SettingVo struct {
	RegisterEnable     uint   `json:"registerEnable"`
	RegisterQuota      int    `json:"registerQuota"`
	RegisterExpireDays uint   `json:"registerExpireDays"`
	TrafficRankEnable  uint   `json:"trafficRankEnable"`
	CaptchaEnable      uint   `json:"captchaEnable" redis:"captchaEnable"`
	EmailEnable        uint   `json:"emailEnable"`
	SystemName         string `json:"systemName" redis:"systemName"`
}
