import GoLean.Crypto.Internal.ImplementationRegistry
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.ImplementationRegistry

private def nameWire (input : Name) : String :=
  "x" ++ String.intercalate "," (input.map toString)

private def namesWire (names : List Name) : String :=
  String.intercalate "/" (names.map nameWire)

private def entryWire (entry : Entry) : String :=
  s!"{nameWire entry.packageName}:{nameWire entry.implName}:{entry.available}:{entry.toggle}"

private def stateWire (r : Registry) : String :=
  String.intercalate "," (r.toggles.toList.map toString) ++ ";" ++
    String.intercalate "/" (r.entries.map entryWire)

private def dict := #[[],[97],[98],[120,47,121],[255,0],[195,169],[120],[98,97,115,101]]

private def runOp (r : Registry) (op pkg name arg : Int) : Registry × String :=
  let p := dict[pkg.toNat]!
  let n := dict[name.toNat]!
  match op with
  | 0 =>
    match register r p n (if arg < 0 then none else some arg.toNat) with
    | .ok next => (next, "ok")
    | .error reason => (r, "panic:" ++ reason)
  | 1 => (r, namesWire (packages r))
  | 2 => (r, namesWire (names r p))
  | 3 =>
    match available r p n with
    | .ok v => (r, toString v)
    | .error reason => (r, "panic:" ++ reason)
  | 4 =>
    match select r p n with
    | .ok (v, next) => (next, toString v)
    | .error reason => (r, "panic:" ++ reason)
  | 5 => (reset r p, "ok")
  | _ => ({r with toggles := r.toggles.set! arg.toNat (name != 0)}, "ok")

private def walk (r : Registry) : List Int → Option (List String)
  | [] => some []
  | op :: pkg :: name :: arg :: rest => do
    let (next, result) := runOp r op pkg name arg
    let tail ← walk next rest
    return (result ++ "#" ++ stateWire next) :: tail
  | _ => none

def main : IO Unit := runTuple fun row => do
  let a :: b :: c :: rest := row | throw (IO.userError "expected implementation registry fixture")
  let some result := walk ⟨[], #[a != 0, b != 0, c != 0]⟩ rest
    | throw (IO.userError "invalid registry commands")
  return String.intercalate "|" result
