package gitlab

import (
	"errors"
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"

	"github.com/gin-gonic/gin"
	gogitlab "github.com/xanzy/go-gitlab"
)

type userResult struct {
	Users []*gogitlab.User
}

func GetUsers(c *gin.Context) {
	search := c.Query("search")

	r := &userResult{}
	if err := r.ListGitlabUsers(search); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type user struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
		Name     string `json:"name"`
	}
	var users = []*user{}
	for _, u := range r.Users {
		if len(u.Identities) > 0 {
			users = append(users, &user{
				ID:       u.ID,
				Username: u.Username,
				Name:     u.Name,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": users,
			"total": len(users),
		},
		"message": "OK",
	})
}

func (r *userResult) ListGitlabUsers(search string) (err error) {
	client, err := createGitlabClient()
	if err != nil {
		return
	}

	if err = r.listUsers(client, 1, search); err != nil {
		return
	}

	return
}

func (r *userResult) listUsers(client *gogitlab.Client, page int, search string) (err error) {
	opts := &gogitlab.ListUsersOptions{
		ListOptions: gogitlab.ListOptions{
			Page:    page,
			PerPage: 100,
		},
	}
	if search != "" {
		opts.Search = &search
	}
	users, response, err := client.Users.ListUsers(opts, nil)
	if err != nil {
		err = errors.New("调用client.Users.ListUsers()出错：" + err.Error())
		return
	}
	r.Users = append(r.Users, users...)

	if response.NextPage != 0 {
		if err = r.listUsers(client, page+1, search); err != nil {
			return
		}
	}

	return
}
