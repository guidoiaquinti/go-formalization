import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.ReaderRegular

open GoLean.Archive.Tar

private def stateText (r : RegularReader) : String :=
  s!"{r.remaining}:{r.padding}:{r.sticky}:{r.calls}"

private def readText (out : ReadOutcome) : String :=
  let event := (out.event.map fun e => s!"{e.requested}:{e.accepted}:{e.byte}").getD "-"
  s!"{out.count}:{out.status}:{stateText out.state}[{event}]"

private def steps (script : ReaderScript) (state : RegularReader) : List Int → List String
  | [] => []
  | requested :: tail =>
    let next := readerRead script state requested.toNat
    readText next :: steps script next.state tail

def main : IO Unit := runTuple fun row => do
  let prior :: sticky :: size :: flag :: stopCall :: count :: failure :: seed :: reads := row
    | throw (IO.userError "expected regular tar reader profile")
  let prior := (handleRegularFile newReader 48 prior).state
  let start := {prior with sticky := if sticky == 1 then "eof" else if sticky == 2 then "source" else "ok"}
  let setup := handleRegularFile start flag.toNat size
  let script := ⟨stopCall.toNat, count.toNat, if failure == 1 then "eof" else "source", seed.toNat⟩
  let phases := [stateText newReader, s!"{setup.status}:{setup.replaced}:{stateText setup.state}"]
  return String.intercalate " | " (phases ++ steps script setup.state reads)
