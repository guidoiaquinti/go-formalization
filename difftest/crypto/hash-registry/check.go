package main

import (
	"bytes"
	"crypto"
	"fmt"
	"hash"
	"log"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const (
	unknownRegistration  = "crypto: RegisterHash of unknown hash function"
	reservedRegistration = "crypto: cannot RegisterHash for MLDSAMu"
	unavailable          = "crypto: requested hash function unavailable: "
)

var labels = map[crypto.Hash]string{
	crypto.MD4: "MD4", crypto.MD5: "MD5", crypto.SHA1: "SHA-1", crypto.SHA224: "SHA-224",
	crypto.SHA256: "SHA-256", crypto.SHA384: "SHA-384", crypto.SHA512: "SHA-512",
	crypto.MD5SHA1: "MD5+SHA1", crypto.RIPEMD160: "RIPEMD-160", crypto.SHA3_224: "SHA3-224",
	crypto.SHA3_256: "SHA3-256", crypto.SHA3_384: "SHA3-384", crypto.SHA3_512: "SHA3-512",
	crypto.SHA512_224: "SHA-512/224", crypto.SHA512_256: "SHA-512/256", crypto.BLAKE2s_256: "BLAKE2s-256",
	crypto.BLAKE2b_256: "BLAKE2b-256", crypto.BLAKE2b_384: "BLAKE2b-384",
	crypto.BLAKE2b_512: "BLAKE2b-512", crypto.MLDSAMu: "ML-DSA μ message representative",
}

type fixture struct {
	id                crypto.Hash
	before, candidate int
}

type tokenHash struct{ hash.Hash }

func constructor(tag int, calls *int, token *tokenHash) func() hash.Hash {
	if tag == 0 {
		return nil
	}
	return func() hash.Hash {
		(*calls)++
		switch tag {
		case 1:
			return token
		case 2:
			return nil
		case 3:
			panic("callback panic")
		default:
			panic("invalid fixture tag")
		}
	}
}

func observe(id crypto.Hash, calls *int, token *tokenHash) (result string) {
	start := *calls
	linked := id.Available()
	defer func() {
		if issue := recover(); issue != nil {
			result = fmt.Sprint(issue)
		}
		observedCalls := *calls - start
		if observedCalls > 1 {
			log.Fatalf("hash %d: callback called %d times", uint(id), observedCalls)
		}
		result = fmt.Sprintf("%t|%t|%s", linked, observedCalls == 1, result)
	}()
	constructed := id.New()
	switch constructed {
	case nil:
		return "nil"
	case token:
		return "token"
	default:
		log.Fatalf("hash %d: unexpected constructor result %T", uint(id), constructed)
		return ""
	}
}

func register(id crypto.Hash, callback func() hash.Hash) (outcome string) {
	defer func() {
		if issue := recover(); issue != nil {
			outcome = fmt.Sprint(issue)
		}
	}()
	crypto.RegisterHash(id, callback)
	return "ok"
}

func expected(c fixture) string {
	label, known := labels[c.id]
	if !known {
		label = "unknown hash value " + strconv.FormatInt(int64(int(c.id)), 10)
	}
	after, registration := c.candidate, "ok"
	switch {
	case !known:
		after, registration = c.before, unknownRegistration
	case c.id == crypto.MLDSAMu:
		after, registration = c.before, reservedRegistration
	}
	outcomes := []string{
		"false|false|" + unavailable + label, "true|true|token", "true|true|nil", "true|true|callback panic",
	}
	return label + "|" + outcomes[c.before] + "|" + registration + "|" + outcomes[after]
}

func native(c fixture) string {
	var calls int
	token := new(tokenHash)
	if _, known := labels[c.id]; known && c.id != crypto.MLDSAMu {
		crypto.RegisterHash(c.id, constructor(c.before, &calls, token))
	}
	before := observe(c.id, &calls, token)
	count := calls
	outcome := register(c.id, constructor(c.candidate, &calls, token))
	if calls != count {
		log.Fatalf("hash %d: registration invoked a callback", uint(c.id))
	}
	after := observe(c.id, &calls, token)
	return c.id.String() + "|" + before + "|" + outcome + "|" + after
}

func main() {
	// MD4 has no linked initializer in this binary. Observe the first
	// registry access before setting any fixtures.
	var calls int
	if got := observe(crypto.MD4, &calls, new(tokenHash)); got != "false|false|"+unavailable+"MD4" {
		log.Fatalf("fresh MD4 registry entry: %q", got)
	}

	var cases []fixture
	for id := range 24 {
		for candidate := range 4 {
			beforeLimit := 1
			if _, known := labels[crypto.Hash(id)]; known && crypto.Hash(id) != crypto.MLDSAMu {
				beforeLimit = 4
			}
			for before := range beforeLimit {
				cases = append(cases, fixture{crypto.Hash(id), before, candidate})
			}
		}
	}
	high := crypto.Hash(1) << (strconv.IntSize - 1)
	for _, id := range []crypto.Hash{high - 1, high, high + 1, ^crypto.Hash(0)} {
		cases = append(cases, fixture{id: id, candidate: 1})
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{id: crypto.Hash(random.Uint64()), candidate: random.Intn(4)}
			if i%2 == 0 {
				c.id = crypto.Hash(random.Intn(24))
			}
			if _, known := labels[c.id]; known && c.id != crypto.MLDSAMu {
				c.before = random.Intn(4)
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, strconv.IntSize, uint(c.id), c.before, c.candidate)
	}
	rows := check.LeanRows("godiff-crypto-hash-registry", len(cases), &input)
	for i, c := range cases {
		want := expected(c)
		if observed := native(c); observed != want || rows[i] != want {
			log.Fatalf("hash %d, state %d, candidate %d: Go %q, Lean %q, want %q",
				uint(c.id), c.before, c.candidate, observed, rows[i], want)
		}
	}
	fmt.Printf("%d registry cases agree at %d bits, including %d boundaries and seeds 17, 2718, 65537\n",
		len(cases), strconv.IntSize, boundaries)
}
