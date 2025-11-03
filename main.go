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
		fmt.Println("hi")
		var i ButtonName
		err := json.NewDecoder(r.Body).Decode(&i)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sIndex := strings.Replace(i.Index, "todo-", "", 1)
		fmt.Println(sIndex)
		index, err := strconv.Atoi(sIndex)
		if err == nil {
			todos = append(todos[:index], todos[index+1:]...)
			fmt.Println(todos)

			http.Redirect(w, r, "/", http.StatusSeeOther)
		}

	})

	http.ListenAndServe(":8080", nil)
}
