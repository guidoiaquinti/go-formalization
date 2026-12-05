import GoDiff.Math.Bits.Tuple
import GoLean.Maps.CloneDelete

open GoLean.Maps.CloneDelete

private def pairs : List Int → IO (List (Int × Int))
  | [] => pure []
  | k :: v :: more => do return (k, v) :: (← pairs more)
  | _ => throw (IO.userError "expected key and value pairs")

private def encode : Option (List (Int × Int)) → String
  | none => "nil"
  | some xs => String.intercalate " " ("map" ::
      (xs.mergeSort (fun a b => a.1 ≤ b.1)).map (fun (k,v) => s!"{k}:{v}"))

def main : IO Unit := runTuple fun row => do
  let marker :: threshold :: fields := row | throw (IO.userError "expected marker and threshold")
  let entries ← pairs fields
  let src := if marker = 0 then none else some entries
  let (copied, fresh) := clone src
  let kept := deleteFunc src (fun k v => decide (k + v < threshold))
  let privateResult := (clonePrivate src).elim "panic" (fun values => encode (some values))
  return s!"{encode copied} | {fresh} | {encode kept} | {privateResult}"
