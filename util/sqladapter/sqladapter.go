package main

import (
	"database/sql"
	"fmt"
	"log"
	"runtime"
	"time"

	adapter "github.com/Blank-Xu/sql-adapter"
	"github.com/casbin/casbin"
	"github.com/casbin/casbin/model"
	_ "github.com/lib/pq"
)

func finalizer(db *sql.DB) {
	err := db.Close()
	if err != nil {
		panic(err)
	}
}

func main() {
	// connect to the database first.
	db, err := sql.Open("postgres", "user=servyou password=servyou host=127.0.0.1 port=5432 dbname=devops sslmode=disable")
	if err != nil {
		panic(err)
	}
	if err = db.Ping(); err != nil {
		panic(err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Minute * 10)

	// need to control by user, not the package
	runtime.SetFinalizer(db, finalizer)

	// Initialize an adapter and use it in a Casbin enforcer:
	// The default table name is "casbin_rule".
	// If it doesn't exist, the adapter will create it automatically.
	a, err := adapter.NewAdapter(db, "postgres", "casbin_rules")
	if err != nil {
		panic(err)
	}

	m := model.NewModel()
	m.AddDef("r", "r", "sub, dom, obj, act")
	m.AddDef("p", "p", "sub, dom, obj, act")
	m.AddDef("g", "g", "_, _, _")
	m.AddDef("e", "e", "some(where (p.eft == allow))")
	m.AddDef("m", "m", "g(r.sub, p.sub, r.dom) && r.dom == p.dom && keyMatch2(r.obj, p.obj) && keyMatch2(r.act, p.act) || r.sub == 'superAdmin'")

	e, err := casbin.NewEnforcer(m, a)
	if err != nil {
		panic(err)
	}

	// Modify the policy.
	e.AddNamedPolicy("p", "admin", "dom1", "*", "*")
	e.AddNamedPolicy("p", "admin", "dom2", "data2", "read")
	e.AddNamedPolicy("p", "admin", "dom3", "data3", "write")
	e.AddGroupingPolicy("alice", "admin", "dom1")
	// e.RemovePolicy("admin", "dom1", "data1", "read")

	// Save the policy back to DB.
	if err = e.SavePolicy(); err != nil {
		log.Println("SavePolicy failed, err: ", err)
	}

	// Load the policy from DB.
	if err = e.LoadPolicy(); err != nil {
		log.Println("LoadPolicy failed, err: ", err)
	}

	// Check the permission.
	has, err := e.Enforce("alice", "dom1", "data2", "read")
	if err != nil {
		log.Println("Enforce failed, err: ", err)
	}
	if has {
		log.Println("have permission")
	} else {
		log.Println("no permission")
	}

	// 获取当前策略中显示的主题列表
	allSubjects := e.GetAllSubjects()
	fmt.Println("获取当前策略中显示的主题列表", allSubjects)
	// 获取当前命名策略中显示的主题列表
	allNamedSubjects := e.GetAllNamedSubjects("p")
	fmt.Println("获取当前命名策略中显示的主题列表", allNamedSubjects)
	// 获取当前策略中显示的对象列表
	allObjects := e.GetAllObjects()
	fmt.Println("获取当前策略中显示的对象列表", allObjects)
	// 获取当前命名策略中显示的对象列表
	allNamedObjects := e.GetAllNamedObjects("p")
	fmt.Println("获取当前命名策略中显示的对象列表", allNamedObjects)
	// 获取当前策略中显示的操作列表
	allActions := e.GetAllActions()
	fmt.Println("获取当前策略中显示的操作列表", allActions)
	// 获取当前命名策略中显示的操作列表
	allNamedActions := e.GetAllNamedActions("p")
	fmt.Println("获取当前命名策略中显示的操作列表", allNamedActions)
	// 获取当前策略中显示的角色列表
	allRoles := e.GetAllRoles()
	fmt.Println("获取当前策略中显示的角色列表", allRoles)
	// 获取当前命名策略中显示的角色列表
	allNamedRoles := e.GetAllNamedRoles("g")
	fmt.Println("获取当前命名策略中显示的角色列表", allNamedRoles)
	// 获取策略中的所有授权规则
	policy := e.GetPolicy()
	fmt.Println("获取策略中的所有授权规则", policy)
	// 获取策略中的所有授权规则，可以指定字段筛选器
	filteredPolicy := e.GetFilteredPolicy(0, "alice")
	fmt.Println("获取策略中的所有授权规则，可以指定字段筛选器", filteredPolicy)
	// 获取命名策略中的所有授权规则
	namedPolicy := e.GetNamedPolicy("p")
	fmt.Println("获取命名策略中的所有授权规则", namedPolicy)
	// 获取命名策略中的所有授权规则，可以指定字段过滤器
	filteredNamedPolicy := e.GetFilteredNamedPolicy("p", 0, "admin")
	fmt.Println("获取命名策略中的所有授权规则，可以指定字段过滤器", filteredNamedPolicy)
	// 获取策略中的所有角色继承规则
	groupingPolicy := e.GetGroupingPolicy()
	fmt.Println("获取策略中的所有角色继承规则", groupingPolicy)
	// 获取策略中的所有角色继承规则，可以指定字段筛选器
	filteredGroupingPolicy := e.GetFilteredGroupingPolicy(0, "alice")
	fmt.Println("获取策略中的所有角色继承规则，可以指定字段筛选器", filteredGroupingPolicy)
}
