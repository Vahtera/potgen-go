# potGen Go port

A Go implementation of [potGen](https://github.com/Vahtera/potGen), the random potion-name generator by Anna Vahtera. It generates names for tabletop games, writing, or other creative uses.

## Features

- Generates randomized potion names from built-in containers and liquids
- Combines random nouns, adjectives, and present- or past-tense verbs
- Supports multiple name patterns
- Uses ANSI colors to indicate potion strength
- Reads word lists from local text files

## Requirements

- Go 1.27.5 or later

## Run

Run the generator from the project directory:

```sh
go run .
```

This generates five potions by default.

To generate a specific number of potions, pass a positive integer:

```sh
go run . 10
```

If no positive integer is supplied, the generator defaults to five potions.

Example output:

```text
Legend: Diluted, Mild, Moderate, Strong, Very Strong

   1: Mug of Stark Structure Tincture
   2: Urn of Idealistic Shocking Cream
   3: Flask of Interpretation Demand Elixir
```

## Build

```sh
go build
./potgen
```

## Test

```sh
go test ./...
```

## Data files

The generator uses these text files in the project directory:

- `english_nouns.txt`
- `english_adjectives.txt`
- `english_verbs_ing.txt`
- `english_verbs_past.txt`

## License

This project is licensed under the GNU General Public License v3.0. See [LICENSE.txt](LICENSE.txt).
