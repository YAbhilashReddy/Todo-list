package main

import (
	"fmt"
	"os"       		// Used for Operating System functionality[reading / writting files , stdin , stdout]
	"strings" 	   // Used for String Operations 
	"strconv" 	  // Used for Converting strings to numbers
	"bufio" 	 // Used for buffered input/output[reading input from user or files line by line]
)

var tasks []string    //Global Slice to hold tasks in memory 

func main(){
	reader := bufio.NewReader(os.Stdin)


	//Infinite loop until user choose exit:-
	for {
		fmt.Println("\n ===== To-Do CLI =====")
		fmt.Println("1. Add Task")
		fmt.Println("2. List Tasks")
		fmt.Println("3. Delete Task")
		fmt.Println("4. Exit")
		fmt.Println("Choose An Option :-")

		input , _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)  		// Remove Extra spaces / newline

		switch input {
			case "1":
				addTask(reader)		//Add NewTask
			case "2":
				listTasks()  		// show All Tasks
			case "3":
				deleteTask(reader) 		//Delete Task
			case "4":
				fmt.Println("Good Bye...")
				return
			default:
				fmt.Println("Invalid Option , Try Again...!")
		}
	}
}


//Function to Add a New Task
func addTask(reader * bufio.Reader){
	fmt.Println("Enter Task :-")
	task , _ := reader.ReadString('\n')
	task = strings.TrimSpace(task) 		//Remove NewLine
	tasks = append(tasks,task) 			// Add to Slice
	fmt.Println("Task Added Successfully...!")
}


//Function to Display All Tasks by Number
func listTasks(){
	if len(tasks) == 0{
		fmt.Println("No Tasks Yet...")
		return 
	}
	fmt.Println("\n Your Tasks :-")
	for i , task := range tasks{
		fmt.Printf("%d := %s\n" , i+1 , task)
	}
}


//Function to Delete a Task by it's Number
func deleteTask(reader *bufio.Reader){
	if len(tasks) == 0{
		fmt.Println("No Tasks to Delete!")
		return
	}

	listTasks()
	fmt.Println("Enter Task Number to Delete Task :-")
	input , _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	index , err := strconv.Atoi(input) 		//convert Input to number

	if err != nil || index < 1 || index > len(tasks){
		fmt.Println("Invalid Task Number")
		return
	}

	//Remove task from slice
	tasks = append(tasks[:index-1] , tasks[index:]...)
	fmt.Println("Task Deleted Successfully...")

}