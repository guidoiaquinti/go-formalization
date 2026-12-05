import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.AllocValue

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [token, nonzero] := row | throw (IO.userError "expected type token and size bit")
  let typ : Option AllocType := if token < 0 then none else some ⟨token.toNat, nonzero == 1⟩
  let (value, next) := gobAllocValue typ 0
  match value with
  | none => return "panic"
  | some v =>
    let second := (gobAllocValue typ next).1.bind AllocValueView.storage
    let fresh := v.storage.isSome && v.storage != second
    return s!"{v.typ} {v.zero.toNat} {v.addressable.toNat} {v.settable.toNat} {v.interfaceable.toNat} {fresh.toNat}"
