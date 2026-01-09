package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	sw "stopwatch/pkg/stopwatch"
)

func printHelp() {
	fmt.Println("Commands: start | stop | lap | reset | status | quit")
}

func main() {
	s := sw.New()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Go Stopwatch — type 'start' then 'lap', 'stop'.")
	printHelp()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			fmt.Println()
			break
		}
		cmd := strings.TrimSpace(scanner.Text())
		switch cmd {
		case "start":
			s.Start()
			fmt.Println("Started.")
		case "stop":
			s.Stop()
			fmt.Println("Stopped. Total:", sw.FormatDuration(s.Elapsed()))
		case "lap":
			d := s.Lap()
			if d == 0 {
				fmt.Println("Not running; lap ignored.")
			} else {
				fmt.Println("Lap:", sw.FormatDuration(d), "Total:", sw.FormatDuration(s.Elapsed()))
			}
		case "reset":
			s.Reset()
			fmt.Println("Reset.")
		case "status":
			state := "stopped"
			if s.Running() {
				state = "running"
			}
			fmt.Printf("Status: %s, Total: %s, Laps: %d\n", state, sw.FormatDuration(s.Elapsed()), len(s.Laps()))
		case "help":
			printHelp()
		case "quit", "exit":
			fmt.Println("Bye!")
			return
		default:
			if cmd != "" {
				fmt.Println("Unknown command:", cmd)
			}
			printHelp()
		}
		// small delay to ensure consistent output ordering
		time.Sleep(10 * time.Millisecond)
	}
}
