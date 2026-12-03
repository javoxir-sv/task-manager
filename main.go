package main

func main() {
	tasks := Tasks{}
	storage := NewStorage[Tasks]("tasks.json")

	storage.Read(&tasks)
	cmdFlags := NewCmdFlags()
	cmdFlags.Execute(&tasks)

	storage.Save(tasks)
}
