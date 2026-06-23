package main

import "fmt"

type Contact struct {
	ID int
	Name string
	Email string
	Phone string
}

var contactList []Contact
var contactIndexByName map[string]int
var nextId int = 1

func init(){ //runs before the main
	contactList = make([]Contact, 0)
	contactIndexByName = make(map[string]int)
}

func addContact(name, email, phone string){
	if _, exists := contactIndexByName[name];exists {
		fmt.Printf("Contact already exists\n")
		return
	}

	newContact := Contact{
		ID: nextId,
		Name: name,
		Email: email,
		Phone: phone,
	}

	nextId++
	contactList = append(contactList, newContact)
	contactIndexByName[name] = newContact.ID
	fmt.Printf("Contact added: %+v\n", name)


}

func findContact(name string) *Contact {
	if contactId, exists := contactIndexByName[name];exists {
		fmt.Printf("Contact already exists\n")
		return &contactList[contactId]
	}

	fmt.Printf("Contact not exists\n")
	return nil
	
}

func ListContacts(){
	if len(contactList) == 0 {
		return
	}

	
}

func main(){

}
