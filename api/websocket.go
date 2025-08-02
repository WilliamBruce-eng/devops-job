package api

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/v"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upGrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type wsMessage struct {
	CMD string `json:"cmd"`
}

func WebSocket(c *gin.Context) {
	ws, err := upGrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	defer ws.Close()

	for {
		// 读取ws中的数据
		var m wsMessage
		if err := ws.ReadJSON(&m); err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			break
		}

		args := strings.Split(m.CMD, " ")
		cmd := exec.Command(args[0], args[1:]...)

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			break
		}

		err = cmd.Start()
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			break
		}

		reader := bufio.NewReader(stdout)
		// var OUTPUT bool = false
		// 文件内容（可变大小的字节缓冲）
		var buffer bytes.Buffer
		// 实时循环读取输出流中的一行内容
		for {
			line, err := reader.ReadString('\n')
			// 内容读取结束
			if err == io.EOF {
				if err = ws.WriteMessage(websocket.CloseMessage, []byte{}); err != nil {
					errno.Abort(v.ErrDatabase, err, c)
				}
				break
			}

			// 写入ws数据
			if err = ws.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
				errno.Abort(v.ErrDatabase, err, c)
			}

			// 追加内容到buffer
			buffer.WriteString(line)

			time.Sleep(time.Millisecond * 17)
		}

		cmd.Wait()
	}
	c.Status(200)
}
