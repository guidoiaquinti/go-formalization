import GoLean.Encoding.Json.TokenStack
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.TokenStack

private def view (m : Machine) : String :=
  let fingerprint := m.stack.foldl (fun (n : UInt64) entry =>
    1099511628211 * n ^^^ entry.toNat.toUInt64) 14695981039346656037
  s!"{m.stack.length}:{fingerprint}:{m.last.toNat}"

private def status : Outcome → String
  | .ok => "ok"
  | .notString => "name"
  | .invalidNamespace => "namespace"
  | .depth => "depth"
  | .mismatch => "mismatch"
  | .missingValue => "missing"
  | .bounds => "bounds"

private def report (out : Outcome × Machine) : String :=
  status out.1 ++ "|" ++ view out.2

def main : IO Unit := runTuple fun row => do
  let op :: indexValue :: nextValue :: capacity :: copies :: vals := row |
    throw (IO.userError "expected token stack row")
  let lastWord :: fillWord :: words := vals | throw (IO.userError "expected stack entries")
  let explicit ← words.mapM (wordInput 64)
  let extension ← wordInput 64 fillWord
  let last ← wordInput 64 lastWord
  let next ← wordInput 8 nextValue
  let m : Machine := ⟨explicit ++ List.replicate copies.toNat extension,last,
    if capacity < 0 then none else some capacity.toNat⟩
  match op with
  | 0 => return report (appendLiteral m)
  | 1 => return report (appendString m)
  | 2 => return report (appendNumber m)
  | 3 => return report (pushObject m)
  | 4 => return report (popObject m)
  | 5 => return report (pushArray m)
  | 6 => return report (popArray m)
  | 7 => return view (invalidateDisabledNamespaces m)
  | 8 =>
    let after := reset m
    return view after ++ "|" ++ (after.capacity.map toString).getD "nil"
  | 9 =>
    let observed := (index m indexValue).map fun (outer,entry) => s!"{outer}:{entry.toNat}"
    return observed.getD "bounds"
  | _ =>
    let (n,count) := depthLength m
    let delim := String.intercalate "," ((mayAppendDelim m [0,255] next).map toString)
    return s!"{depth m}|{n}:{count}|{needIndent m next}|{needDelim m next}|{delim}|{stateNeedObjectValue m}"
