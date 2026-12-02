import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:88–90. The model records the short-input
panic as an error and represents the returned slice by its byte contents. -/
def consumeUint64 (input : List (BitVec 8)) : Except String (List (BitVec 8) × Nat) :=
  match GoLean.Encoding.Binary.bigUint64 input with
  | none => .error "short"
  | some word => .ok (input.drop 8, word)

theorem consumeUint64_short (input : List (BitVec 8)) (short : input.length < 8) :
    consumeUint64 input = .error "short" := by
  unfold consumeUint64 GoLean.Encoding.Binary.bigUint64
  rw [GoLean.Encoding.Binary.readWord_short true 8 input short]

theorem consumeUint64_suffix (a b c d e f g h : BitVec 8) (tail : List (BitVec 8)) :
    consumeUint64 (a :: b :: c :: d :: e :: f :: g :: h :: tail) =
      .ok (tail, [a, b, c, d, e, f, g, h].foldl (fun word byte => 256 * word + byte.toNat) 0) := by
  have enough : ¬ tail.length + 1 + 1 + 1 + 1 + 1 + 1 + 1 + 1 < 8 := by omega
  simp [consumeUint64, GoLean.Encoding.Binary.bigUint64,
    GoLean.Encoding.Binary.readWord, enough]

end GoLean.Crypto.Sha1
