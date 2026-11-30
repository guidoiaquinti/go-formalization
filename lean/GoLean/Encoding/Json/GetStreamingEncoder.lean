import GoLean.Encoding.Json.EncoderInit

namespace GoLean.Encoding.Json

/-- The borrowed pool is selected even for a typed-nil bytes.Buffer writer.
Available capacity describes the unused tail of a nonnil bytes.Buffer.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L90-L100 -/
def getStreamingEncoder (writer borrowedID streamingID retainedCapacity : Nat)
    (borrowed : Bool) (available : Option Nat) (multiline : Bool)
    (colon : Option Bool) : Nat × FreshEncoder :=
  if borrowed then
    (borrowedID, resetEncoderState writer 0 available multiline colon none none)
  else
    (streamingID, resetEncoderState writer retainedCapacity none multiline colon none none)

theorem getStreamingEncoder_usesAvailable (writer borrowedID streamingID retained available : Nat)
    (multiline : Bool) (colon : Option Bool) :
    let (id, e) := getStreamingEncoder writer borrowedID streamingID retained true
      (some available) multiline colon
    id = borrowedID ∧ e.capacity = available := ⟨rfl, rfl⟩

theorem getStreamingEncoder_retains (writer borrowedID streamingID retained : Nat)
    (multiline : Bool) (colon : Option Bool) :
    let (id, e) := getStreamingEncoder writer borrowedID streamingID retained false
      none multiline colon
    id = streamingID ∧ e.capacity = retained := ⟨rfl, rfl⟩

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L67-L69 -/
def exportGetStreamingEncoder (writer borrowedID streamingID retainedCapacity : Nat)
    (borrowed : Bool) (available : Option Nat) (multiline : Bool)
    (colon : Option Bool) : Nat × FreshEncoder :=
  getStreamingEncoder writer borrowedID streamingID retainedCapacity borrowed available multiline colon

theorem exportGetStreamingEncoder_forwards (writer borrowedID streamingID retained : Nat)
    (borrowed : Bool) (available : Option Nat) (multiline : Bool) (colon : Option Bool) :
    exportGetStreamingEncoder writer borrowedID streamingID retained borrowed available multiline colon =
      getStreamingEncoder writer borrowedID streamingID retained borrowed available multiline colon := rfl

end GoLean.Encoding.Json
