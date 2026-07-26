package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/HugoXH/kubesage/pkg/version"
)

// Version 返回构建版本信息。
func Version(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version":   version.Version,
		"build":     version.BuildTime,
		"go":        version.GoVersion(),
	})
}
