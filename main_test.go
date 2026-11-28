package main

import "testing"

func TestAlleleParsing(t *testing.T) {
	rows, err := parseVCF("testdata/sample.vcf")
	if err != nil || len(rows) != 1 || rows[0].AF != 0.25 {
		t.Fatalf("unexpected %v %v", rows, err)
	}
}
