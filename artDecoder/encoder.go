package artDecoder

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func EncodeMulti(input string) string {

	/* if len(input) == 0 {
		showUsage()
		return ""
	} */

	result := ""

	i := 0
	for i < len(input) {
		
		start := i

		// Check for single-character sequences
		for i+1 < len(input) && input[i] == input[i+1] {
			i++
		}
		count := i - start + 1

		// Handle single characters repeating
		if count > 1 {
			result += "[" + strconv.Itoa(count) + " " + string(input[start]) + "]"
			i++
			continue
		} 
		
 
		// Check for two-character repeating 
		if i+3 < len(input) && input[i] == input[i+2] {

			pattern := string(input[i]) + string(input[i+1])

			j := i

			for j+3 < len(input) && input[j] == input[j+2] && input[j+1] == input[j+3] {
				j += 2
			}

			count = (j - i + 2) / 2

			result += "[" + strconv.Itoa(count) + " " + pattern + "]"

			i = j + 2
			continue
		}

		// Default case for single characters
		result += string(input[i])
		i++ 
	}


	

	return result

}

func EncodeFile(filePath string) (string, error) {

	file, err := os.Open(filePath)
	if err != nil {
		return "Error reading file:", err
	}

	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error: reading file")
		return "", err
	}

	output := EncodeMulti(strings.Join(lines, "\n"))

	return output, nil

}
