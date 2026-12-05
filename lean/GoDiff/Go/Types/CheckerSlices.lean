import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerSlices

open GoLean.Go.Types.CheckerSlices

private def operand (kind type : Int) (n : Int) : IndexOperand :=
  let name := if type == 1 then "uint8" else "int"
  match kind with
  | 0 => .integer name n
  | 1 => .dynamic name
  | 2 => .integralFloat n
  | 3 => .fractional
  | 4 => .nonNumeric
  | _ => .unknown

private def bound (kind n p : Int) : Option Bound :=
  if kind < 0 then none else some ⟨operand kind 0 n, p.toNat⟩

private def base (kind cap : Int) : SliceBase :=
  match kind with
  | 0 => .array "int" cap true
  | 1 => .arrayPointer "int" cap
  | 2 => .slice "named-slice"
  | 3 => .string cap
  | 4 => .array "int" cap false
  | _ => .other

private def scalar (kind : Int) : ScalarKind := if kind == 0 then .integer else .boolean

private def elements : List Int → Option (List Element)
  | [] => some []
  | kind :: n :: p :: value :: vp :: rest => do
    let tail ← elements rest
    return ⟨bound kind n p, p.toNat, scalar value, vp.toNat⟩ :: tail
  | _ => none

private def diagnostics (values : List Diagnostic) : String :=
  String.join (values.map fun d => s!":{d.category}@{d.offset}")

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, kind, capacity, p, lk, l, lp, hk, h, hp, mk, m, mp] =>
    let r := checkerSliceExpr (base kind capacity) p.toNat (bound lk l lp) (bound hk h hp) (bound mk m mp)
    pure (r.type.getD "invalid" ++ diagnostics r.diagnostics)
  | [1, kind, type, limit, n, p] =>
    let r := checkerIndex (operand kind type n) limit p.toNat
    pure (s!"{r.type}:{r.constant.getD (-1)}" ++ diagnostics r.diagnostic.toList)
  | 2 :: length :: target :: rest =>
    let some es := elements rest | throw (IO.userError "incomplete elements profile")
    let r := checkerIndexedElts length (scalar target) es
    pure (s!"{r.extent}" ++ diagnostics r.diagnostics)
  | _ => throw (IO.userError "incomplete checker slice and index profile")
