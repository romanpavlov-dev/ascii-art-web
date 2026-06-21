package asciiart

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

/*
function for reading given txt and
creating a map where key - symbol, value - arr with
file representation of that symbol
*/

/* IDK why it is with smaller letter
ig it is the same fileread function as mine
*/

func FileRead(filename string) (map[int][]string, error) {
	file, err := os.Open(filename)

	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	n := 32
	m := make(map[int][]string)

	for scanner.Scan() {
		text := scanner.Text()
		if len(text) > 1 {
			m[n] = append(m[n], text)
		}

		if len(m[n]) == 8 {
			n++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error scanning file: %v", err)
	}

	return m, nil
}

/* renderer function
 */

func PrintAscii(text string, symbols map[int][]string) string {
	var result string

	parts := strings.Split(text, "\n")

	for _, part := range parts {
		if part == "" {
			result += "\n"
			continue
		}

		for i := 0; i < 8; i++ {
			for _, char := range part {
				result += symbols[int(char)][i]
			}
			result += "\n"
		}
	}

	return result
}

/* just a main function
where all the functions are used
*/
