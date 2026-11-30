import GoLean.Cmd.Compile.Dwarfgen.Metadata
import GoDiff.Math.Bits.Tuple

open GoLean.Cmd.Compile.Dwarfgen.Metadata

private def pairs : List Int → List Range
  | x :: y :: rest => (x, y) :: pairs rest
  | _ => []

private def entries (i : Nat) : List Int → List Entry
  | x :: y :: rest => ⟨x, y, i⟩ :: entries (i + 1) rest
  | _ => []

private def result (value : Bool × String) : String := s!"{value.1}|{value.2}"

private def order (xs : List Entry) : String :=
  String.intercalate "," (xs.map fun e => s!"{e.identity}:{e.scope}:{e.offset}")

def main : IO Unit := runTuple fun row =>
  match row with
  | 0 :: count :: a :: b :: rest =>
    let parentFields := 2 * count.toNat
    let parents := pairs (rest.take parentFields)
    let children := pairs (rest.drop parentFields)
    pure (result (rangesContains parents (a, b)) ++ "|" ++ result (rangesContainsAll parents children))
  | 1 :: i :: j :: rest =>
    let xs := entries 0 rest
    let i := i.toNat
    let j := j.toNat
    let ordering := if xs.isEmpty then "-" else
      s!"{scopeLess xs i j}|{offsetLess xs i j}|{order (scopeSwap xs i j)}|{order (offsetSwap xs i j)}"
    pure s!"{scopeLen xs}|{offsetLen xs}|{ordering}"
  | _ => throw (IO.userError "invalid dwarf metadata fixture")
