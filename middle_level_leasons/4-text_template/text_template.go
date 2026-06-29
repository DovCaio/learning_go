package main

import (
	"fmt"
	"html/template"
	"os"
)


type EmailData struct {

	RecipentName string
	SenderName string
	Subject string
	Body string
	Items []string
	UnreadCount int

}

func main(){

	fmt.Println("----- Text template example -----")


	emailTemplate := `
Subject {{ .Subject }}


{{ .Body }}


{{ if .Items }}
	Related Items
{{ range .Items }}
	- {{.}}
{{end}}
{{end}}

{{if gt .UnreadCount 0}}
You Have {{.UnreadCount}} unreads.
{{else}}
You have no messages
{{end}}


- Thanks

{{.SenderName}}

`
	tmpl, err := template.New("email-message").Parse(emailTemplate)

	if err != nil {

		fmt.Println(err.Error())

		os.Exit(1)

	}

	data := EmailData{
		RecipentName: "daedae",
		SenderName: "deadaedea",
		Subject: "deadaed",
		Body: "dedaedaedaeaeae",
		Items: []string {"1", "2", "3"},
		UnreadCount: 5,


	}

	err = tmpl.Execute(os.Stdout, data)

	if err != nil {

		fmt.Println(err.Error())
		os.Exit(1)

	}

}