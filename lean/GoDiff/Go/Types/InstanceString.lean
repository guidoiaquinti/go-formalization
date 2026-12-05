import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.InstanceString

open GoLean.Go.Types.InstanceString

private def field : List Int → IO (String × List Int)
  | len :: raw =>
    if len < 0 || raw.length < len.toNat then throw (IO.userError "bad display length")
    else pure (String.ofList ((raw.take len.toNat).map fun c => Char.ofNat c.toNat), raw.drop len.toNat)
  | [] => throw (IO.userError "expected display length")

private def arguments : Nat → List Int → IO (List String × List Int)
  | 0, raw => pure ([], raw)
  | n+1, raw => do
    let (text, rest) ← field raw
    let (tail, remaining) ← arguments n rest
    return (text :: tail, remaining)

def main : IO Unit := runTuple fun row => do
  let argc :: kind :: raw := row | throw (IO.userError "expected instance fields")
  let (args, raw) ← arguments argc.toNat raw
  let (spelling, tail) ← field raw
  if !tail.isEmpty then throw (IO.userError "unexpected extra display fields")
  let typ := if kind = 0 then TypeDisplay.absent
    else if kind = 1 then .typedNil else .printed spelling
  let output := render (if argc < 0 then none else some args) typ
  return String.intercalate "," (output.toUTF8.data.toList.map fun b => toString b.toNat)
