package main

import ()

func main() {
	todos := Todos{}
	storage := NewStorage[Todos]("todos.json")
	storage.Read(&todos)

	cmfFlags := NewCmdFlags()
	cmfFlags.Execute(&todos)

	storage.Save(todos)
}
