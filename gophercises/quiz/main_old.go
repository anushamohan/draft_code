package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func kmain() {
	csvFileName := flag.String("csv", "problems.csv", "a csv file in the format of 'question,answer'")
	timeLimit := flag.Int("limit", 5, "the time limit for the quiz in seconds")
	flag.Parse()

	file, err := os.Open(*csvFileName)

	if err != nil {
		kexit(fmt.Sprintf("Failed to open file: %s\n", *csvFileName))
	}

	r := csv.NewReader(file)
	lines, err := r.ReadAll()

	if err != nil {
		log.Fatalf("Failed to read CSV file: %v", err)
		os.Exit(1)
	}

	problems := kparseLines(lines)

	timer := time.NewTimer(time.Duration(*timeLimit) * time.Second)
	correct := 0

problemloop:
	for i, p := range problems {
		fmt.Printf("Problem %d: %s = \n", i+1, p.q)
		answerCh := make(chan string)
		go func() {
			var answer string
			fmt.Scanf("%s \n", &answer)
			answerCh <- answer
		}()

		select {
		case <-timer.C:
			fmt.Println()
			break problemloop
		case answer := <-answerCh:
			if answer == p.a {
				correct++
			}
		}
	}
	fmt.Printf("You scored %d out of %d.\n", correct, len(problems))

}

type kproblem struct {
	q string
	a string
}

func kparseLines(lines [][]string) []kproblem {
	ret := make([]kproblem, len(lines))
	for i, line := range lines {
		ret[i] = kproblem{
			q: line[0],
			a: strings.TrimSpace(line[1]),
		}
	}
	return ret
}

func kexit(msg string) {
	fmt.Println(msg)
	os.Exit(1)
}
