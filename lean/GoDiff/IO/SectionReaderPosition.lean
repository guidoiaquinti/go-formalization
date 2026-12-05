import GoDiff.Math.Bits.Tuple
import GoLean.IO.NewSectionReader

open GoLean.IO

private def reviewSeek (state : SectionReaderState Unit) (delta whence : Int) :
    SectionReaderState Unit × String :=
  match sectionReaderSeek state delta whence with
  | .error problem => (state, s!"{problem} {state.offset}")
  | .ok (reported, next) => ({ state with offset := next }, s!"ok {reported} {next}")

def main : IO Unit := runTuple fun row => do
  if let [base, size, d1, w1, d2, w2, d3, w3, d4, w4] := row then
    let (state, first) := reviewSeek (newSectionReader () base size) d1 w1
    let (state, second) := reviewSeek state d2 w2
    let (state, third) := reviewSeek state d3 w3
    let (_, fourth) := reviewSeek state d4 w4
    return s!"{first} | {second} | {third} | {fourth}"
  let [base, size, delta, whence, relative, length, err] := row
    | throw (IO.userError "expected section, seek and read profiles")
  let state := newSectionReader () base size
  let seek := match sectionReaderSeek state delta whence with
    | .error problem => problem
    | .ok (position, _) => s!"ok {position}"
  let readResult := if err = 0 then none else some err
  let (request, n, failure) :=
    sectionReaderReadAt state relative length.toNat (fun _ count => (count, readResult)) 1
  let call := match request with
    | none => "none"
    | some (offset, count) => s!"{offset} {count}"
  return s!"{seek} | {call} {n} {failure.getD 0}"
