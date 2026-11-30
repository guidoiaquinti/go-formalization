import GoLean.Runtime.InterfaceBoxing
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.InterfaceBoxing

private def storage : BoxStorage → String
  | .static i offset => s!"{i}:{offset}"
  | .zero => "zero"
  | .allocated => "allocated"

private def number (b : Box Nat) : String := s!"{storage b.storage}:{b.value}"

private def bytes (xs : List Nat) : String := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | v :: other :: ptr :: present :: cap :: raw =>
    let data := raw.map Int.toNat
    let pointer := if ptr == 0 then none else some other.toNat
    let typed := convT ⟨v.toNat, pointer⟩
    let pointerless := convTnoptr (v.toNat, other.toNat)
    let str := convTstring data
    let slice := convTslice (if present == 0 then none else some ⟨data, cap.toNat⟩)
    let sliceValue := slice.value.map (fun v => s!"{v.capacity}:{bytes v.bytes}") |>.getD "nil"
    return s!"{number (convT16 false v.toNat)}|{number (convT32 false v.toNat)}|{number (convT64 v.toNat)}|{storage typed.storage}:{typed.value.number}:{(typed.value.pointer.map toString).getD "nil"}|{storage pointerless.storage}:{pointerless.value.1}:{pointerless.value.2}|{storage str.storage}:{str.sharesPayload}:{bytes str.value}|{storage slice.storage}:{slice.sharesPayload}:{sliceValue}"
  | _ => throw (IO.userError "invalid runtime interface boxing fixture")
