package main

import (
	"html/template"
	"log"
	"net/http"
)

type Todo struct {
	Title string
	Done  bool
	ID    int
}

var todos []Todo
var nextID int

func listHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "list", todos)
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	if title =="" {
		return
	}
	if title != ""{
	nextID = nextID + 1
	todos = append(todos, Todo{Title:title, ID: nextID})
	}
	http.Redirect(w, r,"/", http.StatusFound)
}

var templates = template.Must(template.ParseFiles("list.html"))

func renderTemplate(w http.ResponseWriter, tmpl string, todos []Todo) {
	err := templates.ExecuteTemplate(w, tmpl+".html", todos)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	http.HandleFunc("/", listHandler)
	http.HandleFunc("/add", saveHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
