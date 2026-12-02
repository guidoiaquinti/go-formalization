import GoLean.Crypto.Internal.Fips140Deps.ByteOrder

namespace GoLean.Crypto.Internal.Fips140.Aes

open GoLean.Crypto.Internal.Fips140Deps.ByteOrder (beUint64)

/-- Go 1.27.0 crypto/internal/fips140/aes/ctr.go:28–39.
The expanded AES block is carried as a value supplied by the caller. -/
def newCTR (block : Option α) (iv : List (BitVec 8)) :
    Except String (α × Nat × Nat × Nat) :=
  if iv.length ≠ 16 then .error "bad IV length"
  else match block with
    | none => .error "nil block"
    | some state => .ok (state, (beUint64 (iv.drop 8)).getD 0, (beUint64 iv).getD 0, 0)

theorem newCTR_badLength (block : Option α) (iv : List (BitVec 8))
    (invalid : iv.length ≠ 16) : newCTR block iv = .error "bad IV length" := by
  simp [newCTR, invalid]

theorem newCTR_nil (iv : List (BitVec 8)) (valid : iv.length = 16) :
    newCTR (α := Nat) none iv = .error "nil block" := by
  simp [newCTR, valid]

theorem newCTR_snapshot (block : α) (iv : List (BitVec 8)) (valid : iv.length = 16) :
    newCTR (some block) iv =
      .ok (block, (beUint64 (iv.drop 8)).getD 0, (beUint64 (iv.take 8)).getD 0, 0) := by
  simp [newCTR, valid, GoLean.Crypto.Internal.Fips140Deps.ByteOrder.beUint64_prefix iv]

/-- State reachable through the pointer returned by the exported constructor.
Pointer identity and allocation location are outside this representation. -/
structure CTRRef (α : Type u) where
  contents : α × Nat × Nat × Nat

/-- Go 1.27.0 crypto/internal/fips140/aes/ctr.go:21–27. -/
def newCTRRef (block : Option α) (iv : List (BitVec 8)) : Except String (CTRRef α) :=
  (newCTR block iv).map CTRRef.mk

theorem newCTRRef_contents (block : Option α) (iv : List (BitVec 8)) :
    (newCTRRef block iv).map CTRRef.contents = newCTR block iv := by
  unfold newCTRRef
  cases newCTR block iv <;> rfl

end GoLean.Crypto.Internal.Fips140.Aes
