namespace GoLean.Encoding.Base64

abbrev Alphabet := Nat → BitVec 8

private def symbol (alphabet : Alphabet) (word shift : Nat) : BitVec 8 :=
  alphabet ((word >>> shift) % 64)

/-- Go 1.27.0 encoding/base64/base64.go:145–189, on a non-nil encoding
with a destination that can hold the output. -/
def encode (alphabet : Alphabet) (pad : Option (BitVec 8)) : List (BitVec 8) → List (BitVec 8)
  | a :: b :: c :: rest =>
    let word := (a.toNat <<< 16) ||| (b.toNat <<< 8) ||| c.toNat
    symbol alphabet word 18 :: symbol alphabet word 12 :: symbol alphabet word 6 ::
      symbol alphabet word 0 :: encode alphabet pad rest
  | [a, b] =>
    let word := (a.toNat <<< 16) ||| (b.toNat <<< 8)
    [symbol alphabet word 18, symbol alphabet word 12, symbol alphabet word 6] ++ pad.toList
  | [a] =>
    let word := a.toNat <<< 16
    [symbol alphabet word 18, symbol alphabet word 12] ++ pad.toList ++ pad.toList
  | [] => []

def appendEncode (alphabet : Alphabet) (pad : Option (BitVec 8))
    (initial src : List (BitVec 8)) : List (BitVec 8) :=
  initial ++ encode alphabet pad src

/-- String results are represented as byte lists, including non-UTF-8 data. -/
def encodeToString (alphabet : Alphabet) (pad : Option (BitVec 8))
    (src : List (BitVec 8)) : List (BitVec 8) :=
  encode alphabet pad src

theorem encode_one_size (alphabet : Alphabet) (pad : Option (BitVec 8)) (a : BitVec 8) :
    (encode alphabet pad [a]).length = if pad.isSome then 4 else 2 := by
  cases pad <;> rfl

theorem encode_two_size (alphabet : Alphabet) (pad : Option (BitVec 8)) (a b : BitVec 8) :
    (encode alphabet pad [a,b]).length = if pad.isSome then 4 else 3 := by
  cases pad <;> rfl

theorem appendEncode_prefix (alphabet : Alphabet) (pad : Option (BitVec 8))
    (initial src : List (BitVec 8)) :
    (appendEncode alphabet pad initial src).take initial.length = initial := by
  simp [appendEncode]

theorem encodeToString_empty (alphabet : Alphabet) (pad : Option (BitVec 8)) :
    encodeToString alphabet pad [] = [] := rfl

end GoLean.Encoding.Base64
