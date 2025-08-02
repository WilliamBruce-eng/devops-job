// +build !windows

package main

import (
	"Micro/plugin/logger"
	"github.com/codegangsta/cli"
	"github.com/fvbock/endless"
	"github.com/gin-gonic/gin"
	"runtime"
)

func init() {
	runner = PosixRun{}
}

type PosixRun struct {
}

func (posix PosixRun) Run(c *cli.Context, g *gin.Engine) error {
	osType := runtime.GOOS
	logger.Info("Gin started by endless support on " + osType)
	return endless.ListenAndServe(c.String("addr"), g)
}
