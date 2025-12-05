package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

var code = 0

type Action struct {
	direction string
	number    int
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func extract_number(l string) int {

	re := regexp.MustCompile(`\d+`)
	match := re.FindString(l)

	if match != "" {
		num, _ := strconv.Atoi(match)
		return num
	} else {
		fmt.Println("Aucun nombre trouvé")
		return 0
	}
}

func Mod(a, n int) int {
	if n <= 0 {
		panic("Mod: n doit être strictement positif")
	}
	r := a % n
	if r < 0 {
		r += n
	}
	return r
}

func compute_code(action Action, sum int) int {

	computation := sum
	if action.direction == "L" {
		computation = Mod(computation-action.number, 100)
	}
	if action.direction == "R" {
		computation = Mod(computation+action.number, 100)
	}

	if computation == 0 {
		code = code + 1
	}

	return computation
}

func main() {

	f, err := os.Open("day1_input")
	check(err)

	defer f.Close()

	scanner := bufio.NewScanner(f)
	var sum = 50
	for scanner.Scan() {

		var action Action

		line := scanner.Text()

		num := extract_number(line)
		action.direction = string(line[0])
		action.number = num

		sum = compute_code(action, sum)

	}
	fmt.Println("le code est ", code)

}
