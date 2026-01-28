// file to running create logic
// write go run ./cmd/tmp_create_check.go in console
package main

import (
	"encoding/json"
	"fmt"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/internal/application/create"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw5-benchmark/testdata"
)

func main() {
	v := create.Create[testdata.Dog]()
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}
