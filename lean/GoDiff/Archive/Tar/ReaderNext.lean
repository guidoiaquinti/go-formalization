import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.ReaderNext

open GoLean.Archive.Tar

private def stateText (s : NextState) : String :=
  s!"{s.cursor}:{s.regular.remaining}:{s.regular.padding}:{s.regular.sticky}"

private def advanceText (v : Advance) : String :=
  let entry := (v.entry.map fun e => s!"file{e.id}:{e.size}:{e.format}:48:416:17:23").getD "-"
  s!"{v.result}:{entry}:{stateText v.state}"

private def steps (a : ArchiveProfile) (advance : ArchiveProfile → NextState → Advance)
    (s : NextState) : List Int → List String
  | [] => []
  | op :: rest =>
    if op < 0 then
      let out := advance a s
      advanceText out :: steps a advance out.state rest
    else
      let out := readBeforeNext a s op.toNat
      s!"read:{out.count}:{out.status}:{out.body}:{stateText out.state}" :: steps a advance out.state rest

private def readFiles : Nat → List Int → IO (List RegularEntry × List Int)
  | 0, tail => pure ([], tail)
  | n+1, id :: size :: format :: body :: tail => do
    let (files, rest) ← readFiles n tail
    return (⟨id.toNat, size.toNat, format.toNat, body.toNat⟩ :: files, rest)
  | _, _ => throw (IO.userError "incomplete regular entry")

def main : IO Unit := runTuple fun row => do
  let failAt :: count :: payload := row | throw (IO.userError "expected tar reader profile")
  let (files, ops) ← readFiles count.toNat payload
  let a := ⟨files, if failAt < 0 then none else some failAt.toNat⟩
  let publicTrace := String.intercalate "," (steps a readerNext {} ops)
  let internalTrace := String.intercalate "," (steps a readerNextInternal {} ops)
  return s!"{publicTrace} | {internalTrace}"
