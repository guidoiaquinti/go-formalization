import GoLean.Internal.Trace.Raw.NextLine
import GoLean.Internal.Trace.Version
import GoLean.Strconv.ParseIntegers

namespace GoLean.Internal.Trace.Raw

open GoLean.Internal.Trace.Version (valid)
open GoLean.Strconv.ParseIntegers (parseUint)

private def headerVersion (line : List Nat) : Nat × BitVec 32 :=
  let trace := readToken line
  if trace.1 != [84, 114, 97, 99, 101] then (3, 0)
  else
    let versionToken := readToken trace.2
    if versionToken.1.take 4 != [71, 111, 49, 46] then (4, 0)
    else
      let parsed := parseUint 64 (versionToken.1.drop 4) 10 64
      let version := BitVec.ofNat 32 parsed.1
      if parsed.2 != .ok then (5, 0)
      else if !valid version then (6, version)
      else if !(trimTokenSpace versionToken.2).isEmpty then (7, version)
      else (0, version)

/-- Go 1.27.0, src/internal/trace/raw/textreader.go:29–60.
Returns the selected version and remaining scanner lines, or an error category. -/
def newTextReader (failed : Bool) (lines : List (List Nat)) :
    Nat × BitVec 32 × List (List Nat) :=
  match nextLine failed lines with
  | (.eof, tail) => (1, 0, tail)
  | (.scannerError, tail) => (2, 0, tail)
  | (.line line, tail) =>
    let header := headerVersion line
    (header.1, header.2, tail)

theorem newTextReader_empty (failed : Bool) :
    newTextReader failed [] = (if failed then 2 else 1, 0, []) := by
  cases failed <;> rfl

set_option maxHeartbeats 1000000 in
theorem newTextReader_supported (failed : Bool) (lines : List (List Nat))
    (ok : (newTextReader failed lines).1 = 0) :
    valid (newTextReader failed lines).2.1 = true := by
  unfold newTextReader at *
  split at ok
  · contradiction
  · contradiction
  · dsimp only [headerVersion] at ok ⊢
    split at ok
    · contradiction
    · split at ok
      · contradiction
      · split at ok
        · contradiction
        · split at ok
          · contradiction
          · split at ok
            · contradiction
            · simp_all

end GoLean.Internal.Trace.Raw
