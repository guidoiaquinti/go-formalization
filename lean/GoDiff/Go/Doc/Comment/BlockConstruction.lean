import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.BlockConstruction

open GoLean.Go.Doc.Comment

private def render (bytes : List (BitVec 8)) : String :=
  String.join (bytes.map fun b => " " ++ toString b.toNat)

private def decode : Nat → List Int → IO (List (List (BitVec 8)))
  | 0, _ => pure []
  | n+1, size :: rest => do
    let line ← (rest.take size.toNat).mapM (wordInput 8)
    return line :: (← decode n (rest.drop size.toNat))
  | _+1, [] => throw (IO.userError "missing line")

def main : IO Unit := runTuple fun row => do
  let mode :: receiver :: raw := row | throw (IO.userError "missing constructor fields")
  if mode == 0 then
    let line ← raw.mapM (wordInput 8)
    match parseHeading (receiver == 1) line with
    | none => return "panic"
    | some (.plain bytes .empty) => return "heading plain" ++ render bytes
    | _ => throw (IO.userError "unexpected heading text")
  else
    let count :: rest := raw | throw (IO.userError "missing line count")
    let lines ← decode count.toNat rest
    return "code" ++ render (parseCode (receiver == 1) lines)
