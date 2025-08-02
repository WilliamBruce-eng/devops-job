package jwt

import (
	"errors"
	"strings"

	"Micro/plugin/errno"
	"Micro/v"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

func Token(c *gin.Context) {
	paths := []string{"login", "logout", "health", "/metrics", "/favicon.ico",
		"oauth2/token", "captcha", "qrcode", "/errors"}
	for _, path := range paths {
		if strings.HasSuffix(c.Request.URL.Path, path) || strings.Contains(c.Request.URL.Path, "openapi") {
			c.Next()
			return
		}
	}

	// 获取token
	var token string
	// 1.从cookie中获取token
	if cookie, err := c.Request.Cookie("User-Token"); err == nil {
		token = cookie.Value
	} else {
		// 2.从header中获取token
		token = c.Request.Header.Get("X-Token")
		if token == "" {
			// 3.从请求参数中获取token
			token = c.DefaultQuery("token", "")
			if token == "" {
				errno.Abort(v.ErrMissingAuthorization, errors.New("token不存在"), c)
				return
			}
		}
	}

	// Load the jwt secret from the gin config
	js, _ := c.Get("jwt-secret")
	secret := js.(string)

	// Parse the header to get the token part.
	parseToken(token, secret, c)
}

// secretFunc validates the secret format.
func secretFunc(secret string) jwt.Keyfunc {
	return func(token *jwt.Token) (interface{}, error) {
		// Make sure the `alg` is what we except.
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}

		return []byte(secret), nil
	}
}

// Parse validates the token with the specified secret,
// and returns the context if the token was valid.
func parseToken(tokenString string, secret string, c *gin.Context) {
	// Parse the token.
	token, err := jwt.Parse(tokenString, secretFunc(secret))

	// Parse error.
	if err != nil {
		if err.Error() == "Token is expired" {
			errno.Abort(v.ErrAccessTokenExpired, err, c)
		} else {
			errno.Abort(v.ErrTokenParse, err, c)
		}

		// Read the token if it's valid.
	} else if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// 判断是否为access_token
		tokenType := claims["type"].(string)
		if tokenType == "access_token" {
			// 在上下文中记录Token信息
			c.Set("token", tokenString)
			// 在上下文中记录用户信息
			c.Set("userid", int(claims["userid"].(float64)))
			c.Set("username", claims["username"].(string))
			c.Set("nickname", claims["nickname"].(string))
		} else {
			// Token is refresh_token
			errno.Abort(v.ErrTokenInvalid, err, c)
		}

		// Token is invalid.
	} else {
		errno.Abort(v.ErrTokenInvalid, nil, c)
	}
}
