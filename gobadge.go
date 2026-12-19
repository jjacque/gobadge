package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

type Threshold struct {
	yellow int
	green  int
}

type Params struct {
	label     string
	threshold Threshold
	color     string
	value     string
	link      string
	format    string
}

func main() {
	source := flag.String("filename", "output.out", "File containing the tests output")
	label := flag.String("text", "Coverage", "Text on the left side of the badge")
	yellowThreshold := flag.Int("yellow", 30, "At what percentage does the badge becomes yellow instead of red")
	greenThreshold := flag.Int("green", 70, "At what percentage does the badge becomes green instead of yellow")
	color := flag.String("color", "", "Color of the badge - green/yellow/red")
	target := flag.String("target", "README.md", "Target file")
	value := flag.String("value", "", "Text on the right side of the badge")
	link := flag.String("link", "", "Link the badge goes to")
	format := flag.String("format", "auto", "Markup format: auto, markdown, rst, asciidoc (adoc, asc), org")

	flag.Parse()

	params := &Params{
		*label,
		Threshold{*yellowThreshold, *greenThreshold},
		*color,
		*value,
		*link,
		*format,
	}

	err := generateBadge(*source, *target, params)
	if err != nil {
		log.Fatal(err)
	}
}

func generateBadge(source string, target string, params *Params) error {
	var coverage string
	var err error

	if params.value != "" {
		coverage = params.value
	} else {
		coverage, err = retrieveTotalCoverage(source)
	}

	if err != nil {
		return err
	}

	renderer, err := resolveRenderer(target, params.format)
	if err != nil {
		return err
	}

	badgeColor := setColor(coverage, params.threshold.yellow, params.threshold.green, params.color)
	err = updateMarkup(target, coverage, params.label, badgeColor, params.link, renderer)
	if err != nil {
		return err
	}

	fmt.Println("\033[0;36mGoBadge: Coverage badge updated to " + coverage + " in " + target + "\033[0m")

	return nil
}

func setColor(coverage string, yellowThreshold int, greenThreshold int, color string) string {
	coverageNumber, _ := strconv.ParseFloat(strings.Replace(coverage, "%", "", 1), 64)
	if color != "" {
		return color
	}
	if coverageNumber >= float64(greenThreshold) {
		return "brightgreen"
	}
	if coverageNumber >= float64(yellowThreshold) {
		return "yellow"
	}
	return "red"
}

func retrieveTotalCoverage(filename string) (string, error) {
	// Read coverage file
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("\033[1;31mGoBadge: Error while opening the coverage file\033[0m")
		return "", err
	}
	defer file.Close()

	// split content by words and grab the last one (total percentage)
	b, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("\033[1;31mGoBadge: Error while reading the coverage file\033[0m")
		return "", err
	}
	words := strings.Fields(string(b))
	if len(words) == 0 {
		return "", fmt.Errorf("no coverage data found in %s", filename)
	}
	last := words[len(words)-1]

	return last, nil
}

func updateReadme(target string, coverage string, label string, color string, link string) error {
	return updateMarkup(target, coverage, label, color, link, markdownRenderer{})
}
