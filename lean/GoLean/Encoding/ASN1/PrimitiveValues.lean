namespace GoLean.Encoding.ASN1

/-- Go 1.27.0 asn1.go:57–80. -/
def parseBool : List Nat → Except String Bool
  | [0] => .ok false
  | [255] => .ok true
  | _ => .error "invalid boolean"

private def consume (start value used : Nat) : List Nat → Except String (Nat × Nat)
  | [] => .error "truncated base 128 integer"
  | b :: rest =>
    if used = 5 then .error "base 128 integer too large"
    else if used = 0 && b = 128 then .error "integer is not minimally encoded"
    else
      let acc := 128*value + b%128
      if b < 128 then
        if acc > 2147483647 then .error "base 128 integer too large"
        else .ok (acc, start+used+1)
      else consume start acc (used+1) rest

/-- Go 1.27.0 asn1.go:301–335. The positive branch returns the first value
and the absolute offset immediately after it; negative offsets are outside scope. -/
def parseBase128Int (bytes : List Nat) (offset : Nat) : Except String (Nat × Nat) :=
  consume offset 0 0 (bytes.drop offset)

theorem parseBool_canonical :
    parseBool [0] = .ok false ∧ parseBool [255] = .ok true := ⟨rfl, rfl⟩

theorem parseBase128Int_zero (tail : List Nat) :
    parseBase128Int (0 :: tail) 0 = .ok (0,1) := rfl

end GoLean.Encoding.ASN1
