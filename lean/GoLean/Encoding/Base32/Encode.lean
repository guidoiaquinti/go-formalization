namespace GoLean.Encoding.Base32

abbrev Alphabet := Nat → BitVec 8

private def highWord (a b c d : BitVec 8) : BitVec 32 :=
  (a.zeroExtend 32 <<< 24) ||| (b.zeroExtend 32 <<< 16) |||
    (c.zeroExtend 32 <<< 8) ||| d.zeroExtend 32

private def symbol (alphabet : Alphabet) (word : BitVec 32) (shift : Nat) : BitVec 8 :=
  alphabet ((word >>> shift).toNat % 32)

private def tail (alphabet : Alphabet) (pad : Option (BitVec 8))
    (a b c d : BitVec 8) (count : Nat) : List (BitVec 8) :=
  let word := highWord a b c d
  let pick := symbol alphabet word
  let values := [pick 27, pick 22, pick 17, pick 12, pick 7, pick 2,
    symbol alphabet (word <<< 3) 0].take count
  values ++ pad.elim [] (List.replicate (8-count))

/-- Go 1.27.0 encoding/base32/base32.go:121–185. Models encoded bytes
for disjoint source and destination with sufficient space. -/
def encode (alphabet : Alphabet) (pad : Option (BitVec 8)) : List (BitVec 8) → List (BitVec 8)
  | a :: b :: c :: d :: e :: rest =>
    let high := highWord a b c d
    let low := (high <<< 8) ||| e.zeroExtend 32
    let pick := symbol alphabet high
    pick 27 :: pick 22 :: pick 17 :: pick 12 :: pick 7 :: pick 2 ::
      symbol alphabet low 5 :: symbol alphabet low 0 :: encode alphabet pad rest
  | [a,b,c,d] => tail alphabet pad a b c d 7
  | [a,b,c] => tail alphabet pad a b c 0 5
  | [a,b] => tail alphabet pad a b 0 0 4
  | [a] => tail alphabet pad a 0 0 0 2
  | [] => []

def appendEncode (alphabet : Alphabet) (pad : Option (BitVec 8))
    (initial src : List (BitVec 8)) : List (BitVec 8) :=
  initial ++ encode alphabet pad src

def encodeToString (alphabet : Alphabet) (pad : Option (BitVec 8))
    (src : List (BitVec 8)) : List (BitVec 8) :=
  encode alphabet pad src

theorem encode_partial_size (alphabet : Alphabet) (pad : Option (BitVec 8))
    (a b c d : BitVec 8) :
    (encode alphabet pad [a]).length = (if pad.isSome then 8 else 2) ∧
    (encode alphabet pad [a,b]).length = (if pad.isSome then 8 else 4) ∧
    (encode alphabet pad [a,b,c]).length = (if pad.isSome then 8 else 5) ∧
    (encode alphabet pad [a,b,c,d]).length = (if pad.isSome then 8 else 7) := by
  cases pad <;> exact ⟨rfl,rfl,rfl,rfl⟩

theorem appendEncode_prefix (alphabet : Alphabet) (pad : Option (BitVec 8))
    (initial src : List (BitVec 8)) :
    (appendEncode alphabet pad initial src).take initial.length = initial := by
  simp [appendEncode]

theorem encodeToString_empty (alphabet : Alphabet) (pad : Option (BitVec 8)) :
    encodeToString alphabet pad [] = [] := rfl

end GoLean.Encoding.Base32
