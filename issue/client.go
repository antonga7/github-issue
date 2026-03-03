package issue

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Client struct {
	Owner string
	Repo  string
}

var token = os.Getenv("GITHUB_TOKEN")

const baseURL = "https://api.github.com/repos"

func (c *Client) GetIssue(number int) (*Issue, error) {
	url := fmt.Sprintf("%s/%s/%s/issues/%d", baseURL, c.Owner, c.Repo, number)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad response: %s", resp.Status)
	}
	var i Issue
	if err := json.NewDecoder(resp.Body).Decode(&i); err != nil {
		return nil, err
	}
	return &i, nil
}

func (c *Client) CreateIssue(i *Issue) error {
	url := fmt.Sprintf("%s/%s/%s/issues", baseURL, c.Owner, c.Repo)
	return sendIssue("POST", url, i)
}

func (c *Client) UpdateIssue(number int, i *Issue) error {
	url := fmt.Sprintf("%s/%s/%s/issues/%d", baseURL, c.Owner, c.Repo, number)
	return sendIssue("PATCH", url, i)
}

func sendIssue(method, url string, i *Issue) error {
	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(i); err != nil {
		return err
	}

	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		fmt.Println("request error:", err)
		return err
	}
	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error sending request:", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("bad response: %s", resp.Status)
	}
	return nil
}
