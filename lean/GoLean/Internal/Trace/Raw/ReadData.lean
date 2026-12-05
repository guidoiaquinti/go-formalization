import GoLean.Strings.TrimSpace
import GoLean.Strconv.Unquote

namespace GoLean.Internal.Trace.Raw

inductive DataError where
  | malformed
  | invalidQuote

private def trimSpace (input : List Nat) : List Nat :=
  (GoLean.Strings.trimSpace (input.map (BitVec.ofNat 8))).map BitVec.toNat

/-- Go 1.27.0, src/internal/trace/raw/textreader.go:206–216. -/
def readData (line : List Nat) : Except DataError (List Nat) :=
  let key := line.takeWhile (· != 61)
  match line.drop key.length with
  | [] => .error .malformed
  | _ :: value =>
    if trimSpace key != [100, 97, 116, 97] then .error .malformed
    else match GoLean.Strconv.Unquote.unquote (trimSpace value) with
      | none => .error .invalidQuote
      | some payload => .ok payload

theorem readData_missingEquals (line : List Nat)
    (missing : line.drop (line.takeWhile (· != 61)).length = []) :
    readData line = .error .malformed := by
  simp [readData, missing]

theorem readData_payload (line value payload : List Nat)
    (split : line.drop (line.takeWhile (· != 61)).length = 61 :: value)
    (key : trimSpace (line.takeWhile (· != 61)) = [100, 97, 116, 97])
    (decoded : GoLean.Strconv.Unquote.unquote (trimSpace value) = some payload) :
    readData line = .ok payload := by
  simp [readData, split, key, decoded]

end GoLean.Internal.Trace.Raw
