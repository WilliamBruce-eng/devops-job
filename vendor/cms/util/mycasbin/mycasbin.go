package mycasbin

import (
	"database/sql"
	"runtime"
	"time"

	adapter "github.com/Blank-Xu/sql-adapter"
	"github.com/casbin/casbin"
	"github.com/casbin/casbin/model"
	_ "github.com/lib/pq"
)

func finalizer(db *sql.DB) error {
	if err := db.Close(); err != nil {
		return err
	}
	return nil
}

func New() (*casbin.Enforcer, error) {
	// connect to the database first.
	db, err := sql.Open("postgres", "user=cms password=cLaj8dEq9cyB host=127.0.0.1 port=5432 dbname=cms sslmode=disable")
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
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
		return nil, err
	}

	/*
		[√] p api-id domain url method               // a1, domain, url, method

		[√] g menu-id, api-id, domain                // m1, a1, domain
		[√] g sRole, menu-id, domain [包含菜单和按钮]  // sRole, m1, domain
		[√] g ROLE-ID, sRole, domain                 // r1, sRole, domain

		[√] g2 user-id, ROLE-ID    // u1, r1
		[√] g2 group-id, ROLE-ID   // g1, r1
		[√] g2 user-id, group-id   // u1, g1
		[-] g2 ROLE-ID, ROLE-ID    // r1, r2

		m := model.NewModel()
		m.AddDef("r", "r", "sub, dom, obj, act")
		m.AddDef("p", "p", "sub, dom, obj, act")
		m.AddDef("g", "g", "_, _, _")
		m.AddDef("g", "g2", "_, _")
		m.AddDef("e", "e", "some(where (p.eft == allow))")
		m.AddDef("m", "m", "g(r.sub, p.sub, r.dom) && r.dom == p.dom && keyMatch2(r.obj, p.obj) && keyMatch2(r.act, p.act) || r.sub == 'superAdmin'")
	*/

	/*
		[√] p api-id, path, method        // a1, path, method

		[√] g menu-id, api-id 						// m1, a1
		[√] g web-id:role, menu-id 			  // 1:管理员, m1
		[√] g role-id, web-id:role 		  	// r1, 1:管理员
		[√] g username, role-id    				// username, r1
		[√] g group-id, role-id   				// g1, r1
		[√] g username, group-id  				// username, g1

		[?] g role-id, role-id    				// r1, r2
	*/
	m := model.NewModel()
	m.AddDef("r", "r", "sub, obj, act")
	m.AddDef("p", "p", "sub, obj, act")
	m.AddDef("g", "g", "_, _")
	m.AddDef("e", "e", "some(where (p.eft == allow))")
	m.AddDef("m", "m", "g(r.sub, p.sub) && keyMatch2(r.obj, p.obj) && r.act == p.act || r.sub == 'superAdmin'")

	e, err := casbin.NewEnforcer(m, a)
	if err != nil {
		return nil, err
	}

	return e, nil
}
