package main

import (
	"fmt"
	"strings"
)

func MakeCurlCommand(method, url, headers, body string) string {
	if headers != "" {
		headers = strings.TrimSuffix(headers, "\n")
		splittedHeaders := strings.Split(headers, "\n")

		for i, hd := range splittedHeaders {
			splittedHeaders[i] = fmt.Sprintf("'%s'", hd)
		}

		headers = " -H " + strings.Join(splittedHeaders, " -H ")
	}

	if method != "GET" {
		method = " -X " + method
	} else {
		method = ""
	}

	var resultString string

	if body != "" {
		resultString = fmt.Sprintf("curl%s%s --data '%s' %s", method, headers, body, url)
	} else {
		resultString = fmt.Sprintf("curl%s%s %s", method, headers, url)
	}

	return resultString
}

func main() {
	fmt.Println(MakeCurlCommand(
		"POST",
		"https://example.com/api/users",
		"Content-Type: application/json\nAuthorization: Bearer abc123\n",
		`{"name":"John Doe","email":"johndoe@example.com","password":"123456"}`,
	))
}
