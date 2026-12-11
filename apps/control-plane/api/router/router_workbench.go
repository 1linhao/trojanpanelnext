package router

import (
	"github.com/gin-gonic/gin"
	"trojan-panel/api"
)

func initRouterWorkbench(system *gin.RouterGroup) {
	workbench := system.Group("/router")
	workbench.GET("/bootstrap", api.RouterAdmin(api.RouterBootstrap))
	workbench.GET("/profile", api.RouterAdmin(api.RouterProfile))
	workbench.POST("/profile/save", api.RouterAdmin(api.RouterSaveProfile))
	workbench.POST("/profile/activate", api.RouterAdmin(api.RouterActivateProfile))
	workbench.POST("/profile/delete", api.RouterAdmin(api.RouterDeleteProfile))
	workbench.POST("/node/save", api.RouterAdmin(api.RouterSaveNode))
	workbench.POST("/node/delete", api.RouterAdmin(api.RouterDeleteNode))
	workbench.POST("/geoSource/save", api.RouterAdmin(api.RouterSaveGeo))
	workbench.POST("/geoSource/delete", api.RouterAdmin(api.RouterDeleteGeo))
	workbench.POST("/geoSource/sync", api.RouterAdmin(api.RouterSyncGeo))
	workbench.GET("/geoSource/tags", api.RouterAdmin(api.RouterGeoTags))
	workbench.POST("/importDae", api.RouterAdmin(api.RouterImportDAE))
	workbench.POST("/preview", api.RouterAdmin(api.RouterPreview))
	workbench.POST("/simulate", api.RouterAdmin(api.RouterSimulate))
}
