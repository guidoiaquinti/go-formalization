import GoDiff.Math.Bits.Tuple
import GoLean.Maps.Write

open GoLean.Maps.Write

private def pairs : List Int → IO Entries
  | [] => pure []
  | k :: v :: rest => do return (k, v) :: (← pairs rest)
  | _ => throw (IO.userError "expected key/value pairs")

def main : IO Unit := runTuple fun row => do
  let mode :: count :: fails :: fields := row | throw (IO.userError "expected map write mode")
  let boundary := count.toNat * 2
  let dst : Option Entries ← if count < 0 then pure none else
    pure (some (← pairs (fields.take boundary)))
  let src ← pairs (fields.drop boundary)
  let (result, panicked) := match mode with
    | 0 => copy dst src
    | 1 => insert dst src (fails != 0)
    | _ => collect src (fails != 0)
  let head := if panicked then "panic" else "ok"
  if panicked && mode = 2 then return head
  return match result with
  | none => head ++ " nil"
  | some entries => String.intercalate " " (head :: "map" ::
      (entries.mergeSort fun a b => a.1 ≤ b.1).map (fun (k,v) => s!"{k}:{v}"))
