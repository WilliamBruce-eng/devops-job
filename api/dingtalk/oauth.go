package dingtalk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"job/api"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func GetSsoUserInfo(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		errno.Abort(v.ErrBind, errors.New("参数code不能为空"), c)
		return
	}

	accessToken, err := api.GetDingtalkAccessToken()
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("获取钉钉access_token出错："+err.Error()), c)
		return
	}
	fmt.Println("access_token", tea.StringValue(accessToken))

	url := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/user/getuserinfo?access_token=%s&code=%s", tea.StringValue(accessToken), code)
	reqData, _ := http.NewRequest("POST", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resData, err := client.Do(reqData)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		Result  struct {
			Name   string `json:"name"`
			Userid string `json:"userid"`
		} `json:"result"`
		RequestId string `json:"request_id"`
	}
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	c.JSON(http.StatusOK, response)
}
