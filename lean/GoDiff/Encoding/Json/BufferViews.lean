import GoLean.Encoding.Json.BufferViews
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.BufferViews

private def bytesWire (data : List Nat) : String :=
  String.intercalate "," (data.map toString)

private def viewWire (v : View) : String :=
  let origin := if v.capacity == 0 then "-" else toString v.start
  s!"{v.nilSlice},{origin},{v.capacity},{bytesWire v.bytes}"

private def optionalView : Option View → String
  | some v => viewWire v
  | none => viewWire ⟨[], 0, 0, true⟩

private def contents (s : Slice) : String :=
  bytesWire (s.backing.getD [])

private def optionWire (r : OptionCell) : String :=
  s!"{r.slot},{r.flags.presence.toNat},{r.flags.values.toNat},{r.limits.1},{r.limits.2}"

def main : IO Unit := runTuple fun row => do
  let rawBase :: pos :: len :: first :: last :: peek :: mode :: nullBuffer :: maxValue :: scratch ::
      presence :: values :: byteLimit :: depth :: raw := row
    | throw (IO.userError "expected JSON buffer fixture")
  let base ← wordInput 64 rawBase
  let storage : Slice := ⟨if nullBuffer != 0 then none else some (raw.map Int.toNat), len.toNat⟩
  let d : DecodeBuffer := ⟨storage, base, first.toNat, last.toNat, peek, mode.toNat⟩
  let e : EncodeBuffer := ⟨storage, base, maxValue.toNat, scratch.toNat⟩
  let flags : GoLean.Encoding.Json.Flags := ⟨BitVec.ofNat 64 presence.toNat, BitVec.ofNat 64 values.toNat⟩
  let invalid := invalidatePreviousRead d
  let avail := availableBuffer e
  let dOpts : OptionCell := ⟨0, flags, (byteLimit, depth)⟩
  let eOpts : OptionCell := ⟨1, flags, (byteLimit, depth)⟩
  return String.intercalate "|" [
    s!"{invalid.previousStart},{invalid.previousEnd},{contents invalid.storage}",
    toString (needMore d pos), toString (decodeOffsetAt d pos).toInt,
    toString (decodePreviousOffsetStart d).toInt, toString (decodePreviousOffsetEnd d).toInt,
    viewWire (previousBuffer d), viewWire (unreadBuffer d), optionalView (previousTokenOrValue d),
    toString (inputOffset d).toInt, viewWire (decoderUnreadBuffer d),
    toString (encodeOffsetAt e pos).toInt, toString (encodePreviousOffsetEnd e).toInt,
    viewWire (unflushedBuffer e), toString (outputOffset e).toInt, s!"{avail.1},{avail.2}",
    optionWire (decoderOptions dOpts), optionWire (decoderStateOptions dOpts),
    optionWire (encoderOptions eOpts), optionWire (encoderStateOptions eOpts)]
