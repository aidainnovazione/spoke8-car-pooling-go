package models

type Notification struct {
	Recipient string
	Tenant    string
	Title     string
	Body      string
	Data      map[string]interface{}
}
