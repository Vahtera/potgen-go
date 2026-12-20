package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/Vahtera/libAnna"
)

// Version is stamped at build time via -ldflags "-X main.Version=..."
var Version = "dev"

// setNumPotions checks CLI arguments for a positive integer, defaulting to 5.
func setNumPotions() int {
	t := 0
	for _, arg := range os.Args[1:] {
		if val, err := strconv.Atoi(arg); err == nil {
			t = val
		}
	}
	if t > 0 {
		return t
	}
	return 5
}

// formatPotion builds the middle portion of the potion name based on the combination rule.
func formatPotion(comb, word, word2, adj, verb string) string {
	switch comb {
	case "Word":
		return word
	case "AdjWord":
		return adj + " " + word
	case "VerAdjWord":
		return verb + " " + adj + " " + word
	case "VerbWord":
		return verb + " " + word
	case "AdjVerbWord":
		return adj + " " + verb + " " + word
	case "AdjVerb":
		return adj + " " + verb
	case "Verb":
		return verb
	case "Adj":
		return adj
	case "WordWord":
		return word + " " + word2
	case "VerbWordWord":
		return verb + " " + word + " " + word2
	default:
		return word
	}
}

// pickRandom selects a random string from a slice.
func pickRandom(items []string) string {
	return items[rand.IntN(len(items))]
}

// capitalize mimics Python's str.capitalize() (first rune uppercase, rest lowercase).
func capitalize(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(strings.ToLower(s))
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func main() {

	var showVersion bool
	flag.BoolVar(&showVersion, "v", false, "Print version information and exit")
	flag.BoolVar(&showVersion, "version", false, "Print version information and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("potGen %s\n", Version)
		return
	}

	numPotions := setNumPotions()

	wordCombinations := []string{
		"Word", "AdjWord", "VerAdjWord", "VerbWord", "AdjVerbWord",
		"AdjVerb", "Verb", "Adj", "WordWord", "VerbWordWord",
	}

	colors := []string{
		libAnna.White, libAnna.Cyan, libAnna.Yellow, libAnna.Green, libAnna.Red,
	}

	containers := []string{
		"vial", "bottle", "potion", "flask", "ampoule", "ewer", "jar", "jug", "cup", "mug",
		"dose", "can", "chalice", "copita", "bowl", "goblet", "phial", "beaker", "carafe",
		"cruet", "decanter", "flagon", "gourd", "horn", "pewter", "porringer", "pot",
		"tankard", "tumbler", "urn", "vase", "vessel", "glass", "cask", "keg", "barrel",
		"canteen", "skin", "waterskin", "wineskin", "flagon",
	}

	liquids := []string{
		"juice", "sap", "fluid", "solution", "broth", "goop", "nectar", "elixir", "resin",
		"infusion", "essence", "brew", "drink", "concotion", "mixture", "beverage",
		"extract", "jelly", "soup", "oil", "syrup", "tonic", "tincture", "serum", "dew",
		"salve", "cream", "paste", "ointment", "balm", "lotion", "gel", "emulsion",
	}

	// Load external word files
	nouns, err := libAnna.OpenFile("english_nouns.txt")
	if err != nil {
		log.Fatal(err)
	}
	adjectives, err := libAnna.OpenFile("english_adjectives.txt")
	if err != nil {
		log.Fatal(err)
	}
	verbsIng, err := libAnna.OpenFile("english_verbs_ing.txt")
	if err != nil {
		log.Fatal(err)
	}
	verbsPast, err := libAnna.OpenFile("english_verbs_past.txt")
	if err != nil {
		log.Fatal(err)
	}

	libAnna.ClearScreen()

	// Print the Legend
	fmt.Printf("%s%sLegend: %s%sDiluted, %s%sMild%s, %sModerate%s, %sStrong%s, %sVery Strong%s\n\n",
		libAnna.Black, libAnna.Bold, libAnna.EndC,
		libAnna.White, libAnna.EndC,
		libAnna.Cyan, libAnna.EndC,
		libAnna.Green, libAnna.EndC,
		libAnna.Yellow, libAnna.EndC,
		libAnna.Red, libAnna.EndC,
	)

	for i := 0; i < numPotions; i++ {
		valContain := pickRandom(containers)
		valAdjective := pickRandom(adjectives)
		valLiquid := pickRandom(liquids)
		valWord := pickRandom(nouns)
		valWord2 := pickRandom(nouns)
		valColor := pickRandom(colors)
		valVerb := pickRandom(verbsIng)
		valPastVerb := pickRandom(verbsPast)
		valWordComb := pickRandom(wordCombinations)

		finVerb := valVerb
		if rand.IntN(2) == 0 {
			finVerb = valPastVerb
		}

		word := capitalize(valWord)
		word2 := capitalize(valWord2)
		adjective := capitalize(valAdjective)
		verb := capitalize(finVerb)
		liquid := capitalize(valLiquid)
		container := capitalize(valContain)

		// %4d replaces Python's str(l+1).rjust(4, " ")
		sol := fmt.Sprintf("%s%s%4d: %s%s%s of %s",
			libAnna.Black, libAnna.Bold, i+1, libAnna.EndC, valColor, container, libAnna.Bold)
		eol := fmt.Sprintf(" %s%s", liquid, libAnna.EndC)

		middle := formatPotion(valWordComb, word, word2, adjective, verb)

		fmt.Println(sol + middle + libAnna.NoBold + eol)
	}

	fmt.Println()
}
