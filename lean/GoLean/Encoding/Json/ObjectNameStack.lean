import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Encoding.Json.Wire.StringRead

namespace GoLean.Encoding.Json.ObjectNameStack

abbrev Bytes := List Nat

structure Names where
  ends : List Int := []
  unquoted : Bytes := []
  endsCapacity : Option Nat := none
  bytesCapacity : Option Nat := none
  deriving Inhabited

private def invalidOffset : Int := -9223372036854775808

/-- Go 1.27.0 encoding/json/jsontext/state.go:552. The fixture runner uses
64-bit offsets and observes the two backing capacities on reset. -/
def reset (s : Names) : Names :=
  ⟨[],[],s.endsCapacity.filter (· ≤ 64),s.bytesCapacity.filter (· ≤ 1024)⟩

/-- Go 1.27.0 encoding/json/jsontext/state.go:563. -/
def length (s : Names) : Nat := s.ends.length

/-- Go 1.27.0 encoding/json/jsontext/state.go:670. -/
def ensureCopiedBuffer (s : Names) : Bool := (s.ends.getLast?.getD 0) ≥ 0

private def start (s : Names) (i : Nat) : Option Nat :=
  if i == 0 then some 0
  else
    (s.ends[i-1]?).bind fun off => if off < 0 then none else some off.toNat

/-- Go 1.27.0 encoding/json/jsontext/state.go:571. -/
def getUnquoted (s : Names) (i : Int) : Option Bytes := do
  if !ensureCopiedBuffer s || i < 0 then none else pure ()
  let startOffset ← start s i.toNat
  let untilOffset ← s.ends[i.toNat]?
  if untilOffset < Int.ofNat startOffset || untilOffset.toNat > s.unquoted.length then none
  else some ((s.unquoted.drop startOffset).take (untilOffset.toNat-startOffset))

/-- Go 1.27.0 encoding/json/jsontext/state.go:583. -/
def push (s : Names) : Names := { s with ends := s.ends ++ [invalidOffset] }

private def setLast (s : Names) (n : Int) : Option Names :=
  if s.ends.isEmpty then none else some { s with ends := s.ends.set (s.ends.length-1) n }

/-- Go 1.27.0 encoding/json/jsontext/state.go:590. -/
def replaceLastQuotedOffset (s : Names) (off : Int) : Option Names := setLast s (-off-1)

/-- Go 1.27.0 encoding/json/jsontext/state.go:601. -/
def replaceLastUnquotedName (s : Names) (name : Bytes) : Option Names := do
  if !ensureCopiedBuffer s then none else pure ()
  let startOffset ← start s (s.ends.length-1)
  let unquoted := s.unquoted.take startOffset ++ name
  setLast { s with unquoted } (Int.ofNat unquoted.length)

/-- Go 1.27.0 encoding/json/jsontext/state.go:613. -/
def clearLast (s : Names) : Option Names := setLast s invalidOffset

/-- Go 1.27.0 encoding/json/jsontext/state.go:618. -/
def pop (s : Names) : Option Names :=
  if s.ends.isEmpty then none else some { s with ends := s.ends.dropLast }

/-- Go 1.27.0 encoding/json/jsontext/state.go:630. Each pending name
is decoded into owned storage, and any invalidated opening quote is repaired
in the caller-provided remote buffer. -/
def copyQuotedBuffer (s : Names) (remote : Bytes) : Option (Names × Bytes) := do
  let first := s.ends.length-(s.ends.reverse.takeWhile (· < 0)).length
  let mut names := s
  let mut remote := remote
  for i in [first:s.ends.length] do
    let offset ← names.ends[i]?
    let startOffset ← start names i
    if i+1 == names.ends.length && offset == invalidOffset then
      names := { names with ends := names.ends.set i (Int.ofNat startOffset) }
    else
      let pos := (-offset-1).toNat
      let head ← remote[pos]?
      if head == 35 then remote := remote.set pos 34
      let quoted := remote.drop pos
      let simple := Wire.consumeSimpleString quoted
      let previous := names.unquoted.take startOffset
      let added := if simple > 0 then previous ++ (quoted.drop 1).take (simple-2)
                    else (Wire.StringRead.appendUnquote previous quoted).1
      names := { names with ends := names.ends.set i (Int.ofNat added.length), unquoted := added }
  return (names,remote)

theorem reset_clears (s : Names) : (reset s).ends = [] ∧ (reset s).unquoted = [] :=
  ⟨rfl,rfl⟩

theorem length_empty (data : Bytes) : length { unquoted := data } = 0 := rfl

theorem ensureCopiedBuffer_pendingZero :
    ensureCopiedBuffer { ends := [-1] } = false := rfl

theorem getUnquoted_empty : getUnquoted {} 0 = none := rfl

theorem push_offset (s : Names) : (push s).ends = s.ends ++ [invalidOffset] := rfl

theorem replaceLastQuotedOffset_zero :
    (replaceLastQuotedOffset { ends := [0] } 0).map Names.ends = some [-1] := rfl

theorem replaceLastUnquotedName_first (old name : Bytes) :
    (replaceLastUnquotedName { ends := [0], unquoted := old } name).map Names.unquoted =
      some name := rfl

theorem clearLast_offset : (clearLast { ends := [0] }).map Names.ends = some [invalidOffset] := rfl

theorem pop_empty : pop {} = none := rfl

theorem copyQuotedBuffer_noNames (data : Bytes) :
    copyQuotedBuffer {} data = some ({},data) := by
  simp [copyQuotedBuffer]

end GoLean.Encoding.Json.ObjectNameStack
