package stats

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"job/orm"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	cmdbServe = "http://127.0.0.1:8888"
)

func StatCICD(c *gin.Context) {
	key := c.Param("key")
	buildMode := c.DefaultQuery("build_mode", "")

	var wheres []string
	if buildMode == "manual" {
		wheres = append(wheres, "build_mode = 'manual'")
	} else if buildMode == "webhook" {
		wheres = append(wheres, "build_mode != 'manual'")
	}
	var where string
	if len(wheres) > 0 {
		where = "where " + strings.Join(wheres, " and ")
	}

	if key == "summary" {
		statSummaryByBusinessDomain(c, where)
	} else if key == "trend" {
		statByTrend(c)
	} else {
		start := c.DefaultQuery("start", "")
		end := c.DefaultQuery("end", "")
		appCodes := c.DefaultQuery("app_codes", "")

		if start != "" && end != "" {
			wheres = append(wheres, fmt.Sprintf("start_time between '%s' and '%s'", start, end))
		}
		if appCodes != "" {
			wheres = append(wheres, fmt.Sprintf("app_code in ('%s')", appCodes))
		}

		if len(wheres) > 0 {
			where = "where " + strings.Join(wheres, " and ")
		}

		switch key {
		case "status":
			statByStatus(c, where)
		case "duration":
			statByDuration(c, where)
		}
	}
}

/*
	统计业务域发布次数

	key_1647844085859：业务域名称
	key_1597717353086：app_code
*/
func statSummaryByBusinessDomain(c *gin.Context, where string) {
	url := fmt.Sprintf("%s/v1/openapi/instances?model_key=business_domain&fields=app_info.key_1597717353086", cmdbServe)
	reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resData, err := client.Do(reqData)
	if err != nil {
		logger.Errorf("发送http请求失败！", logrus.Fields{
			"err": err,
		})
		errno.Abort(v.ErrBind, errors.New("发送http请求失败："+err.Error()), c)
		return
	}
	defer resData.Body.Close()

	var response struct {
		Data struct {
			Items []struct {
				ID      int    `json:"id"`
				Name    string `json:"key_1647844085859"`
				AppInfo []struct {
					ID      int    `json:"id"`
					AppCode string `json:"key_1597717353086"`
				} `json:"app_info"`
			} `json:"items"`
		} `json:"data"`
	}
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		errno.Abort(v.ErrBind, errors.New("接口返回数据序列化失败："+err.Error()), c)
		return
	}

	// 统计
	var rows []struct {
		AppCode string `json:"app_code"`
		Count   int    `json:"count"`
	}
	var sql = fmt.Sprintf("select app_code,count(*) as count from job_jenkins_builds %s group by app_code", where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type info struct {
		AppCodes []string `json:"app_codes"`
		Count    int      `json:"count"`
	}
	domainAppCodes := make(map[string][]string)
	domainDeployCount := make(map[string]int)
	domains := make(map[string]map[string]interface{})
	mapping := make(map[string]string)

	// 业务应用与业务域映射关系
	for _, item := range response.Data.Items {
		if item.Name == "效能平台" {
			continue
		}
		if _, ok := domains[item.Name]; !ok {
			domains[item.Name] = map[string]interface{}{}
		}
		for _, child := range item.AppInfo {
			domainAppCodes[item.Name] = append(domainAppCodes[item.Name], child.AppCode)
			mapping[child.AppCode] = item.Name
		}
	}

	// 业务域发布次数统计
	for _, row := range rows {
		domainDeployCount[mapping[row.AppCode]] += row.Count
	}

	for k, v := range domains {
		v["app_codes"] = domainAppCodes[k]
		v["count"] = domainDeployCount[k]
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    domains,
		"message": "OK",
	})
}

/*
	统计业务应用发布趋势

	@param start 统计开始时间
	@param end 统计结束时间
	@param app_codes 业务域下业务应用列表
*/
func statByTrend(c *gin.Context) {
	start := c.DefaultQuery("start", "")
	end := c.DefaultQuery("end", "")
	buildMode := c.DefaultQuery("build_mode", "")
	appCodes := c.DefaultQuery("app_codes", "")

	si, _ := strconv.Atoi(start)
	ei, _ := strconv.Atoi(end)
	sDate := time.Unix(int64(si/1000), 0).Format("2006-01-02 15:04:05")
	eDate := time.Unix(int64(ei/1000), 0).Format("2006-01-02 15:04:05")

	var where string
	var wheres []string
	if buildMode == "manual" {
		wheres = append(wheres, "build_mode = 'manual'")
	} else if buildMode == "webhook" {
		wheres = append(wheres, "build_mode != 'manual'")
	}
	if appCodes != "" {
		wheres = append(wheres, fmt.Sprintf("app_code IN ('%s')", appCodes))
	}
	if len(wheres) > 0 {
		where = "AND " + strings.Join(wheres, " AND ")
	}

	var rows []struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}
	var sql = fmt.Sprintf(`SELECT a.date, COALESCE(b.count, 0) AS count from
			(
				SELECT to_char(b, 'YYYY-MM-DD') AS date
				FROM generate_series(to_timestamp('%s', 'YYYY-MM-DD hh24:mi:ss'), to_timestamp('%s', 'YYYY-MM-DD hh24:mi:ss'), '1 days') AS b
				GROUP BY date
			) AS a
			FULL OUTER JOIN
			(
				SELECT to_char(start_time, 'YYYY-MM-DD') AS date, count(*)
				FROM job_jenkins_builds
				WHERE start_time between '%s' and '%s' %s
				GROUP BY date
			) AS b
			ON a.date = b.date
			ORDER by a.date`, sDate, eDate, sDate, eDate, where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    rows,
		"message": "OK",
	})
}

/*
	基于状态统计
*/
func statByStatus(c *gin.Context, where string) {
	var rows []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	var sql = fmt.Sprintf(`select status,count(*) from job_jenkins_builds %s group by status order by count(*) desc`, where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    rows,
		"message": "OK",
	})
}

/*
	基于时长统计
*/
func statByDuration(c *gin.Context, where string) {
	var rows []struct {
		AppCode  string `json:"app_code"`
		AppName  string `json:"app_name"`
		Count    int    `json:"count"`
		Duration int    `json:"duration"`
	}
	var sql = fmt.Sprintf(`select app_code,app_name,count(*),CAST(SUM(duration)/COUNT(*) as DECIMAL(18,0)) as duration 
		from job_jenkins_builds %s group by app_code,app_name order by duration desc`, where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    rows,
		"message": "OK",
	})
}
