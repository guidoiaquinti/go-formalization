import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileSetPosition

open GoLean.Go.Token

private def interval (name base size : Int) : FileInterval :=
  ⟨name, base, size, if size ≥ 3 then [0, 2] else [0],
    if size ≥ 2 then [⟨1, name + 2, 20, 7⟩] else []⟩

private def render (p : ResolvedPosition) : String :=
  s!"{p.filename},{p.offset},{p.line},{p.column}"

def main : IO Unit := runTuple fun row => do
  let [bits, base1, size1, base2, size2, cache, removed, pos] := row
    | throw (IO.userError "expected file-set lookup fixture")
  let first := interval 1 base1 size1
  let second := interval 2 base2 size2
  let files := [first, second].filter (fun file => file.filename != removed)
  let cached := files.find? (fun file => file.filename == cache)
  let selected := (fileSetFile files cached pos).map FileInterval.filename |>.getD 0
  let raw := fileSetPositionFor bits.toNat files cached pos false
  let adjusted := fileSetPositionFor bits.toNat files cached pos true
  let defaultView := fileSetPosition bits.toNat files cached pos
  return s!"{selected} {render raw} {render adjusted} {render defaultView}"
