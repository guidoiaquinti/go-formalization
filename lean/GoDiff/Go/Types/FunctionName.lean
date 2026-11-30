import GoLean.Go.Types.FunctionName
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.FunctionName
open GoLean.Go.Types.PackageFormat (Package packagePrefix)

private def requestedPackage : Nat → Option Package
  | 0 => none
  | 1 => some ⟨"different", "domain/pkg", []⟩
  | _ => some ⟨"empty", "", []⟩

private def qualifier (mode : Nat) : Option String :=
  match mode with
  | 0 => none
  | 1 => some "qual"
  | 2 => some ""
  | _ => some "λ"

private def functionSignature (kind recv : Nat) (q : Option String) : Signature :=
  let recvPkg : Package := ⟨"receiver", "lib/recv", []⟩
  let (qualifierPrefix, calls) := packagePrefix (some recvPkg) q
  match kind with
  | 0 => .absent
  | 1 =>
    .regular (match recv with
      | 0 => .absent
      | 1 => .interfaceType
      | 2 => .rendered (qualifierPrefix ++ "T") calls
      | 3 => .rendered ("*" ++ qualifierPrefix ++ "T") calls
      | 4 => .rendered (qualifierPrefix ++ "Alias") calls
      | 5 => .rendered "int" 0
      | _ => .rendered ("map[" ++ qualifierPrefix ++ "T]" ++ qualifierPrefix ++ "T") (2 * calls))
  | _ => .wrongType

def main : IO Unit := runTuple fun row => do
  let [op, kind, recv, pkgCode, mode, nameCode, prefixCode] := row
    | throw (IO.userError "invalid function name fixture")
  let name := (#["", "F", "λ.限"] : Array String)[nameCode.toNat]?.getD ""
  let initial := (#["", "prefix:", "→"] : Array String)[prefixCode.toNat]?.getD ""
  let pkg := requestedPackage pkgCode.toNat
  let q := if op == 0 then qualifier mode.toNat else none
  let sig := functionSignature kind.toNat recv.toNat q
  let result := if op == 0 then writeFuncName initial name pkg q sig else fullName name pkg sig
  return s!"{result.panicked}:{result.calls}:{result.text}"
