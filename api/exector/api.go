package exector

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"strings"
	"time"
)

var (
	// 服务地址
	SERVER = "http://localhost:9006"
	// http连接超时时间
	connectTimeout = 5 * time.Second
)

type httpResponse struct {
	StatusCode int         `json:"status_code"`
	Code       int         `json:"code"`
	Data       interface{} `json:"data"`
	Message    string      `json:"message"`
	Detail     string      `json:"detail"`
}

func newClient() *http.Client {
	client := &http.Client{
		Timeout: connectTimeout,
		Transport: &http.Transport{
			Dial: (&net.Dialer{
				Timeout: 10 * time.Second,
			}).Dial,
			IdleConnTimeout:       10 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
		},
	}

	return client
}

func NewRequest(cfg map[string]interface{}, input []map[string]interface{}, output map[string]struct{ Field string }) (responseData interface{}, err error) {
	method := cfg["method"].(string)
	url := cfg["url"].(string)
	// URL变量替换
	for _, params := range input {
		url = strings.Replace(url, fmt.Sprintf("{%s}", params["key"]), fmt.Sprint(params["value"]), -1)
	}

	// 请求参数处理
	data := []byte(nil)
	switch strings.ToUpper(method) {
	case "POST", "PUT", "PATCH":
		// 请求body
		var m = make(map[string]interface{})
		for _, params := range input {
			m[params["key"].(string)] = params["value"]
		}
		data, _ = json.Marshal(m)
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(data))
	if err != nil {
		return
	}

	// Set headers
	req.Header.Add("Content-Type", "application/json")

	// Add cookie to request
	cookie := http.Cookie{Name: "User-Token", Value: cfg["token"].(string)}
	req.AddCookie(&cookie)

	client := newClient()
	res, err := client.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return
	}
	var b map[string]interface{}
	json.Unmarshal(body, &b)

	// 返回body结构
	var bs struct {
		FormDesc map[string]struct {
			Field string
		}
	}
	s, _ := json.Marshal(cfg["dataStruct"])
	json.Unmarshal(s, &bs)

	// 返回body数据
	var rbd = make(map[string]interface{})
	for _, v := range bs.FormDesc {
		rbd[v.Field] = b[v.Field]
	}

	// 返回数据
	var resData interface{}
	dataPaths := strings.Split(cfg["dataPath"].(string), ".")
	if len(dataPaths) > 0 {
		resData = rbd[dataPaths[0]]
	}
	if len(dataPaths) > 1 {
		resData1, _ := json.Marshal(resData)
		var resData2 map[string]interface{}
		json.Unmarshal(resData1, &resData2)
		resData = resData2[dataPaths[1]]
	}
	resByte, _ := json.Marshal(resData)
	if cfg["dataType"].(string) == "object" {
		var d map[string]interface{}
		json.Unmarshal(resByte, &d)
		var rdm = make(map[string]interface{})
		for _, v := range output {
			rdm[v.Field] = d[v.Field]
		}
		responseData = rdm
	} else {
		var dl []map[string]interface{}
		json.Unmarshal(resByte, &dl)
		var rdl = make([]map[string]interface{}, 0)
		for _, d := range dl {
			var rd = make(map[string]interface{})
			for _, v := range output {
				rd[v.Field] = d[v.Field]
			}
			rdl = append(rdl, rd)
		}
		responseData = rdl
	}

	return responseData, nil
}
