package clickup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/spf13/viper"
)

type Client struct {
	baseURL string
	apiKey  string
}

func NewClient() Client {
	return Client{
		baseURL: viper.GetString("clickup_url"),
		apiKey:  viper.GetString("clickup_token"),
	}
}

// GetWorkspaces retrieves a list of workspaces for the authenticated user.
func (c Client) GetWorkspaces() ([]Team, error) {
	url := fmt.Sprintf("%s/team", c.baseURL)
	var Response struct {
		Teams []Team `json:"teams"`
	}
	err := c.doGet(url, &Response)
	if err != nil {
		return nil, err
	}
	return Response.Teams, nil
}

func (c Client) GetSpaces(teamID string) ([]Space, error) {
	url := fmt.Sprintf("%s/team/%s/space", c.baseURL, teamID)
	var Response struct {
		Spaces []Space `json:"spaces"`
	}
	err := c.doGet(url, &Response)
	if err != nil {
		return nil, err
	}
	return Response.Spaces, nil
}

func (c Client) GetLists(spaceID string) ([]List, error) {
	url := fmt.Sprintf("%s/folder/%s/list", c.baseURL, spaceID)
	var Response struct {
		Lists []List `json:"lists"`
	}
	err := c.doGet(url, &Response)
	if err != nil {
		return nil, err
	}
	return Response.Lists, nil
}

func (c Client) GetTasks(listId string) ([]Task, error) {
	url := fmt.Sprintf("%s/list/%s/task?assignees[]=12606429", c.baseURL, listId)
	var Response struct {
		Tasks []Task `json:"tasks"`
	}
	err := c.doGet(url, &Response)
	if err != nil {
		return nil, err
	}
	return Response.Tasks, nil
}

func (c Client) GetFolders(spaceID string) ([]Folder, error) {
	url := fmt.Sprintf("%s/space/%s/folder", c.baseURL, spaceID)
	var Response struct {
		Folders []Folder `json:"folders"`
	}

	err := c.doGet(url, &Response)
	if err != nil {
		return nil, err
	}
	return Response.Folders, nil
}

func (c Client) GetFolder(ctx context.Context, folderID string) (Folder, error) {
	url := fmt.Sprintf("%s/folder/%s", c.baseURL, folderID)
	var Response struct {
		Folder Folder `json:"folder"`
	}

	err := c.doGet(url, &Response)
	if err != nil {
		return Folder{}, err
	}
	return Response.Folder, nil
}

func (c Client) doGet(url string, data any) error {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", c.apiKey)

	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	if resp.StatusCode != 200 {
		return errors.New(resp.Status)
	}

	err = json.NewDecoder(resp.Body).Decode(data)
	if err != nil {
		return err
	}
	return nil
}
