/*
Describe: Ansible Inventory
Author: xiangjing

使用说明：
1、创建inventory用户
create user inventory with password 'inventory';
2、赋权
grant select on cmdb_instances to inventory;
grant select on cmdb_instance_relations to inventory;
grant select on cmdb_model_relations to inventory;
3、查看用户权限
select * from information_schema.table_privileges where grantee = 'inventory';
*/

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"

	"Micro/plugin/logger"

	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

var (
	DBHost = "127.0.0.1"
	DBPort = 5432
	DBName = "cmdb"
	DBUser = "inventory"
	DBPass = "inventory"
)

type config struct {
	By      string `json:"by"`
	ModelId int    `json:"modelId"`
	IPType  string `json:"ipType"`

	IDs        []int `json:"ids"`
	Attributes []struct {
		Key   string      `json:"key"`
		Value interface{} `json:"value"`
	} `json:"attributes"`
	Relations []int `json:"relations"`
}

type row struct {
	IP string `json:"ip"`
}

type vars struct {
	AnsibleUser string `json:"ansible_user"`
}

type meta struct {
	Hostvars map[string]vars `json:"hostvars"`
}

type inventory struct {
	All  []string `json:"all"`
	Meta meta     `json:"_meta"`
}

func newConfig(file string) (cfg config, err error) {
	data, err := ioutil.ReadFile(file)
	if err != nil {
		return
	}

	err = json.Unmarshal(data, &cfg)

	return
}

func newDB() (db *gorm.DB, err error) {
	db, err = gorm.Open(
		"postgres",
		fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=disable",
			DBHost, DBPort, DBName, DBUser, DBPass),
	)
	if err != nil {
		logger.Fatalf("Database connection failed.", logrus.Fields{
			"err": err,
		})
	}

	return
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Error: 未指定配置文件")
		fmt.Println("Example: ./inventory config.json")
		return
	}

	// 配置文件及路径
	file := os.Args[1]

	// 解析配置
	cfg, err := newConfig(file)
	if err != nil {
		return
	}

	// 初始化数据库
	db, err := newDB()
	if err != nil {
		return
	}

	var rows []row
	switch strings.ToLower(cfg.By) {
	case "id":
		rows = _get_instances_by_id(db, cfg)

	case "attribute":
		rows = _get_instances_by_attribute(db, cfg)

	case "relation":
		rows = _get_instances_by_relation(db, cfg)
	}

	_populate(rows)
}

// 实例ID
func _get_instances_by_id(db *gorm.DB, cfg config) (rows []row) {
	var sql = "select meta->>? as ip from cmdb_instances where id in (?)"
	db.Raw(sql, cfg.IPType, cfg.IDs).Scan(&rows)

	return
}

// 实例属性
func _get_instances_by_attribute(db *gorm.DB, cfg config) (rows []row) {
	var where []string
	for _, attr := range cfg.Attributes {
		where = append(where, fmt.Sprintf("meta->>'%s' = '%s'", attr.Key, fmt.Sprint(attr.Value)))
	}
	var sql = "select meta->>? as ip from cmdb_instances where model_id = ? and " + strings.Join(where, " and ")
	db.Debug().Raw(sql, cfg.IPType, cfg.ModelId).Scan(&rows)

	return
}

// 关联关系
func _get_instances_by_relation(db *gorm.DB, cfg config) (rows []row) {
	sql := `with recursive r as (
		select ir.source, ir.target, concat(ir.source,',',ir.target) as ipath, concat(mr.source,',',mr.target) as mpath 
		from cmdb_instance_relations ir, cmdb_model_relations mr where ir.relation = mr.id
		union
		select k.source, k.target, concat(r.ipath,',',k.target) as ipath, concat(r.mpath,',',mr.target) as mpath
		from cmdb_instance_relations k, r, cmdb_model_relations mr where k.source = r.target and k.relation = mr.id
	) select ipath,mpath from r`
	var res []struct {
		Ipath string `json:"ipath"` // 实例id路径
		Mpath string `json:"mpath"` // 模型id路径
	}
	db.Raw(sql).Scan(&res)

	var ids []string
	var exists = make(map[string]bool)
	for _, re := range res {
		mids := strings.Split(re.Mpath, ",")
		if index := indexOf(mids, strconv.Itoa(cfg.ModelId)); index > -1 {
			iids := strings.Split(re.Ipath, ",")
			for _, id := range cfg.Relations {
				if indexOf(iids, strconv.Itoa(id)) > -1 {
					iid := iids[index]
					if _, ok := exists[iid]; !ok {
						ids = append(ids, iid)
						exists[iid] = true
					}
				}
			}
		}
	}
	sql = "select meta->>? as ip from cmdb_instances where id in (?)"
	db.Raw(sql, cfg.IPType, ids).Scan(&rows)

	return
}

// 结果格式化
func _populate(rows []row) {
	var ips []string
	var hostvars = make(map[string]vars)
	for _, r := range rows {
		ips = append(ips, r.IP)
		hostvars[r.IP] = vars{
			AnsibleUser: "cmdb",
		}
	}
	hosts := inventory{
		All: ips,
		Meta: meta{
			Hostvars: hostvars,
		},
	}
	b, _ := json.Marshal(hosts)

	var out bytes.Buffer
	json.Indent(&out, b, "", "\t")
	out.WriteTo(os.Stdout)
}

func indexOf(arr []string, x string) int {
	for index, s := range arr {
		if s == x {
			return index
		}
	}

	return -1
}
