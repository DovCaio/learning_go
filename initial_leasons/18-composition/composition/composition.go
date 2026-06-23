package main

import "fmt"


type Address struct {

	Street string
	City string
	State string
	ZipCode string

}

func (a Address) FullAddress() string{

	if a.Street == "" && a.City == "" {
		return "No Address provided"
	}

	return fmt.Sprintf("%s, %s, %s, %s", a.Street, a.City, a.State, a.ZipCode)

}


type Customer struct {
	CustomerId int
	Name string
	Email string
	BillingAddress Address
	ShippingAddress Address
}

func (c Customer) PrintDetails(){

	fmt.Printf("Customer Id: %d\n", c.CustomerId)
	fmt.Printf("Name: %s\n", c.Name)
	fmt.Printf("Email: %s\n", c.Email)
	fmt.Printf("BillingAdress: %s\n", c.BillingAddress.FullAddress())
	fmt.Printf("Shipping Address: %s\n", c.ShippingAddress.FullAddress())


}

func main(){

	fmt.Println("----------- Composition -------------")

	cust1 := Customer{
		CustomerId: 1001,
		Name: "Gadget cort",
		Email: "adade@deadae.com",
		BillingAddress: Address{
			Street: "edadaedae",
			City: "dadaedea",
			State: "addaedea",
			ZipCode: "dedaedeadae",
		},
		ShippingAddress: Address{
			Street: "adedaedaeae",
			City: "deadaedae",
			State: "daedaedae",
			ZipCode: "eaddaedae",
		},
	}

	cust1.PrintDetails()


}