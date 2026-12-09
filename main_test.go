package main

// Compares the CLI with the Python original (coldplunge-calc 1.0.0) on the cases in
// testdata/cli.tsv, written by: python3 testdata/make_fixtures.py <path to coldplunge-calc/src>

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestAgainstPython(t *testing.T) {
	f, err := os.Open("testdata/cli.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		in, want, _ := strings.Cut(sc.Text(), "\t")
		var args []string
		var exp string
		json.Unmarshal([]byte(in), &args)
		json.Unmarshal([]byte(want), &exp)
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 0 || out.String() != exp {
			t.Errorf("%v: code %d\n got %q\nwant %q", args, code, out.String(), exp)
		}
		n++
	}
	if n < 5000 {
		t.Fatalf("only %d cases", n)
	}
}

func TestErrors(t *testing.T) {
	for _, a := range [][]string{{"ice", "100", "50", "60"}, {"ice", "0", "70", "50"}, {"volume", "square", "--height", "30", "--depth", "20"},
		{"chiller", "500", "30"}, {"chiller", "500", "8", "--state", "Atlantis"}, {"nope"}, {"ice", "x", "70", "50"}} {
		var out, errb bytes.Buffer
		if run(a, &out, &errb) != 2 || errb.Len() == 0 {
			t.Errorf("%v: expected an error", a)
		}
	}
}
