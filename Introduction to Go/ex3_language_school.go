package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

/*
Problem Description (in English):
---------------------------------
A language school wants to evaluate its teachers’ performance.
For each teacher, you are given a list of their students’ scores (percentages).

Your task:
-----------
1. Calculate the average score of each teacher.
2. Determine their qualitative evaluation as follows:
   - average >= 80 → "Excellent"
   - 60 <= average < 80 → "Very Good"
   - 40 <= average < 60 → "Good"
   - average < 40 → "Fair"
3. Print each teacher’s name followed by their evaluation.

Input Format:
-------------
- The first line contains an integer n (1 ≤ n ≤ 100), the number of teachers.
- For each teacher:
  - One line with the teacher’s name.
  - One line with their students’ scores separated by spaces.

Output Format:
--------------
- For each teacher, print one line:
  teacher_name + " " + qualitative_evaluation
*/

func main() {
    scanner := bufio.NewScanner(os.Stdin)

    // Read number of teachers
    scanner.Scan()
    n, _ := strconv.Atoi(scanner.Text())

    for i := 0; i < n; i++ {
        // Read teacher's name
        scanner.Scan()
        teacher := scanner.Text()

        // Read students' scores
        scanner.Scan()
        scoresLine := scanner.Text()
        parts := strings.Fields(scoresLine)

        // Convert scores to integers and calculate average
        sum := 0
        for _, p := range parts {
            num, _ := strconv.Atoi(p)
            sum += num
        }
        avg := float64(sum) / float64(len(parts))

        // Determine qualitative evaluation
        var evaluation string
        if avg >= 80 {
            evaluation = "Excellent"
        } else if avg >= 60 {
            evaluation = "Very Good"
        } else if avg >= 40 {
            evaluation = "Good"
        } else {
            evaluation = "Fair"
        }

        // Print teacher name and evaluation
        fmt.Println(teacher, evaluation)
    }
}