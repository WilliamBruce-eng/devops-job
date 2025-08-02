package jira

import (
	gojira "github.com/andygrunwald/go-jira"
)

var (
	// 10000-待办|3-研发处理中|10113-UAT验收中|10119-线上验收中|10001-完成
	StatusMap = map[string]string{
		"10000": "待办",
		"3":     "研发处理中",
		"10113": "UAT验收中",
		"10119": "线上验收中",
		"10001": "完成",
	}
)

// GetAllIssues will implement pagination of api and get all the issues.
// Jira API has limitation as to maxResults it can return at one time.
// You may have usecase where you need to get all the issues according to jql
// This is where this example comes in.
func GetAllIssues(client *gojira.Client, searchString string) ([]gojira.Issue, error) {
	last := 0
	var issues []gojira.Issue
	for {
		opt := &gojira.SearchOptions{
			MaxResults: 1000, // Max results can go up to 1000
			StartAt:    last,
		}

		chunk, resp, err := client.Issue.Search(searchString, opt)
		if err != nil {
			return nil, err
		}

		total := resp.Total
		if issues == nil {
			issues = make([]gojira.Issue, 0, total)
		}
		issues = append(issues, chunk...)
		last = resp.StartAt + len(chunk)
		if last >= total {
			return issues, nil
		}
	}
}

func GetAllBoards(client *gojira.Client, projectKey string) ([]gojira.Board, error) {
	last := 0
	var boards []gojira.Board
	for {
		opt := &gojira.BoardListOptions{
			ProjectKeyOrID: projectKey,
			SearchOptions: gojira.SearchOptions{
				MaxResults: 1000, // Max results can go up to 1000
				StartAt:    last,
			},
		}

		chunk, _, err := client.Board.GetAllBoards(opt)
		if err != nil {
			return nil, err
		}

		if boards == nil {
			boards = make([]gojira.Board, 0, chunk.Total)
		}
		boards = append(boards, chunk.Values...)
		last = chunk.StartAt + len(chunk.Values)
		if chunk.IsLast {
			return boards, nil
		}
	}
}

/*
func GetAllBoardsWithContext(client *gojira.Client, ctx context.Context, opt *gojira.BoardListOptions) (*gojira.BoardsList, *gojira.Response, error) {
	apiEndpoint := "rest/agile/1.0/board"
	url, err := addOptions(apiEndpoint, opt)
	if err != nil {
		return nil, nil, err
	}
	req, err := client.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	boards := new(BoardsList)
	resp, err := s.client.Do(req, boards)
	if err != nil {
		jerr := NewJiraError(resp, err)
		return nil, resp, jerr
	}

	return boards, resp, err
}
*/
