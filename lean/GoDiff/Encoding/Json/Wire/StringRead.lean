import GoLean.Encoding.Json.Wire.StringRead
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.Wire.StringRead

private def wire (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def issueWire : Issue → String
  | .ok => "ok"
  | .eof => "eof"
  | .utf8 => "utf8"
  | .syntax msg => "syntax:" ++ wire msg

private def consumeWire (r : Consumed) : String := s!"{r.position},{r.flags},{issueWire r.issue}"

def main : IO Unit := runTuple fun row => do
  let flags :: cut :: strict :: opts :: nDst :: nAlias :: raw := row
    | throw (IO.userError "expected JSON string scan fixture")
  let data := raw.map Int.toNat
  let dst := data.take nDst.toNat
  let aliasInput := (data.drop nDst.toNat).take nAlias.toNat
  let input := data.drop (nDst.toNat + nAlias.toNat)
  let bits := opts.toNat
  let strict := strict != 0
  let initial := flags.toNat
  let prior := consumeString initial (input.take cut.toNat) strict
  let resumed := if prior.issue == .eof then
    consumeWire (consumeStringResumable prior.flags input prior.position strict) else "-"
  let unquoted := appendUnquote dst input
  let wrapped := textAppendUnquote dst input
  let wrap := match wrapped.2 with
    | .ok => "ok"
    | .syntactic err => "wrapped:" ++ issueWire err
  let alias := unquoteMayCopy aliasInput true
  let detached := unquoteMayCopy aliasInput false
  let (out, used, issue) := reformatString dst input (bits.testBit 0) (bits.testBit 1) (bits.testBit 2) (bits.testBit 3)
  return String.intercalate "|" [consumeWire (consumeString initial input strict), consumeWire prior, resumed,
    s!"{wire unquoted.1}:{issueWire unquoted.2}", s!"{wire wrapped.1}:{wrap}",
    s!"{alias.2}:{wire alias.1}", s!"{detached.2}:{wire detached.1}",
    s!"{wire out}:{used}:{issueWire issue}"]
