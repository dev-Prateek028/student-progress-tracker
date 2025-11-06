package main

import (
	"fmt"
	"os"
	"strconv"
)

// Step 1️⃣: Define a struct to represent a student
type Student struct {
	Name   string
	Scores []int
}

// Step 2️⃣: Store all students in a map (name → Student)
var students = make(map[string]Student)

// --------------------
// ADD Command
// --------------------
func average(scores []int) float64 {
	if len(scores) == 0 {
		return 0
	}

	sum := 0
	for _, score := range scores {
		sum += score
	}
	return float64(sum) / float64(len(scores))
}

func handleAdd(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: student-progress-tracker add <name> <score1> <score2> ...")
		return
	}

	name := args[0]
	scores := []int{}

	for _, arg := range args[1:] {
		score, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Println("Invalid score:", arg)
			return
		}
		scores = append(scores, score)
	}

	students[name] = Student{
		Name:   name,
		Scores: scores,
	}

	fmt.Printf("✅ Added %s with %d scores.\n", name, len(scores))
}
func handleTopper() {
	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}

	var topperName string
	var highestAvg float64

	for name, student := range students {
		avg := average(student.Scores)
		if avg > highestAvg {
			highestAvg = avg
			topperName = name
		}
	}

	fmt.Printf("🏆 Topper: %s with %.2f average\n", topperName, highestAvg)
}
func handlePassFail() {
	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}

	fmt.Println("📊 Pass/Fail Report:")
	for name, student := range students {
		avg := average(student.Scores)
		if avg >= 40 {
			fmt.Printf("%s - ✅ Pass (%.2f)\n", name, avg)
		} else {
			fmt.Printf("%s - ❌ Fail (%.2f)\n", name, avg)
		}
	}
}

// Step 3: View all students and their average scores
func handleView() {
	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}

	fmt.Println("📘 Student List:")
	for name, student := range students {
		avg := average(student.Scores)
		fmt.Printf("%s - Scores: %v - Average: %.2f\n", name, student.Scores, avg)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: student-progress-tracker <command> [arguments]")
		fmt.Println("Available commands: add, view, topper, passfail")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		handleAdd(os.Args[2:])
	case "view":
		handleView()
	case "topper":
		handleTopper()
	case "passfail":
		handlePassFail()
	default:
		fmt.Println("Unknown command:", command)
	}
}
