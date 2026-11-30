package main

import (
	"bytes"
	"encoding/asn1"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"slices"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const driver = "difftest/crypto/x509/pkix/oid-membership"

type input struct {
	Query []int
	Types [][]int
}

type row struct {
	input
	Want bool
}

func appendOID(wire []byte, oid []int) []byte {
	wire = strconv.AppendInt(append(wire, ' '), int64(len(oid)), 10)
	for _, arc := range oid {
		wire = strconv.AppendInt(append(wire, ' '), int64(arc), 10)
	}
	return wire
}

func compare(enc *json.Encoder, label string, inputs []input) error {
	rows := make([]row, len(inputs))
	var wire []byte
	for i, in := range inputs {
		wire = strconv.AppendInt(wire, int64(len(in.Types)), 10)
		wire = appendOID(wire, in.Query)
		for _, oid := range in.Types {
			wire = appendOID(wire, oid)
		}
		wire = append(wire, '\n')

		// The dot-separated decimal form uniquely encodes the ordered arcs,
		// with both nil and empty represented by the empty string.
		key := asn1.ObjectIdentifier(in.Query).String()
		want := slices.ContainsFunc(in.Types, func(oid []int) bool {
			return asn1.ObjectIdentifier(oid).String() == key
		})
		rows[i] = row{in, want}
	}
	for i, got := range check.LeanRows("godiff-pkix-oid-membership", len(rows), bytes.NewReader(wire)) {
		r := rows[i]
		if got != strconv.FormatBool(r.Want) {
			return fmt.Errorf("%s row %d query %v types %v: Lean %q, expected %t", label, i, r.Query, r.Types, got, r.Want)
		}
	}
	if err := enc.Encode(rows); err != nil {
		return err
	}
	fmt.Printf("%s: %d OID membership cases agreed with Lean\n", label, len(rows))
	return nil
}

func exhaustiveInputs() []input {
	oids := [][]int{nil, {}, {0}, {1}, {0, 0}, {0, 1}, {1, 0}, {1, 1}}
	var inputs []input
	for _, query := range oids {
		inputs = append(inputs, input{query, nil}, input{query, [][]int{}})
		for _, first := range oids {
			inputs = append(inputs, input{query, [][]int{first}})
			for _, second := range oids {
				inputs = append(inputs, input{query, [][]int{first, second}})
			}
		}
	}
	return inputs
}

func boundaryInputs() []input {
	commonName := []int{2, 5, 4, 3}
	long := make([]int, 128)
	long[0], long[127] = math.MinInt, math.MaxInt
	tailMismatch := slices.Clone(long)
	tailMismatch[127]--
	return []input{
		{commonName, [][]int{{2, 5, 4, 10}, commonName, {2, 5, 4, 6}}},
		{commonName, [][]int{{2, 5, 4}, {2, 5, 4, 3, 0}, {2, 5, 3, 4}}},
		{[]int{math.MinInt, math.MaxInt}, [][]int{{math.MaxInt, math.MinInt}}},
		{[]int{math.MinInt, math.MaxInt}, [][]int{{math.MaxInt, math.MinInt}, {math.MinInt, math.MaxInt}}},
		{[]int{-12, 3}, [][]int{{-1, 23}}},
		{long, [][]int{long[:127], tailMismatch}},
		{long, [][]int{long[:127], tailMismatch, slices.Clone(long)}},
	}
}

func randomOID(rng *rand.Rand, length int) []int {
	oid := make([]int, length)
	for i := range oid {
		oid[i] = int(rng.Uint64())
	}
	return oid
}

func seededInputs(seed int64) []input {
	rng := rand.New(rand.NewSource(seed))
	inputs := make([]input, 20_000)
	for i := range inputs {
		query := randomOID(rng, rng.Intn(17))
		near := slices.Clone(query)
		if len(near) == 0 || i%2 == 0 {
			near = append(near, int(rng.Uint64()))
		} else {
			near[rng.Intn(len(near))] ^= 1
		}
		types := [][]int{near, randomOID(rng, len(query)+1), near}
		switch i % 5 {
		case 1, 2, 3:
			types[i%5-1] = slices.Clone(query)
		case 4:
			types[0], types[2] = query, query
		}
		inputs[i] = input{query, types}
	}
	return inputs
}

func run() error {
	file, err := os.CreateTemp("", "golean-pkix-oid-membership-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	enc := json.NewEncoder(file)
	if err := compare(enc, "exhaustive", exhaustiveInputs()); err != nil {
		return err
	}
	if err := compare(enc, "boundaries", boundaryInputs()); err != nil {
		return err
	}
	for _, seed := range []int64{17, 2718, 65537} {
		if err := compare(enc, fmt.Sprintf("seed %d", seed), seededInputs(seed)); err != nil {
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_PKIX_OID_INPUTS", file.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/x509/pkix", "TestGoLeanOIDMembership", driver+"/testdata/oid_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
