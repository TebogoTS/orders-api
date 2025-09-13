package handler

import (
	"fmt"
	"net/http"
)

type Order struct{}

func (o *Order) Create(w http.ResponseWriter, r *http.Request) {
	fmt.Println("create and order")
}

func (o *Order) List(w http.ResponseWriter, r *http.Request) {
	fmt.Println("list all order")
}

func (o *Order) GetByID(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get an order by ID")
}

func (o *Order) Update(w http.ResponseWriter, r *http.Request) {
	fmt.Println("update an order")
}

func (o *Order) DeleteByID(w http.ResponseWriter, r *http.Request) {
	fmt.Println("delete an order")
}
