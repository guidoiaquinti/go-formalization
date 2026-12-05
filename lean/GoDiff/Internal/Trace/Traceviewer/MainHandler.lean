import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.MainHandler

open GoLean.Internal.Trace.Traceviewer

private def parseRanges : List Int → List (String × Int × Int)
  | name :: start :: stop :: rest =>
    (if name == 0 then "" else "<&\"' λ>", start, stop) :: parseRanges rest
  | _ => []

private def parseViews : List Int → List MainView
  | kind :: count :: rest =>
    let length := 3 * count.toNat
    ⟨if kind == 0 then "proc" else "thread", parseRanges (rest.take length)⟩ ::
      parseViews (rest.drop length)
  | _ => []
termination_by row => row.length
decreasing_by simp_wf; omega

def main : IO Unit := runTuple fun row => do
  let (splitNote, links) := mainHandler (parseViews (row.drop 1))
  return String.intercalate "|" ((if splitNote then "split" else "whole") :: links)
