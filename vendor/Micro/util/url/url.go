package url

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Params struct {
	Where  string
	Fields string
	Order  string
	Offset int
	Limit  int
}

func GetParams(c *gin.Context) (p Params, err error) {
	// Order
	sort := c.DefaultQuery("sort", "-id")
	sorts := strings.Split(sort, ",")

	var vl []string
	for _, v := range sorts {
		if strings.Contains(v, ".") {
			vv := strings.Split(v, ".")
			v = vv[0] + "->'" + vv[1] + "'"
			if strings.HasPrefix(v, "-") {
				v = strings.Replace(v, "-", "", 1) + " DESC"
			}
		} else {
			// Bugfix: SQL注入
			v = "\"" + v + "\""
			if strings.HasPrefix(v, "\"-") {
				v = strings.Replace(v, "-", "", 1) + " DESC"
			}
		}
		vl = append(vl, v)
	}

	p.Order = strings.Join(vl, ",")

	// Limit & Offset
	pi, _ := c.Get("pagination_page")
	si, _ := c.Get("pagination_size")
	ps := pi.(string)
	ss := si.(string)
	page, _ := strconv.Atoi(c.DefaultQuery("page", ps))
	if page < 1 {
		page, _ = strconv.Atoi(ps)
	}
	size, _ := strconv.Atoi(c.DefaultQuery("size", ss))
	if size == -1 {
		// 返回全部数据
		p.Offset = 0
		p.Limit = -1
	} else {
		if size < 1 {
			size, _ = strconv.Atoi(ss)
		}

		p.Offset = (page - 1) * size
		p.Limit = size
	}

	// Where
	var filter []string
	var sep string = ","
	var condition string = " AND "
	query := c.DefaultQuery("query", "")
	if query != "" {
		if strings.Contains(query, ";") {
			sep = ";"
			condition = " OR "
		}
		for _, cond := range strings.Split(query, sep) {
			isLike := false
			isArray := false
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				kv = strings.SplitN(cond, "~", 2)
				if len(kv) != 2 {
					kv = strings.SplitN(cond, "^", 2)
					if len(kv) != 2 {
						err := errors.New("Error: invalid query key/value pair. (" + cond + ")")
						return p, err
					}
					isArray = true
				}
				isLike = true
			}
			fmt.Println("isArray", isArray)

			var fs string
			k, v := kv[0], kv[1]
			if strings.Contains(k, ".") {
				kl := strings.Split(k, ".")

				if isLike {
					ks := kl[0] + "->>'" + kl[1] + "' LIKE "
					fs = ks + "'%" + strings.Replace(v, "_", "\\_", -1) + "%'"
				} else {
					ks := kl[0] + "->>'" + kl[1] + "' = "

					if strings.Contains(v, "|") {
						vl := strings.Split(v, "|")
						var fl []string
						for _, val := range vl {
							fl = append(fl, ks+"'"+val+"'")
						}
						fls := strings.Join(fl, " OR ")
						fs = "(" + fls + ")"
					} else {
						fs = ks + "'" + v + "'"
					}
				}
			} else {
				if strings.Contains(v, "|") {
					vl := strings.Split(v, "|")
					vs := strings.Join(vl, "','")
					fs = k + " IN ('" + vs + "')"
				} else if strings.Contains(v, "+") {
					err := errors.New("Error: can't use '+' when the field type is not JSON. (" + cond + ")")
					return p, err
				} else {
					if isLike {
						fs = k + " LIKE '%" + strings.Replace(v, "_", "\\_", -1) + "%'"
					} else {
						fs = k + " = '" + v + "'"
					}
				}
			}

			filter = append(filter, fs)
		}
	}

	query_range := c.DefaultQuery("query_range", "")
	if query_range != "" {
		vl := strings.Split(query_range, ",")
		if len(vl) != 3 {
			err := errors.New("Error: invalid query_range within key,start,end. (" + query_range + ")")
			return p, err
		}

		key, start, end := vl[0], vl[1], vl[2]
		if strings.Contains(key, ".") {
			kl := strings.Split(key, ".")
			key = kl[0] + "->>'" + kl[1] + "'"
		}

		fs := key + " BETWEEN '" + start + "' AND '" + end + "'"
		filter = append(filter, fs)
	}

	// 关键字搜索(模糊匹配)
	search := c.DefaultQuery("search", "")
	if search != "" {
		if strings.Contains(search, ";") {
			sep = ";"
			condition = " OR "
		}
		for _, cond := range strings.Split(search, sep) {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				err := errors.New("Error: invalid query key/value pair. (" + cond + ")")
				return p, err
			}

			var fs string
			key, value := kv[0], kv[1]
			if strings.Contains(key, ".") {
				kl := strings.Split(key, ".")
				fs = kl[0] + "->>'" + kl[1] + "' LIKE " + "'%" + strings.Replace(value, "_", "\\_", -1) + "%'"
			} else {
				fs = key + " LIKE '%" + strings.Replace(value, "_", "\\_", -1) + "%'"
			}

			filter = append(filter, fs)
		}
	}

	p.Where = strings.Join(filter, condition)

	return
}
