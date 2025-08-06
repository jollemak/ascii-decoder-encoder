package artDecoder

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func DecodeLine(input string) (string, error) {

	if strings.Contains(input, "\n") {
		return "", fmt.Errorf("multiline (-m) not enabled")
	}

	result,_ := DecodeMulti(input)

	return result, nil

}

func DecodeMulti(input string) (string, error) {

	//Checks if brackets are not balanced

	if strings.Count(input, "[") != strings.Count(input, "]") {
		return "", fmt.Errorf("error")
	}

	//Checks for valid patterns.
	anyBracket := regexp.MustCompile(`\[[^\]]*\]`)
	validPattern := regexp.MustCompile(`^\[(\d+)\ ([^\]]+)\]$`)

	bracketMatches := anyBracket.FindAllString(input, -1)
	for _, match := range bracketMatches {
		if !validPattern.MatchString(match) {
			return "", fmt.Errorf("error")
		}

	}

	//Gets the regex matches and replaces them.

	re := regexp.MustCompile(`\[(\d+)\ ([^\]]+)\]`)

	output := re.ReplaceAllStringFunc(input, func(match string) string {
		parts := re.FindStringSubmatch(match)

		count, err := strconv.Atoi(parts[1])
		if err != nil {
			return "Error"
		}

		return strings.Repeat(parts[2], count)
	})

	return output, nil

}

//DecodeFile opens the file and converts it to array of strings

func DecodeFile(filePath string) (string, error) {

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

	output, _:= DecodeMulti(strings.Join(lines, "\n"))

	return output, nil

}
