package gitlab

import (
	"errors"
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"

	"github.com/gin-gonic/gin"
	gogitlab "github.com/xanzy/go-gitlab"
)

type branchResult struct {
	BranchNames []string
}

func GetBranches(c *gin.Context) {
	pid := c.Query("pid")
	if pid == "" {
		errno.Abort(v.ErrBind, errors.New("参数pid不能为空"), c)
		return
	}

	client, err := createGitlabClient()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	r := &branchResult{}
	if err := r.listBranches(client, pid, 1); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": r.BranchNames,
		},
		"message": "OK",
	})
}

func (r *branchResult) listBranches(client *gogitlab.Client, pid string, page int) (err error) {
	opts := &gogitlab.ListBranchesOptions{
		ListOptions: gogitlab.ListOptions{
			Page:    page,
			PerPage: 100,
		},
	}
	branches, response, err := client.Branches.ListBranches(pid, opts, nil)
	if err != nil {
		err = errors.New("调用client.Branches.ListBranches()出错：" + err.Error())
		return
	}
	for _, branch := range branches {
		r.BranchNames = append(r.BranchNames, branch.Name)
	}

	if response.NextPage != 0 {
		if err = r.listBranches(client, pid, page+1); err != nil {
			return
		}
	}

	return
}
