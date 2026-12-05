import GoDiff.Math.Bits.Tuple
import GoLean.IO.NewSectionReader

open GoLean.IO

def main : IO Unit := runTuple fun row => do
  let [base, size, length, available, err] := row | throw (IO.userError "expected section and read profile")
  let state := newSectionReader () base size
  let failure := if err = 0 then none else some err
  return match sectionReaderRead state length.toNat (fun _ count => (min count available.toNat, failure)) 1 with
  | .error _ => "bounds panic"
  | .ok (request, n, err, next) =>
    let call := match request with
      | none => "none"
      | some (offset, count) => s!"{offset} {count}"
    s!"{call} {n} {err.getD 0} {next}"
