package main

import (
	"crypto/tls"
	"errors"
	"net/http"
	"strings"
	"time"

	"Micro/middleware"
	"Micro/plugin/logger"
	cicdJob "job/api/cicd/jobrunner"
	projectJob "job/api/project/jobrunner"
	"job/orm"
	"job/router"

	"github.com/codegangsta/cli"
	"github.com/gin-gonic/gin"
)

// server runs the server.
func server(c *cli.Context, started chan bool) error {
	// `deployed` will be closed when the router is deployed.
	deployed := make(chan bool)
	// `replayed` will be closed after the events are all replayed.
	// replayed := make(chan bool)

	// Debug mode.
	if strings.ToUpper(c.String("log-level")) != "DEBUG" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize the logger.
	logger.Init(c)
	// Create the Gin engine.
	g := gin.New()

	// Routes.
	router.Load(
		// Cores.
		g,
		// Database.
		orm.Database(c),
		orm.DatabaseJira(c),
		// Middlwares.
		middleware.Config(c),
		middleware.RateLimit(c),
		middleware.Logging(),
	)

	// Ping the server to make sure the router is working.
	go func() {
		if err := pingServer(c); err != nil {
			logger.Fatal("The router has no response, or it might took too long to start up.")
		}
		logger.Info("The router has been deployed successfully.")
		// Close the `deployed` channel to make it non-blocking.
		close(deployed)
		// Close the `started` channel to make it non-blocking.
		close(started)
	}()

	// Start to listening the incoming requests.
	//osType :=runtime.GOOS
	//if "windows" == osType {
	//	return g.Run(c.String("addr"))
	//}else{
	//	return runner.Run(c,g)
	//	//return endless.ListenAndServe(c.String("addr"), g)
	//}

	// 启动项目定时任务
	projectJob.Start()

	// 启动CICD定时任务
	cicdJob.Start()

	return runner.Run(c, g)
}

// pingServer pings the http server to make sure the router is working.
func pingServer(c *cli.Context) error {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   1 * time.Second,
	}
	for i := 0; i < c.Int("max-ping-count"); i++ {
		// Ping the server by sending a GET request to `/health`.
		resp, err := client.Get(c.String("url") + "/health")
		if err == nil && resp.StatusCode == 200 {
			return nil
		}

		// Sleep for a second to continue the next ping.
		logger.Info("Waiting for the router, retry in 1 second.")
		time.Sleep(1 * time.Second)
	}
	return errors.New("Cannot connect to the router.")
}
