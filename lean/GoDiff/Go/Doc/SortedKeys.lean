import GoLean.Go.Doc.SortedKeys
import GoDiff.Math.Bits.Tuple

private def readKeys : Nat → List Int → Except String (List (List UInt8))
  | 0, [] => .ok []
  | count + 1, length :: rest => do
    if length < 0 || rest.length < length.toNat then throw "invalid key length"
    let bytes ← (rest.take length.toNat).mapM fun byte =>
      if 0 ≤ byte && byte < 256 then .ok (UInt8.ofNat byte.toNat) else .error "invalid key byte"
    return bytes :: (← readKeys count (rest.drop length.toNat))
  | _, _ => .error "invalid key count"

def main : IO Unit := runTuple fun row => do
  let present :: count :: data := row | throw (IO.userError "incomplete map")
  let keys ← IO.ofExcept (readKeys count.toNat data)
  let result := GoLean.Go.Doc.sortedKeys (if present == 0 then none else some keys)
  match result with
  | none => return "-1"
  | some keys => return String.intercalate " " (toString keys.length ::
      keys.flatMap fun bytes => toString bytes.length :: bytes.map (toString ∘ UInt8.toNat))
