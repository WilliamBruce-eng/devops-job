package stats

import (
	"encoding/json"
	"fmt"
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"job/model"
	"job/orm"

	"github.com/gin-gonic/gin"
)

type column struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type ranking struct {
	Name    string          `json:"name"`
	Title   string          `json:"title"`
	Columns []column        `json:"columns"`
	Data    json.RawMessage `json:"data"`
}

func StatCICDRanking(c *gin.Context) {
	size := c.DefaultQuery("size", "10")

	// 获取积分规则
	var m model.CicdPointsRule
	if err := orm.DB.First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var rule struct {
		Type     map[string]int `json:"type"`
		Priority map[string]int `json:"priority"`
	}
	json.Unmarshal(m.Config, &rule)

	type row struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}

	/* 代码REVIEW积分 */
	var integrals []row
	var sql = fmt.Sprintf(`select reviewer as name,
		SUM((CASE WHEN issue->>'type' = '10100' THEN %d WHEN issue->>'type' = '10005' THEN %d ELSE 0 END) *
		(CASE WHEN issue->>'priority' = '1' THEN %d WHEN issue->>'priority' = '2' THEN %d WHEN issue->>'priority' = '3' 
		THEN %d WHEN issue->>'priority' = '4' THEN %d WHEN issue->>'priority' = '5' THEN %d ELSE 0 END)) as count 
		from job_cicd_code_reviews group by name order by count desc limit %s`, rule.Type["10100"], rule.Type["10005"],
		rule.Priority["1"], rule.Priority["2"], rule.Priority["3"], rule.Priority["4"], rule.Priority["5"], size)
	if err := orm.DB.Raw(sql).Scan(&integrals).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var r1 = ranking{
		Name:  "review_integral",
		Title: "REIVEW积分达人",
	}
	r1.Columns = append(r1.Columns, column{
		Value: "name",
		Label: "Reviewer",
	})
	r1.Columns = append(r1.Columns, column{
		Value: "count",
		Label: "积分",
	})
	r1.Data, _ = json.Marshal(integrals)

	/* 代码REVIEW次数 */
	var numbers []row
	sql = fmt.Sprintf(`select reviewer as name,count(*) as count from job_cicd_code_reviews 
		group by name order by count desc limit %s`, size)
	if err := orm.DB.Raw(sql).Scan(&numbers).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var r2 = ranking{
		Name:  "review_number",
		Title: "REIVEW次数达人",
	}
	r2.Columns = append(r2.Columns, column{
		Value: "name",
		Label: "Reviewer",
	})
	r2.Columns = append(r2.Columns, column{
		Value: "count",
		Label: "次数",
	})
	r2.Data, _ = json.Marshal(numbers)

	/* 代码REVIEW应用 */
	var apps []row
	sql = fmt.Sprintf(`select replace(split_part(url, '/-/', 1), 'http://gitlab.boulderaitech.com/', '') as name,count(*) as count 
		from job_cicd_code_reviews group by name order by count desc limit %s`, size)
	if err := orm.DB.Raw(sql).Scan(&apps).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var r3 = ranking{
		Name:  "review_app",
		Title: "REIVEW应用次数",
	}
	r3.Columns = append(r3.Columns, column{
		Value: "name",
		Label: "应用",
	})
	r3.Columns = append(r3.Columns, column{
		Value: "count",
		Label: "次数",
	})
	r3.Data, _ = json.Marshal(apps)

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": []interface{}{r1, r2, r3},
		},
		"message": "OK",
	})
}
