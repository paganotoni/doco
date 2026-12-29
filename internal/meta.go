package internal

import (
	"regexp"

	yaml "go.yaml.in/yaml/v4"
)

var metaFrontMatter = regexp.MustCompile("(?s)^---\r?\n(.*?)\r?\n---(?:\r?\n|$)")

func parseMeta(doc []byte) (t map[string]interface{}, err error) {
	// Extracting the YAML front matter from the markdown document
	m := metaFrontMatter.FindSubmatch(doc)
	if len(m) < 2 {
		return nil, nil
	}

	err = yaml.Unmarshal(m[1], &t)
	if err != nil {
		return nil, err
	}

	return t, nil
}
