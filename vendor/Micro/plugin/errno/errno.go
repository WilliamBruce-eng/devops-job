package errno

import (
	"os"
	"runtime"
	"strings"

	"github.com/gin-gonic/gin"
)

var ErrData map[string]Error

type Error struct {
	Code       string            `json:"code"`
	StatusCode int               `json:"status_code"`
	Message    map[string]string `json:"message"`
}

// Err represents an error.
type Err struct {
	StatusCode int    `json:"status_code"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

// Err represents an error, `Code`, `File`, `Line`, `Func` will be automatically filled.
type ErrLog struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Func    string `json:"func"`
}

// Error returns the error message.
func (e *Err) Error() string {
	return e.Message
}

func (e *ErrLog) Error() string {
	return e.Message
}

// Fill the error struct with the detail error information.
func Fill(e *ErrLog) *ErrLog {
	// Fill the error occurred path, line, code.
	pc, fn, line, _ := runtime.Caller(2)
	e.File = strings.Replace(fn, os.Getenv("GOPATH")+"/src/", "", -1)
	e.Line = line
	f := runtime.FuncForPC(pc).Name()
	e.Func = strings.Split(f, ".")[1] + "()"
	return e
}

// Abort the current request with the specified error code.
func Abort(d *Error, err error, c *gin.Context) {
	langauge, _ := c.Get("language")
	lang := langauge.(string)
	// 初始化
	e := &Err{
		StatusCode: d.StatusCode,
		Code:       d.Code,
	}
	eLog := &ErrLog{
		Code:    d.Code,
		Message: d.Message[lang],
	}

	// 判断是否有错误信息
	if err == nil {
		e.Message = d.Message[lang]
	} else {
		e.Message = err.Error()
		eLog.Detail = err.Error()
	}

	c.Error(Fill(eLog))
	c.AbortWithStatusJSON(e.StatusCode, e)
}
