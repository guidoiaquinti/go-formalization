import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.MethodSetSet

open GoLean.Go.Doc

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat
private def wire (data : List Nat) : String := String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let store :: declMode :: preserve :: recvMode :: docMode :: raw := row |
    throw (IO.userError "incomplete methodSet.set row")
  let [rawName, rawType, rawArg] := raw.splitOn (-9) |
    throw (IO.userError "invalid methodSet.set fields")
  let name := rawName.map Int.toNat
  let base : ReceiverExpr := .ident (some (rawType.map Int.toNat))
  let arg : RecvParamExpr := .ident (some (rawArg.map Int.toNat))
  let receiver : MethodReceiver := match recvMode with
    | 0 => .absent
    | 1 => .fields []
    | 2 => .fields [none, none]
    | 3 => .fields [none]
    | 4 => .fields [some .other]
    | 5 => .fields [some base]
    | 6 => .fields [some (.star (some base))]
    | 7 => .fields [some (.index base arg)]
    | 8 => .fields [some (.indexList base [arg, .other])]
    | _ => .fields [some .nilIndex]
  let doc := if docMode == 0 then .ok [] else
    if docMode == 1 then .ok (bytes "new doc\n") else .error ()
  let decl := if declMode == 0 then none else
    some ⟨if declMode == 1 then none else some name, 2, receiver, doc⟩
  let old : MethodEntry := ⟨if store == 4 then bytes "old doc" else [], name, 1, [], [], 5⟩
  let map : MethodEntries := fun key =>
    if key != name then none else
    if store == 2 then some none
    else if store >= 3 then some (some old)
    else none
  let result := methodSetSet (if store == 0 then none else some map) decl (preserve == 1)
  let entry := match result.methods.bind (· name) with
    | none => "missing"
    | some none => "nil"
    | some (some entry) => String.intercalate ":" [
      toString entry.decl, wire entry.name, wire entry.doc, wire entry.recv, wire entry.orig, toString entry.level]
  return String.intercalate ":" [if result.panicked then "panic" else "ok",
    if result.consumedDoc && docMode != 0 then "clear" else "keep", entry]
