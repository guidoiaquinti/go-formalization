import Init

namespace GoLean.Math.Big.NatRandom

structure Receipt where
  value : Option Nat
  draws : Nat
deriving Repr, DecidableEq

private def pack32 : List Nat → Nat
  | [] => 0
  | draw :: rest => draw % 2 ^ 32 + 2 ^ 32 * pack32 rest

-- Each row supplies all the Uint32 calls for one candidate. Go combines
-- consecutive calls into the low and high halves of a 64-bit Word.
def natRandom (limit bits : Nat) : List (List Nat) → Receipt
  | [] => ⟨none, 0⟩
  | attempt :: rest =>
    let candidate := pack32 attempt % 2 ^ bits
    if candidate < limit then ⟨some candidate, attempt.length⟩
    else
      let later := natRandom limit bits rest
      ⟨later.value, attempt.length + later.draws⟩

def intRand (limit : Int) (bits : Nat) (attempts : List (List Nat)) : Receipt :=
  if limit ≤ 0 then ⟨some 0, 0⟩ else natRandom limit.toNat bits attempts

theorem natRandom_rejectsThenConsumes :
    natRandom 5 3 [[7], [6], [4]] = ⟨some 4, 3⟩ := rfl

theorem intRand_nonpositive (limit : Int) (bits : Nat) (attempts : List (List Nat))
    (h : limit ≤ 0) : intRand limit bits attempts = ⟨some 0, 0⟩ := by
  simp [intRand, h]

end GoLean.Math.Big.NatRandom
