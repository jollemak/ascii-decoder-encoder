package artDecoder

  
func FormatRainbow(input string) string {

	colors := []string{
		"\033[31m", // Red
		"\033[33m", // Yellow
		"\033[32m", // Green
		"\033[34m", // Blue
		"\033[35m", // Magenta
		"\033[36m", // Cyan
		"\033[37m", // White
	}

	reset := "\033[0m"

	output := ""

	// Print each letter in a different color
	for i, chars := range input {
		output += colors[i%len(colors)] + string(chars)
	}

	output += reset
	return output

}