package middleware

import (
	"errors"
	"time"

	"Micro/plugin/errno"
	"Micro/v"

	"github.com/codegangsta/cli"
	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
)

func RateLimit(cli *cli.Context) gin.HandlerFunc {
	return func(c *gin.Context) {
		lmt := tollbooth.NewLimiter(cli.Float64("rate-limit"),
			&limiter.ExpirableOptions{DefaultExpirationTTL: time.Hour})
		lmt.SetIPLookups([]string{"RemoteAddr"})
		// lmt.SetMethods([]string{"GET", "POST", "PUT", "DELETE"})
		httpErr := tollbooth.LimitByRequest(lmt, c.Writer, c.Request)
		// logger.Debug(httpErr)
		// logger.Debug(cli.Float64("rate-limit"))
		if httpErr != nil {
			errno.Abort(v.ErrRateLimit, errors.New(httpErr.Message), c)
		}
	}
}
