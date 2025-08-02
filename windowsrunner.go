// +build windows

// windows下不支持endless，所以要区别对待，平台差异化编译
package main

import (
	"Micro/plugin/logger"
	"github.com/codegangsta/cli"
	"github.com/gin-gonic/gin"
)

func init() {
	runner = WindowsRuner{}
}

type WindowsRuner struct {
}

func (windows WindowsRuner) Run(c *cli.Context, g *gin.Engine) error {
	logger.Info("Gin started directly on windows, no endless support")
	return g.Run(c.String("addr"))
}
