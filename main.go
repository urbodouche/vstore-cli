package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "vstore:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	global := flag.NewFlagSet("vstore", flag.ContinueOnError)
	db := global.String("db", "vectors.json", "path to the JSON store")
	global.Usage = func() {
		fmt.Fprintln(global.Output(), "usage: vstore -db vectors.json <put|search> ...")
	}
	if err := global.Parse(args); err != nil {
		return err
	}
	rest := global.Args()
	if len(rest) == 0 {
		global.Usage()
		return fmt.Errorf("missing command")
	}
	switch rest[0] {
	case "put":
		return runPut(*db, rest[1:])
	case "search":
		return runSearch(*db, rest[1:])
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
}

func runPut(db string, args []string) error {
	fs := flag.NewFlagSet("put", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return fmt.Errorf("usage: vstore -db %s put <id> <vector.json>", db)
	}
	vec, err := readVector(fs.Arg(1))
	if err != nil {
		return err
	}
	store, err := OpenStore(db)
	if err != nil {
		return err
	}
	if err := store.Put(fs.Arg(0), vec); err != nil {
		return err
	}
	fmt.Printf("stored %s with %d dimensions\n", fs.Arg(0), len(vec))
	return nil
}

func runSearch(db string, args []string) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	k := fs.Int("k", 5, "number of matches")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: vstore -db %s search -k N <query.json>", db)
	}
	query, err := readVector(fs.Arg(0))
	if err != nil {
		return err
	}
	store, err := OpenStore(db)
	if err != nil {
		return err
	}
	matches, err := store.Search(query, *k)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(matches, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func readVector(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read vector: %w", err)
	}
	var vec []float64
	if err := json.Unmarshal(data, &vec); err != nil {
		return nil, fmt.Errorf("decode vector: %w", err)
	}
	if err := validateVector(vec); err != nil {
		return nil, err
	}
	return vec, nil
}
