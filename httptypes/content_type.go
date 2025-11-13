package httptypes

import (
	"regexp"
	"strings"
)

type ContentType struct {
	Maintype string
	Subtype  string
	Format   string
	Params   map[string]string
}

var DefaultType = ContentType{
	Maintype: "text",
	Subtype:  "plain",
	Format:   "plain",
	Params:   nil,
}

func (c ContentType) String() string {

	parts := make([]string, len(c.Params)+1)

	parts[0] = c.Maintype + "/" + c.Subtype

	i := 1
	for k, v := range c.Params {
		parts[i] = k + "=" + v
		i++
	}

	return strings.Join(parts, ";")
}

var contentTypePattern = regexp.MustCompile(`^(?i)\s*([a-z0-9!#$&^_.+-]+)/([a-z0-9!#$&^_.+-]+)(?:\+([a-z0-9!#$&^_.+-]+))?(?:\s*;\s*([a-z0-9!#$&^_.+-]+)\s*=\s*("[^"]*"|[^\s;]+))*\s*$`)

// parse content type headers like: "application/json; charset=utf-8", "text/html; charset=utf-8" etc
func ParseContentType(contentType string) ContentType {

	matches := contentTypePattern.Match([]byte(contentType))

	if !matches {
		return DefaultType
	}
	parts := strings.Split(contentType, ";")

	media := strings.TrimSpace(parts[0])
	paramsParts := parts[1:]

	mediaParts := strings.Split(media, "/")
	mainType := strings.ToLower(mediaParts[0])
	subType := strings.ToLower(mediaParts[1])

	_, format, hasFormat := strings.Cut(subType, "+")
	if !hasFormat {
		format = subType
	}

	params := make(map[string]string)

	for _, param := range paramsParts {
		kv := strings.SplitN(strings.TrimSpace(param), "=", 2)
		paramName := strings.ToLower(strings.TrimSpace(kv[0]))
		paramValue := strings.Trim(strings.TrimSpace(kv[1]), `"`)
		params[paramName] = paramValue
	}

	return ContentType{
		Maintype: mainType,
		Subtype:  subType,
		Format:   format,
		Params:   params,
	}
}
