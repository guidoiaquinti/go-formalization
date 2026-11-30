import GoLean.Encoding.Json.ObjectNameStack
import GoLean.Encoding.Json.ObjectNamespace
import GoLean.Encoding.Json.Pointer
import GoLean.Encoding.Json.TokenStack

namespace GoLean.Encoding.Json.StackPointer

abbrev Bytes := List Nat
open StateEntryFlags

structure State where
  machine : TokenStack.Machine
  names : ObjectNameStack.Names
  namespaces : ObjectNamespace.Stack

/-- Go 1.27.0 encoding/json/jsontext/state.go:76. -/
def stateReset (s : State) : State :=
  ⟨TokenStack.reset s.machine,ObjectNameStack.reset s.names,
   ObjectNamespace.stackReset s.namespaces⟩

private def arrayToken (entry : TokenStack.Entry) (previous : Bool) : Bytes :=
  let word := BitVec.ofNat 64 (entryLength entry)
  let index := if previous then word-1 else word
  (toString index.toNat).toUTF8.data.toList.map UInt8.toNat

private def appendLevels (s : State) (whereAt : Int) :
    List TokenStack.Entry → Nat → Bytes → Option Bytes
  | [], _, out => some out
  | e :: tail, objectDepth, out => do
    let atLast := tail.isEmpty
    if atLast && (whereAt < 0 && entryLength e == 0 ||
      whereAt == 0 && !needObjectValue e || whereAt > 0 && needObjectName e) then
      return out
    else if isObject e then
      let name ← ObjectNameStack.getUnquoted s.names (Int.ofNat objectDepth)
      appendLevels s whereAt tail (objectDepth+1) (Pointer.appendToken out name)
    else
      let token := arrayToken e (!(atLast && whereAt > 0))
      appendLevels s whereAt tail objectDepth (out ++ [47] ++ token)

/-- Go 1.27.0 encoding/json/jsontext/state.go:181. Names have already
been copied from remote storage. -/
def appendStackPointer (s : State) (out : Bytes) (whereAt : Int) : Option Bytes :=
  appendLevels s whereAt ((s.machine.stack ++ [s.machine.last]).drop 1) 0 out

structure CopiedPointer where
  path : Bytes
  names : ObjectNameStack.Names
  remote : Bytes

private def appendCopying (s : State) (remote out : Bytes) (whereAt : Int) : Option CopiedPointer := do
  let (names,remote) ← ObjectNameStack.copyQuotedBuffer s.names remote
  let path ← appendStackPointer { s with names } out whereAt
  return ⟨path,names,remote⟩

/-- Go 1.27.0 encoding/json/jsontext/encode.go:990. -/
def encoderAppendStackPointer := appendCopying

/-- Go 1.27.0 encoding/json/jsontext/decode.go:1217. -/
def decoderAppendStackPointer := appendCopying

/-- Go 1.27.0 encoding/json/jsontext/encode.go:986. -/
def encoderStackPointer (s : State) (remote : Bytes) : Option CopiedPointer :=
  encoderAppendStackPointer s remote [] (-1)

/-- Go 1.27.0 encoding/json/jsontext/decode.go:1213. -/
def decoderStackPointer (s : State) (remote : Bytes) : Option CopiedPointer :=
  decoderAppendStackPointer s remote [] (-1)

/-- Go 1.27.0 encoding/json/jsontext/encode.go:956. -/
def encoderStackDepth (s : State) : Nat := TokenStack.depth s.machine-1

/-- Go 1.27.0 encoding/json/jsontext/decode.go:1183. -/
def decoderStackDepth (s : State) : Nat := TokenStack.depth s.machine-1

private def stackIndex (s : State) (i : Int) : Option (Nat × Nat) := do
  let (_,e) ← TokenStack.index s.machine i
  let kind := if i == 0 then 0 else if isObject e then 123 else 91
  return (kind,entryLength e)

/-- Go 1.27.0 encoding/json/jsontext/encode.go:973. -/
def encoderStackIndex := stackIndex

/-- Go 1.27.0 encoding/json/jsontext/decode.go:1200. -/
def decoderStackIndex := stackIndex

private def emptyState : State := ⟨{},{},{}⟩

theorem stateReset_root (s : State) :
    (stateReset s).machine.last = 0 ∧ (stateReset s).names.ends = [] := ⟨rfl,rfl⟩

theorem appendStackPointer_root (out : Bytes) (whereAt : Int) :
    appendStackPointer emptyState out whereAt = some out := rfl

theorem encoderAppendStackPointer_root (remote out : Bytes) (whereAt : Int) :
    (encoderAppendStackPointer emptyState remote out whereAt).map CopiedPointer.path = some out := by
  simp [encoderAppendStackPointer,appendCopying,emptyState,ObjectNameStack.copyQuotedBuffer_noNames,
    appendStackPointer,appendLevels]

theorem decoderAppendStackPointer_root (remote out : Bytes) (whereAt : Int) :
    (decoderAppendStackPointer emptyState remote out whereAt).map CopiedPointer.path = some out :=
  encoderAppendStackPointer_root remote out whereAt

theorem encoderStackPointer_root (remote : Bytes) :
    (encoderStackPointer emptyState remote).map CopiedPointer.path = some [] :=
  encoderAppendStackPointer_root remote [] (-1)

theorem decoderStackPointer_root (remote : Bytes) :
    (decoderStackPointer emptyState remote).map CopiedPointer.path = some [] :=
  decoderAppendStackPointer_root remote [] (-1)

theorem encoderStackDepth_root : encoderStackDepth emptyState = 0 := rfl

theorem decoderStackDepth_root : decoderStackDepth emptyState = 0 := rfl

theorem encoderStackIndex_root : encoderStackIndex emptyState 0 = some (0,0) := rfl

theorem decoderStackIndex_root : decoderStackIndex emptyState 0 = some (0,0) := rfl

end GoLean.Encoding.Json.StackPointer
