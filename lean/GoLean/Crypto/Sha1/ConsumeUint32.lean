import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:92–94. The model records the short-input
panic as an error and represents the returned slice by its byte contents. -/
def consumeUint32 (input : List (BitVec 8)) : Except String (List (BitVec 8) × Nat) :=
  match GoLean.Encoding.Binary.bigUint32 input with
  | none => .error "short"
  | some word => .ok (input.drop 4, word)

theorem consumeUint32_short (input : List (BitVec 8)) (short : input.length < 4) :
    consumeUint32 input = .error "short" := by
  unfold consumeUint32 GoLean.Encoding.Binary.bigUint32
  rw [GoLean.Encoding.Binary.readWord_short true 4 input short]

theorem consumeUint32_suffix (a b c d : BitVec 8) (tail : List (BitVec 8)) :
    consumeUint32 (a :: b :: c :: d :: tail) =
      .ok (tail, ((a.toNat * 256 + b.toNat) * 256 + c.toNat) * 256 + d.toNat) := by
  have enough : ¬ tail.length + 1 + 1 + 1 + 1 < 4 := by omega
  simp [consumeUint32, GoLean.Encoding.Binary.bigUint32,
    GoLean.Encoding.Binary.readWord, enough, Nat.mul_comm]

end GoLean.Crypto.Sha1
