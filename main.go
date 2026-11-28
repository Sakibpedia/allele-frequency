package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

var (
	_ = bufio.NewScanner
	_ = json.Marshal
	_ = math.Max
	_ = sort.Strings
	_ = strconv.Itoa
)

type Fasta struct {
	ID  string `json:"id"`
	Seq string `json:"sequence"`
}

func readFasta(path string) ([]Fasta, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Fasta
	var current *Fasta
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, ">") {
			out = append(out, Fasta{ID: strings.TrimSpace(line[1:])})
			current = &out[len(out)-1]
			continue
		}
		if current != nil && line != "" {
			current.Seq += strings.ToUpper(line)
		}
	}
	return out, scanner.Err()
}

func firstSeq(path string) (Fasta, error) {
	items, err := readFasta(path)
	if err != nil {
		return Fasta{}, err
	}
	if len(items) == 0 {
		return Fasta{}, fmt.Errorf("no sequences in %s", path)
	}
	return items[0], nil
}

func emit(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func die(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage(tool string) {
	fmt.Printf("usage: %s <input.fasta>\n", tool)
	os.Exit(2)
}

type Allele struct {
	CHROM string  `json:"chrom"`
	POS   int     `json:"pos"`
	REF   string  `json:"ref"`
	ALT   string  `json:"alt"`
	AF    float64 `json:"allele_frequency"`
	Depth int     `json:"depth"`
}

func parseVCF(path string) ([]Allele, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := []Allele{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 8 {
			continue
		}
		pos, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		info := fields[7]
		af := 0.0
		for _, part := range strings.Split(info, ";") {
			if strings.HasPrefix(part, "AF=") {
				af, _ = strconv.ParseFloat(strings.TrimPrefix(part, "AF="), 64)
			}
		}
		depth := 0
		for _, part := range strings.Split(info, ";") {
			if strings.HasPrefix(part, "DP=") {
				depth, _ = strconv.Atoi(strings.TrimPrefix(part, "DP="))
			}
		}
		out = append(out, Allele{fields[0], pos, fields[3], fields[4], af, depth})
	}
	return out, scanner.Err()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: allele-frequency <variants.vcf>")
		os.Exit(2)
	}
	rows, err := parseVCF(os.Args[1]); die(err)
	emit(rows)
}
