package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

var consGroups = []string{"th", "mm", "tion", "st", "sp"}
var vowels = "aeiouy"

func isVowel(ch rune) bool {
	return strings.Contains(vowels, string(ch))
}

func pick[K comparable, V any](m map[K]V) V {
	k := rand.Intn(len(m))
	for _, x := range m {
		if k == 0 {
			return x
		}
		k--
	}
	panic("unreachable")
}

func getConsUnit(word string) (unit string, rest string) {
	if len(word) == 0 {
		return
	}
	for _, gp := range consGroups {
		s, found := strings.CutPrefix(word, gp)
		if found {
			rest = s
			unit = gp
			return
		}
	}
	if !isVowel(rune(word[0])) {
		unit = string(word[0])
		if len(word) > 1 && word[1] == 'e' {
			unit += string(word[1])
			rest = word[2:]
		} else {
			rest = word[1:]
		}
		return
	}

	unit = ""
	rest = word
	return
}

func getVowelUnit(word string) (unit string, rest string) {
	if len(word) == 0 {
		return
	}
	if isVowel(rune(word[0])) {
		i := 0
		for ; i < len(word) && isVowel(rune(word[i])); i++ {
			unit += string(word[i])
		}
		rest = word[i:]
		return
	}

	unit = ""
	rest = word
	return
}

func getSyllable(word string) (syllable string, rest string) {
	if isVowel(rune(word[0])) {
		vowels, r := getVowelUnit(word)
		syllable += vowels
		if r == "" {
			return
		}
		cons1, r := getConsUnit(r)
		syllable += cons1
		if r == "" {
			return
		}
		cons2, r := getConsUnit(r)
		syllable += cons2
		rest = r
		return
	} else {
		cons1, r := getConsUnit(word)
		syllable += cons1
		if r == "" {
			return
		}
		syll, r := getSyllable(r)
		syllable += syll
		rest = r
		return
	}
}

var syllables = make(map[rune][]string)
var	transitions = make(map[string]int)
var wordList string

func populateWordList() {
	file, err := os.OpenFile(wordList, os.O_RDONLY, 0644)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	reader := bufio.NewReader(file)
	for {
		line, _, err := reader.ReadLine()
		if err != nil {
			break
		}
		last := ' '
		syllCount := 0
		for syll, rest := getSyllable(string(line)); ; syll, rest = getSyllable(rest) {
			if syllCount == 0 && len(rest) == 0 {
				break
			}
			syllables[rune(syll[0])] = append(syllables[rune(syll[0])], syll)
			if last != ' ' {
				transitions[string(last)+string(syll[0])] += 1
			} else {
				last = rune(syll[0])
			}
			if len(rest) == 0 {
				break
			}
			syllCount++
		}
	}
}

var minSyllables int
var maxSyllables int
var wordCount int

func generateWord() string {
	vowelCount := rand.Intn(maxSyllables - minSyllables + 1) + minSyllables
	list := pick(syllables)
	word := list[rand.Intn(len(list))]
	lastChar := rune(word[0])
	for range vowelCount - 1 {
		var transList []rune
		for k, v := range transitions {
			if rune(k[0]) == lastChar && v >= 10 {
				transList = append(transList, rune(k[1]))
			}
		}

		if (len(transList) == 0) {
			break
		}

		nextChar := transList[rand.Intn(len(transList))]
		list := syllables[nextChar]
		word += list[rand.Intn(len(list))]
		lastChar = nextChar
	}
	if len(word) < 3 {
		return generateWord()
	}
	return word
}

func main() {
	flag.IntVar(&minSyllables, "min", 2, "Minimum syllable count for generated words")
	flag.IntVar(&maxSyllables, "max", 6, "Minimum syllable count for generated words")
	flag.StringVar(&wordList, "list", "./words.txt", "The file to read words from")

	flag.Usage = func () {
		fmt.Printf("USAGE: %s [flags] <word-count>\n", os.Args[0])
		flag.VisitAll(func(f *flag.Flag){
			fmt.Printf("  -%s,--%s[=]\n    %s (Default: %s)\n", f.Name, f.Name, f.Usage, f.DefValue);
		})
	}

	flag.Parse()

	rest := flag.Args()
	if len(rest) == 0 {
		fmt.Println("Expected a word count")
		os.Exit(-1)
	}

	if len(rest) > 1 {
		fmt.Println("Too many arguments")
		os.Exit(-1)
	}
	wordCount, err := strconv.Atoi(rest[0])

	if err != nil {
		fmt.Println("Expected word count to be integer")
		os.Exit(-1)
	}

	populateWordList()
	for range wordCount {
		fmt.Println(generateWord())
	}
}
