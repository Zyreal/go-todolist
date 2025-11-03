package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

type ButtonName struct {
	Index string
}

func main() {
	todos := []string{"eat", "sleep", "repeat"}

	fmt.Println("Server running at http://localhost:8080")

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var templ = template.Must(template.ParseFiles("static/index.html"))
		templ.Execute(w, todos)
	})

	http.HandleFunc("/addTodo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			r.ParseForm()
			todo := r.FormValue("todo")
			if todo != "" {
				todos = append(todos, todo)
			}
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/deleteTodo", func(w http.ResponseWriter, r *http.Request) {
		var i ButtonName
		err := json.NewDecoder(r.Body).Decode(&i)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sIndex := strings.Replace(i.Index, "todo-", "", 1)
		index, err := strconv.Atoi(sIndex)
		if err == nil {
			todos = append(todos[:index], todos[index+1:]...)
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	})

	http.HandleFunc("/updateTodo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			r.ParseForm()
			todo := r.FormValue("updateTodoInput")
			if todo != "" {
				index := r.FormValue("updateIndex")
				index = strings.Replace(index, "updateTodo-", "", 1)
				i, err := strconv.Atoi(index)
				if err == nil {
					todos[i] = todo
				}
			}

		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.ListenAndServe(":8080", nil)
}
