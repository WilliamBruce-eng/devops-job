package util

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math"
	"net/http"
	"strconv"
	"strings"
)

/*
字符串转为数组
参数：
s: 字符串
args: 是否去重（默认不去重），字符串分隔符（默认为","）

输入输出：
INPUT: "1,1,1,2,2,2,3,3,3"
OUTPUT: [1, 2, 3]
*/
func StringToArray(s string, args ...interface{}) (arr []int) {
	unique := false
	delimiter := ","
	sl := strings.Split(s, delimiter)

	// 判断是否指定去重标识
	if len(args) > 0 {
		unique = args[0].(bool)
	}
	// 判断是否指定分隔符
	if len(args) > 1 {
		delimiter = args[1].(string)
	}

	exist := make(map[string]bool)
	for _, id := range sl {
		if unique {
			// 去重
			if !exist[id] {
				i, _ := strconv.Atoi(id)
				arr = append(arr, i)
				exist[id] = true
			}
		} else {
			// 不去重
			i, _ := strconv.Atoi(id)
			arr = append(arr, i)
		}
	}

	return
}

func ArrayToString(ids []int) string {
	var sl []string
	for _, id := range ids {
		sl = append(sl, strconv.Itoa(id))
	}

	return strings.Join(sl, ",")
}

func GetLocation(ip string) string {
	if ip == "127.0.0.1" || ip == "localhost" {
		return "本地IP"
	}
	resp, err := http.Get("https://restapi.amap.com/v3/ip?ip=" + ip + "&key=3fabc36c20379fbb9300c79b19d5d05e")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	s, err := ioutil.ReadAll(resp.Body)

	m := make(map[string]string)
	if err := json.Unmarshal(s, &m); err != nil {
		fmt.Println("Umarshal failed:", err)
	}
	if m["province"] == "" {
		return "未知位置"
	}
	return m["province"] + "-" + m["city"]
}

/*
切片/数组分页

参数：
	page: 起始页
	pageSize: 每页数量
	total: 数组长度
返回：
	sliceStart: 切片起始位
	sliceEnd: 切片结束位
*/
func SlicePage(page, pageSize, total int) (sliceStart, sliceEnd int) {
	if pageSize > total {
		return 0, total
	}

	// 总页数
	pageCount := int(math.Ceil(float64(total) / float64(pageSize)))
	if page > pageCount {
		return 0, 0
	}
	sliceStart = page * pageSize
	sliceEnd = sliceStart + pageSize

	if sliceEnd > total {
		sliceEnd = total
	}

	return
}
