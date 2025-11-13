package main

import "encoding/json"

// jsonTypes := []string{
// 	"application/json",
// 	"application/json-patch+json",
// 	"application/vnd.api+json",
// }

type Target struct {
	Name  string
	Age   int
	Phone string
}

func main() {
	body := `{"name": "name", "age": 1}`
	// body := `""`

	var target = &Target{}

	err := json.Unmarshal([]byte(body), target)

	if err != nil {
		println(err.Error())
	}
	println(target.Name)
	println(target.Age)
	println(target.Phone)
}
