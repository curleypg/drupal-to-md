package transform

import (
	"encoding/json"
)

type JsonMatter struct {
	Title string `json:"title"`
	ID    string `json:"id"`
	Date  string `json:"date"`
	Body  string `json:"body"`
}

type JSONTransformer struct{}

func (j JSONTransformer) Transform(node Node) (string, error) {
	jm := JsonMatter{
		Title: node.Attributes.Title,
		ID:    node.ID,
		Date:  node.Attributes.Date,
		Body:  node.Attributes.Body.Value,
	}

	bytes, err := json.Marshal(jm)

	if err != nil {
		return "", err
	}

	return string(bytes), nil
}
