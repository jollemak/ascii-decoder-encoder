package artDecoder

import (
	"flag"
	"fmt"
	"strings"
)

func main() {

	multiline := flag.Bool("m", false, "Enables multiline decoding.")
	fileFlag := flag.String("f", "", "Enables reading from file.")
	encodeFile := flag.String("fe", "", "Enables encoding from file")
	encode := flag.Bool("en", false, "Enables multiline encoding.")

	rainbow := flag.Bool("r", false, "Formats and decodes text in rainbow colors")

	flag.Parse()

	filePath := *fileFlag

	if *fileFlag != "" {

		output, err := DecodeFile(filePath)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(output)
		return

	}
  
	filePath = *encodeFile

	if *encodeFile != ""{
		output, err := EncodeFile(filePath)
		if err != nil {
			fmt.Println("Error:", err)
			return 
		}
		fmt.Println(output)
		return

	}

	args := flag.Args()

	if len(args) == 0 {
		showUsage()
		return
	}

	//Converts rest of the args into one string

	input := strings.Join(args, " ")

	if *encode {
		output := EncodeMulti(input)
		fmt.Println(output)
		return
	}

	if *rainbow {
		output,_ := DecodeMulti(input)
		fmt.Println(FormatRainbow(output))
		return
	}

	if *multiline {

		output,_ := DecodeMulti(input)
		fmt.Println(output)
		return

	} else {

		output,_ := DecodeLine(input)
		fmt.Println(output)
		return
	}

	

}

func showUsage() {

	fmt.Println("Usage:")
	fmt.Println("go run . 'encoded single line text'")
	fmt.Println("go run . -f filename")
	fmt.Println("go run . -m 'multiline encoded text'")
	fmt.Println("go run . -en 'decoded text'")
}
