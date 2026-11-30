namespace GoLean.Encoding.Json

structure FreshEncoder where
  writer : Nat
  offset : Nat
  depth : Nat
  capacity : Nat
  multiline : Bool
  colonSpace : Bool
  commaSpace : Bool
  indent : List Nat

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L118-L129
def resetEncoderState (writer suppliedCapacity : Nat) (available : Option Nat) (multi : Bool)
    (colon comma : Option Bool) (indent : Option (List Nat)) : FreshEncoder :=
  ⟨writer, 0, 1, available.getD suppliedCapacity, multi, colon.getD multi, comma.getD false,
    indent.getD (if multi then [9] else [])⟩

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L91-L128
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/internal/jsonopts/options.go#L184-L195
def newTextEncoder (writer : Option Nat) (available : Nat) (multi : Bool)
    (colon comma : Option Bool) (indent : Option (List Nat)) : Except String FreshEncoder :=
  match writer with
  | none => .error "jsontext: invalid nil io.Writer"
  | some id => .ok (resetEncoderState id available none multi colon comma indent)

theorem newTextEncoder_multilineDefaults (id available : Nat) :
    newTextEncoder (some id) available true none none none =
      .ok ⟨id, 0, 1, available, true, true, false, [9]⟩ := rfl

theorem newTextEncoder_explicitColon (id available : Nat) (colon : Bool) :
    (newTextEncoder (some id) available true (some colon) none none).map
      FreshEncoder.colonSpace = .ok colon := rfl

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L101-L129
def resetTextEncoder (valid oldBytesBuffer withinArshal : Bool) (oldCapacity : Nat)
    (writer : Option Nat) (newAvailable : Option Nat) (multi : Bool)
    (colon comma : Option Bool) (indent : Option (List Nat)) : Except String FreshEncoder :=
  if !valid then .error "jsontext: invalid nil Encoder"
  else if writer.isNone then .error "jsontext: invalid nil io.Writer"
  else if withinArshal then .error "jsontext: cannot reset Encoder passed to json.MarshalerTo"
  else
    let capacity := newAvailable.getD (if oldBytesBuffer then 0 else oldCapacity)
    newTextEncoder writer capacity multi colon comma indent

theorem resetTextEncoder_nilPrecedence (alias within : Bool) (capacity : Nat)
    (writer available : Option Nat) (multi : Bool) (colon comma : Option Bool)
    (indent : Option (List Nat)) :
    resetTextEncoder false alias within capacity writer available multi colon comma indent =
      .error "jsontext: invalid nil Encoder" := rfl

theorem resetTextEncoder_newBuffer (alias : Bool) (capacity id available : Nat)
    (multi : Bool) (colon comma : Option Bool) (indent : Option (List Nat)) :
    (resetTextEncoder true alias false capacity (some id) (some available) multi colon comma indent).map
      FreshEncoder.capacity = .ok available := rfl

theorem resetEncoderState_keepsSuppliedBuffer (writer capacity : Nat) (multi : Bool)
    (colon comma : Option Bool) (indent : Option (List Nat)) :
    (resetEncoderState writer capacity none multi colon comma indent).capacity = capacity := rfl

theorem resetEncoderState_usesAvailableBuffer (writer capacity available : Nat) (multi : Bool)
    (colon comma : Option Bool) (indent : Option (List Nat)) :
    (resetEncoderState writer capacity (some available) multi colon comma indent).capacity =
      available := rfl

end GoLean.Encoding.Json
