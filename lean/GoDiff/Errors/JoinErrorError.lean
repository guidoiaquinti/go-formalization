import GoDiff.Math.Bits.Tuple
import GoLean.Errors.JoinErrorError

open GoLean.Errors

private partial def decodeChildren : List Int → IO (List JoinErrorChild)
  | [] => pure []
  | 0 :: rest => (none :: ·) <$> decodeChildren rest
  | 1 :: id :: rest => (some (id.toNat, none) :: ·) <$> decodeChildren rest
  | 2 :: id :: n :: rest => do
    let size := n.toNat
    if size > rest.length then throw (IO.userError "incomplete child bytes")
    let bytes := (rest.take size).map Int.toNat
    return some (id.toNat, some bytes) :: (← decodeChildren (rest.drop size))
  | _ => throw (IO.userError "invalid child encoding")

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [0] => pure none
    | 1 :: children => some <$> decodeChildren children
    | _ => throw (IO.userError "invalid receiver encoding")
  let (calls, result) := joinErrorText receiver
  return "calls" ++ String.join (calls.map fun id => s!" {id}") ++
    match result with
    | none => " panic"
    | some bytes => " text" ++ String.join (bytes.map fun b => s!" {b}")
