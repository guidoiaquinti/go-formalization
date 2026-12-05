import Init.Data.BitVec.Lemmas

namespace GoLean.Encoding.Hex

private def digits : Array Nat :=
  #[48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 97, 98, 99, 100, 101, 102]

/-- Go 1.27.0, src/encoding/hex/hex.go:45–53. Both digit writes occur in
source order, so an odd-sized short destination retains its final high digit. -/
private def encodeLoop : List Nat → List Nat → Bool × List Nat
  | dst, [] => (false, dst)
  | [], _ :: _ => (true, [])
  | [_], byte :: _ => (true, [digits[byte / 16]!])
  | _ :: _ :: dst, byte :: src =>
    let (panics, rest) := encodeLoop dst src
    (panics, digits[byte / 16]! :: digits[byte % 16]! :: rest)

def encode (dst src : List Nat) : Option Nat × List Nat :=
  let (panics, bytes) := encodeLoop dst src
  (if panics then none else some (src.length * 2), bytes)

structure AppendEncodeOutcome where
  reused : Bool
  bytes : List Nat
  oldBacking : List Nat
  deriving Repr, DecidableEq

/-- Go 1.27.0, src/encoding/hex/hex.go:57–62. The backing array starts at
the slice's first element and extends to its capacity. Encode writes only the
newly exposed span in either the reused array or the grown array. -/
def appendEncode (backing src : List Nat) (prefixLength : Nat) : AppendEncodeOutcome :=
  let count := src.length * 2
  let initial := backing.take prefixLength
  let spare := backing.drop prefixLength
  if count ≤ spare.length then
    let encoded := (encode (spare.take count) src).2
    ⟨true, initial ++ encoded, initial ++ encoded ++ spare.drop count⟩
  else
    let encoded := (encode (List.replicate count 0) src).2
    ⟨false, initial ++ encoded, backing⟩

/-- Go 1.27.0, src/encoding/hex/hex.go:126–130. -/
def encodeToString (src : List Nat) : List Nat :=
  (encode (List.replicate (src.length * 2) 0) src).2

private def upperDigit (n : Nat) : Char :=
  Char.ofNat (if n < 10 then 48 + n else 55 + n)

/-- Go 1.27.0, src/encoding/hex/hex.go:72 and src/fmt/format.go:137–172.
Printable U+0000 through U+00FF follows Go's Latin-1 print classification. -/
def invalidByteError (byte : Nat) : String :=
  let printable := (32 ≤ byte && byte ≤ 126) ||
    (161 ≤ byte && byte ≤ 255 && byte != 173)
  "encoding/hex: invalid byte: U+00" ++ String.ofList [upperDigit (byte / 16), upperDigit (byte % 16)] ++
    (if printable then String.ofList [' ', '\'', Char.ofNat byte, '\''] else "")

private def uppercaseHexAlphabet : Array Char :=
  #['0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'A', 'B', 'C', 'D', 'E', 'F']

/-- Every Go byte receiver has an exact diagnostic, including both digits
and the literal, unescaped rune for printable Latin-1. -/
theorem invalidByteError_exact : ∀ byte : BitVec 8,
    invalidByteError byte.toNat =
      let n := byte.toNat
      let printable := (0x20 ≤ n && n < 0x7f) || (0xa0 < n && n != 0xad)
      String.ofList ("encoding/hex: invalid byte: U+".toList ++
        ['0', '0', uppercaseHexAlphabet[n >>> 4]!, uppercaseHexAlphabet[n &&& 0xf]!] ++
        (if printable then [' ', '\'', Char.ofNat n, '\''] else [])) := by
  decide

private def encodedBytes (src : List Nat) : List Nat :=
  src.flatMap (fun byte => [digits[byte / 16]!, digits[byte % 16]!])

private theorem encodedBytes_length (src : List Nat) :
    (encodedBytes src).length = src.length * 2 := by
  induction src with
  | nil => rfl
  | cons byte src ih =>
    unfold encodedBytes at ih ⊢
    simp only [List.flatMap_cons, List.length_append, List.length_cons, List.length_nil, ih]
    omega

private theorem encodeLoop_spec (dst src : List Nat) :
    encodeLoop dst src =
      (decide (dst.length < src.length * 2),
        (encodedBytes src).take dst.length ++ dst.drop (src.length * 2)) := by
  induction src generalizing dst with
  | nil => simp [encodeLoop, encodedBytes]
  | cons byte src ih =>
    cases dst with
    | nil => simp [encodeLoop]
    | cons first tail =>
      cases tail with
      | nil => simp [encodeLoop, encodedBytes] <;> omega
      | cons second dst =>
        have steps : (src.length + 1) * 2 = src.length * 2 + 1 + 1 := by omega
        simp [encodeLoop, ih, encodedBytes, steps]

theorem encode_state (dst src : List Nat) :
    encode dst src =
      (if dst.length < src.length * 2 then none else some (src.length * 2),
        (encodedBytes src).take dst.length ++ dst.drop (src.length * 2)) := by
  rw [encode, encodeLoop_spec]
  by_cases fits : dst.length < src.length * 2 <;> simp [fits]

theorem appendEncode_state (backing src : List Nat) (prefixLength : Nat)
    (prefixFits : prefixLength ≤ backing.length) :
    appendEncode backing src prefixLength =
      let count := src.length * 2
      let appended := backing.take prefixLength ++ encodedBytes src
      if prefixLength + count ≤ backing.length then
        ⟨true, appended, appended ++ backing.drop (prefixLength + count)⟩
      else
        ⟨false, appended, backing⟩ := by
  have capacity : src.length * 2 ≤ (backing.drop prefixLength).length ↔
      prefixLength + src.length * 2 ≤ backing.length := by
    rw [List.length_drop]
    omega
  have written (span : List Nat) (size : span.length = src.length * 2) :
      (encode span src).2 = encodedBytes src := by
    rw [encode_state]
    simp [size, ← encodedBytes_length src]
  by_cases reuse : src.length * 2 ≤ (backing.drop prefixLength).length
  · have full : ((backing.drop prefixLength).take (src.length * 2)).length =
        src.length * 2 := by rw [List.length_take, Nat.min_eq_left reuse]
    have fits := capacity.mp reuse
    rw [List.length_drop] at reuse
    simp [appendEncode, reuse, fits, written _ full, List.drop_drop, List.append_assoc]
  · have growth := mt capacity.mpr reuse
    rw [List.length_drop] at reuse
    simp [appendEncode, reuse, growth, written _ List.length_replicate]


theorem encodeToString_state (src : List Nat) :
    encodeToString src = encodedBytes src := by
  rw [encodeToString, encode_state]
  simp [← encodedBytes_length src]

theorem invalidByteError_boundaries :
    invalidByteError 32 = "encoding/hex: invalid byte: U+0020 ' '" ∧
    invalidByteError 127 = "encoding/hex: invalid byte: U+007F" ∧
    invalidByteError 160 = "encoding/hex: invalid byte: U+00A0" ∧
    invalidByteError 161 = "encoding/hex: invalid byte: U+00A1 '¡'" ∧
    invalidByteError 173 = "encoding/hex: invalid byte: U+00AD" ∧
    invalidByteError 255 = "encoding/hex: invalid byte: U+00FF 'ÿ'" := by decide

theorem invalidByteError_length (byte : Nat) :
    (invalidByteError byte).length =
      (if (32 ≤ byte ∧ byte ≤ 126) ∨ ((161 ≤ byte ∧ byte ≤ 255) ∧ byte ≠ 173) then 38 else 34) := by
  by_cases printable : (32 ≤ byte ∧ byte ≤ 126) ∨ ((161 ≤ byte ∧ byte ≤ 255) ∧ byte ≠ 173) <;>
    simp [invalidByteError, printable] <;> decide

end GoLean.Encoding.Hex
