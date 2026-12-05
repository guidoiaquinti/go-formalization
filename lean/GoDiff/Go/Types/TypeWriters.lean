import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.TypeWriters

open GoLean.Go.Types.TypeWriters

private def basics : Array String := #["int", "string", "bool", "float64", "byte"]
private def names : Array String := #["", "x", "y", "First", "Second", "result", "ok"]
private def tags : Array String := #["", "\"json:\\\"first\\\"\"", "\"note\\tvalue\""]

private partial def shape : List Int → Option (Shape × List Int)
  | 0 :: n :: rest => some (.basic (basics[n.toNat]?.getD ""),rest)
  | 1 :: n :: rest => some (.named n.toNat (if n == 0 then "HostNum" else "DepNum"),rest)
  | 2 :: rest => (shape rest).map fun (t,left) => (.pointer t,left)
  | 3 :: rest => (shape rest).map fun (t,left) => (.slice t,left)
  | 4 :: n :: rest => (shape rest).map fun (t,left) => (.array n.toNat t,left)
  | 5 :: rest => do
    let (a,left) ← shape rest
    let (b,tail) ← shape left
    return (.mapping a b,tail)
  | 6 :: dir :: rest => (shape rest).map fun (t,left) => (.channel dir.toNat t,left)
  | 7 :: tag :: rest => do
    let (a,left) ← shape rest
    let (b,tail) ← shape left
    return (.structure [("First",tags[tag.toNat]?.getD "",a),("Second","",b)],tail)
  | _ => none

private def parameters : Nat → List Int → Option (List (String × Shape) × List Int)
  | 0, rest => some ([],rest)
  | n+1, name :: rest => do
    let (t,left) ← shape rest
    let (xs,tail) ← parameters n left
    return ((names[name.toNat]?.getD "",t) :: xs,tail)
  | _+1, [] => none

def main : IO Unit := runTuple fun row => do
  let mode :: initial :: pc :: rc :: variadic :: rest := row |
    throw (IO.userError "incomplete type writer profile")
  let prefixText := if initial == 0 then "" else if initial == 1 then "prior> " else "type="
  let some (t,left) := shape rest | throw (IO.userError "invalid type shape")
  let some (ps,tail) := parameters pc.toNat left | throw (IO.userError "invalid parameter shape")
  let some (rs,[]) := parameters rc.toNat tail | throw (IO.userError "invalid result shape")
  let signature := Shape.signature ps rs (variadic == 1)
  return String.intercalate "|" [
    typeString mode.toNat t, writeType prefixText mode.toNat t,
    typeString mode.toNat signature, writeType prefixText mode.toNat signature,
    writeSignature prefixText mode.toNat ps rs (variadic == 1)]
