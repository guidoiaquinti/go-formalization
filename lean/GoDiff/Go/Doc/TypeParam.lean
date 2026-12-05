import GoLean.Go.Doc.TypeParam
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Doc

private def readName (length : Int) (row : List Int) : IO (List UInt8 × List Int) := do
  if length < 0 || row.length < length.toNat then throw (IO.userError "invalid name length")
  let bytes ← (row.take length.toNat).mapM fun byte => do
    return UInt8.ofNat (← wordInput 8 byte).toNat
  return (bytes, row.drop length.toNat)

private def readNames : Nat → List Int → IO (List (Option TypeParamIdent))
  | _, [] => pure []
  | fuel + 1, -1 :: tail => do return none :: (← readNames fuel tail)
  | fuel + 1, identity :: length :: tail => do
    let (name, rest) ← readName length tail
    return some ⟨name, identity.toNat⟩ :: (← readNames fuel rest)
  | _, _ => throw (IO.userError "incomplete identifier")

def main : IO Unit := runTuple fun row => do
  let length :: tail := row | throw (IO.userError "missing target")
  let (name, rest) ← readName length tail
  match lookupTypeParam name (← readNames rest.length rest) with
  | .error () => return "-2"
  | .ok none => return "-1"
  | .ok (some id) => return toString id
