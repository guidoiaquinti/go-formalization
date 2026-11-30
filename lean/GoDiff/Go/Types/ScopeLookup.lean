import GoLean.Go.Types.ScopeLookup
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ScopeLookup

private def binding (id : Int) : Binding :=
  if id == 2 then .lazy else if id == 1 then .object else .empty

private def showBinding : Binding → Nat
  | .empty => 0
  | .object => 1
  | .lazy => 2

private def outcome (id : Int) : Outcome :=
  match id with
  | 0 => .object
  | 1 => .recursive
  | 2 => .unexpectedName
  | 3 => .nilCallbackResult
  | _ => .callbackPanic

private def receipt : Outcome → String
  | .noObject => "nil"
  | .object => "obj"
  | .recursive => "recursive"
  | .unexpectedName => "name"
  | .nilCallbackResult => "nil-callback"
  | .callbackPanic => "callback"

def main : IO Unit := runTuple fun row => do
  match row with
  | [2, callback, parent] =>
    let (first, s, c1) := resolve (.lazy ⟨false, none⟩) 1 (outcome callback) parent.toNat
    let (second, s, c2) := resolve s 1 (outcome callback) parent.toNat
    let .lazy state := s | throw (IO.userError "invalid lazy state")
    return s!"{receipt first}|{receipt second}|{state.objectParent.getD 0}|{c1+c2}"
  | [4, present, _, _, _] =>
    let (res, _, calls) := resolve (.eager (present != 0)) 1 .callbackPanic 0
    return s!"{receipt res}|{calls}"
  | [3, child, parent, grand, pos] =>
    let object := fun (id : Nat) (declPos : Int) =>
      if declPos < 0 then none else some (Object.mk id declPos.toNat)
    let r := lookupParent [(1,object 1 child),(2,object 2 parent),(3,object 3 grand)] pos.toNat
    return match r with
    | none => "0:0"
    | some (s, o) => s!"{s}:{o}"
  | [mode, current, initialized, other, new] =>
    let s : ScopeMap := ⟨initialized != 0, binding current, binding other⟩
    let (inserted, s) := if mode == 0 then (true, insert s (binding new)) else insertLazy s
    return s!"{inserted}|{s.initialized}|{showBinding s.current}|{showBinding s.other}|0"
  | _ => throw (IO.userError "invalid scope lookup fixture")
