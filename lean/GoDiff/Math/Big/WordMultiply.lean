import GoLean.Math.Big.WordMultiply
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.WordMultiply

private def pairWords : List Int → List (Nat × Nat)
  | x :: y :: rest => (x.toNat,y.toNat) :: pairWords rest
  | _ => []

private def pairWire (p : Nat × Nat) : String := s!"{p.1}:{p.2}"

private def vectorWire (v : List Nat × Nat) : String :=
  s!"{v.2}:{String.intercalate "," (v.1.map toString)}"

def main : IO Unit := runTuple fun row => do
  let width :: m :: a :: tag :: raw := row | throw (IO.userError "expected word multiply fixture")
  let w := width.toNat
  let m := m.toNat
  let a := a.toNat
  let pairs := (pairWords raw).map (fun (x,y) => (x, if tag ≥ 3 then x else y))
  let x := pairs.map Prod.fst
  let carry := match tag with
    | 0 => 0
    | 1 => 1
    | 2 => 2 ^ w - 1
    | 3 => m
    | _ => a
  return String.intercalate "|" [
    pairWire (mulWW w m a), pairWire (mulAddWWW w m a carry),
    vectorWire (mulAddVWW w m x a), vectorWire (mulAddVWWGeneric w m x a),
    vectorWire (addMulVVWW w m pairs a), vectorWire (addMulVVWWGeneric w m pairs a),
    vectorWire (addMulVVW w m pairs)]
