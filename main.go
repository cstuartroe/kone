package main

import (
	"encoding/json"
	"fmt"

	"github.com/cstuartroe/kone/src/dictionary"
	"github.com/cstuartroe/kone/src/parser"
	"github.com/cstuartroe/kone/src/transcribe"
)

func printRootSaturation() {
	num3letterRoots := 0
	num5letterRoots := 0

	for form := range dictionary.Dictionary {
		switch len(form) {
		case 3:
			num3letterRoots++
		case 5:
			num5letterRoots++
		}
	}

	total3slots := 9 * 3 * 9
	total5slots := 9 * 9 * 3 * 9
	fmt.Printf("%d/%d (%.2f%%) 3-letter roots\n", num3letterRoots, total3slots, 100.0*float32(num3letterRoots)/float32(total3slots))
	fmt.Printf("%d/%d (%.2f%%) 5-letter roots\n", num5letterRoots, total5slots, 100.0*float32(num5letterRoots)/float32(total5slots))
}

func main() {
	text, err := parser.Parse("ne mola")
	if err != nil {
		fmt.Println(err)
		return
	}

	textJson, err := json.MarshalIndent(text.Result(), "", "  ")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(string(textJson))
	}

	fmt.Println(transcribe.TranscribeParseResult(text))
	fmt.Println(transcribe.JTranscribeParseResult(text))

	printRootSaturation()
}
