package transform

import (
	"bytes"
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

type APIResponse struct {
	Data  []Node         `json:"data"`
	Links *ResponseLinks `json:"links"`
}

type ResponseLinks struct {
	Next *Link `json:"next"`
	Prev *Link `json:"prev"`
	Self *Link `json:"self"`
}

type Link struct {
	Href string `json:"href"`
}

type Node struct {
	ID         string     `json:"id"`
	Attributes Attributes `json:"attributes"`
}

type Attributes struct {
	Title   string `json:"title"`
	Body    Body   `json:"body"`
	Created string `json:"created"`
	Date    string `json:"field_date"`
}

type Body struct {
	Value     string `json:"value"`
	Processed string `json:"processed"`
}

func Parse(data []byte) (APIResponse, error) {
	var response APIResponse
	err := json.Unmarshal(data, &response)
	return response, err
}

type Frontmatter struct {
	Title string `yaml:"title"`
	ID    string `yaml:"id"`
	Date  string `yaml:"date"`
}

type Transformer interface {
	Transform(node Node) (string, error)
}

type MarkdownTransformer struct{}

func (m MarkdownTransformer) Transform(node Node) (string, error) {
	fm := Frontmatter{
		Title: node.Attributes.Title,
		ID:    node.ID,
		Date:  node.Attributes.Date,
	}

	fmBytes, err := yaml.Marshal(fm)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "---\n%s---\n\n", fmBytes)
	fmt.Fprintf(&buf, "%s\n", node.Attributes.Body.Value)

	return buf.String(), nil
}
