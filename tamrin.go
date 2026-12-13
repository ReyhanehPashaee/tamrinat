package main

import "fmt"

func main() {
	var tasks []string

	for {
		var choice int

		fmt.Println("\n1. Add Task")
		fmt.Println("2. Show Tasks")
		fmt.Println("3. Search Task")
		fmt.Println("4. Exit")
		fmt.Print("Choose: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var task string
			found := true

			for found {
				fmt.Print("Enter task: ")
				fmt.Scan(&task)

				found = false

				for _, t := range tasks {
					if t == task {
						fmt.Println("Task already exists! Enter a new name.")
						found = true
						break
					}
				}
			}

			tasks = append(tasks, task)
			fmt.Println("Task added!")

		case 2:
			if len(tasks) == 0 {
				fmt.Println("No tasks available! ")
			} else {
				fmt.Println("\nYour Tasks:")

				for i, task := range tasks {
					fmt.Println(i+1, "-", task)
				}
			}

		case 3:
			var search string

			if len(tasks) == 0 {
				fmt.Println("No tasks available!!")
				continue
			}

			fmt.Print("Enter task to search: ")
			fmt.Scan(&search)

			found := false

			for _, task := range tasks {
				if task == search {
					fmt.Println("Task found:", task)
					found = true
					break
				}
			}

			if !found {
				fmt.Println("Task not found!")
			}

		case 4:
			fmt.Println("Take Care")
			return

		default:
			fmt.Println("Invalid choice!")
		}
	}
}
// This change was made on GitHub.
