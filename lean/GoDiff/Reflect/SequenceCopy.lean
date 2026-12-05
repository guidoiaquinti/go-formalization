import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.SequenceCopy

open GoLean.Reflect.SequenceCopy

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (r : Result) : String :=
  s!"{r.error}:{bytes r.backing}:{bytes r.output}:{if r.shared then 1 else 0}:{r.copied}"

def main : IO Unit := runTuple fun row => do
  let start :: length :: capacity :: source :: amount :: mode :: data := row
    | throw (IO.userError "expected reflect slice fixture")
  let f : Fixture := ⟨data.map Int.toNat, start.toNat, length.toNat, capacity.toNat,
    source.toNat, amount.toNat, mode.toNat⟩
  return String.intercalate " " [render (append f), render (appendSlice f), render (copy f)]
