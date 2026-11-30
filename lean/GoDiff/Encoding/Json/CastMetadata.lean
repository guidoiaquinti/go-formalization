import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.CastMetadata

open GoLean.Encoding.Json.CastMetadata

private def ordinary (identity : Nat) (methods addressMethods : Nat := 0) : Shape :=
  { identity, methods, addressMethods }

private def iface (identity methods : Nat) : Shape :=
  { identity, kind := .interface, methods }

private def pointer (identity elem : Nat) (methods : Nat := 0) (named : Bool := false) : Shape :=
  { identity, kind := .pointer, element := some elem, methods, named }

private def catalog : Array Shape := #[
  iface 0 0, iface 1 1, iface 2 3,
  ordinary 3, ordinary 4, ordinary 5, ordinary 6, ordinary 7,
  ordinary 8 1 1, ordinary 9 0 1, ordinary 10 3 3, ordinary 11,
  pointer 12 3, pointer 13 8 1, pointer 14 9 1, pointer 15 0,
  pointer 16 3 0 true, pointer 17 4, pointer 18 5, pointer 19 6, pointer 20 7,
  iface 21 2]

private def bit (b : Bool) : String := if b then "1" else "0"

def main : IO Unit := runTuple fun row => do
  let [sourceIndex, targetIndex, req, mask, marshal] := row | throw (IO.userError "expected cast fixture")
  let source := catalog[sourceIndex.toNat]!
  let target := catalog[targetIndex.toNat]!
  let a := castableTo source target
  let subset := ([0,1,2,21].zipIdx).filterMap fun (idx, position) =>
    if mask.toNat.testBit position then some catalog[idx]! else none
  let (need, ok) := implements source catalog[req.toNat]!
  let value := newAddressableValue source
  return String.intercalate "|" [
    bit a, toString (assertCastableTo target (marshal != 0)),
    if a then toString (castTo target) else "-", bit (castableToFromAny ([0,3,4,5,6,7].map (catalog[·]!)) target),
    bit need, bit ok, bit (implementsAny source subset), bit value.forcedAddress, bit value.canAddress, bit value.zero, toString value.typeIdentity]
