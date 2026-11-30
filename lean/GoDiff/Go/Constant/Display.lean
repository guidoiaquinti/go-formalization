import GoLean.Go.Constant.Display
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def split (source : List Nat) : List (List Nat) :=
  match source with
  | [] => [[]]
  | x :: xs =>
    let suffix := split xs
    if x == 1114112 then [] :: suffix else
      match suffix with
      | first :: rest => (x :: first) :: rest
      | [] => [[x]]

private def cells (values : List Nat) : String := String.intercalate "," (values.map toString)
private def pieces (values : List StringBytes) : String := String.intercalate ";" (values.map cells)

def main : IO Unit := runTuple fun fields => do
  let [a, b, c, initial, quote, ia, ib, ial, ibl] := split (fields.map Int.toNat) |
    throw (IO.userError "expected raw pieces and four rendering payloads")
  let tree := StringTree.concat (.concat (.leaf a) (.leaf b)) (.leaf c)
  return String.intercalate "|" [
    pieces (reversePieces [a, b, c]), pieces (appendReversePieces tree [initial]),
    cells (stringDisplay quote), cells (stringExactDisplay quote),
    cells (complexDisplay ia ib), cells (complexExactDisplay ial ibl)]
