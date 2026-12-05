import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.WideWrite

open GoLean.Hash.Fnv.WideWrite

private def combine (state : BitVec 64 × BitVec 64) : Nat :=
  state.1.toNat * 2^64 + state.2.toNat

def main : IO Unit := runTuple fun row => do
  let variant :: high :: low :: split :: data := row
    | throw (IO.userError "expected variant, two words, split and data")
  let low ← wordInput 64 low
  let high ← wordInput 64 high
  let data ← data.mapM (wordInput 8)
  let left := data.take split.toNat
  let right := data.drop split.toNat
  let report {σ : Type} (project : σ → Nat) (state : σ)
      (write : σ → List (BitVec 8) → σ × Nat × Option Unit) :=
    let (a, n, e) := write state left
    let (b, m, f) := write a right
    let (c, k, g) := write state data
    s!"{project a} {n} {e.isNone} {project b} {m} {f.isNone} {project c} {k} {g.isNone}"
  match variant with
  | 0 => return report BitVec.toNat low write64
  | 1 => return report BitVec.toNat low write64a
  | 2 => return report combine (high, low) write128
  | 3 => return report combine (high, low) write128a
  | _ => throw (IO.userError "unknown FNV variant")
