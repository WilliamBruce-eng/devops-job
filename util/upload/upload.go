package upload

import (
	"bytes"
	"encoding/xml"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SVG图标地址
// const SvgIconPath = "web/static/icons/svg/"
const SvgIconPath = "/opt/devops/web/devops/public/static/icons/svg/"

func UploadFile(c *gin.Context) (name, path string, header *multipart.FileHeader, err error) {
	// 获取文件头
	content, header, err := c.Request.FormFile("file")
	if err != nil {
		c.String(http.StatusBadRequest, "请求失败")
		return
	}

	// 及时关闭文件，避免内存泄漏
	if content != nil {
		defer content.Close()
	}

	type pathXml struct {
		D string `xml:"d,attr"`
	}

	type svgXml struct {
		Path []pathXml `xml:"path"`
	}

	buf := bytes.NewBuffer(nil)
	if _, err := io.Copy(buf, content); err != nil {
		return "", "", header, err
	}

	var svg svgXml
	err = xml.Unmarshal(buf.Bytes(), &svg)
	if err != nil {
		return
	}

	var bt bytes.Buffer
	for _, p := range svg.Path {
		bt.WriteString(p.D)
	}

	name = strings.Replace(header.Filename, ".svg", "", 1)

	return name, bt.String(), header, err
}

func SaveFile(c *gin.Context, header *multipart.FileHeader) (err error) {
	// 获取文件名
	fileName := SvgIconPath + header.Filename
	// 保存文件到服务器本地
	// SaveUploadedFile(文件头，保存路径)
	err = c.SaveUploadedFile(header, fileName)

	return
}
