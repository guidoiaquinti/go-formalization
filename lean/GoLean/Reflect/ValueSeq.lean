import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Reflect.ValueSeq

inductive Receiver where
  | integer (descriptor : Nat) (bound : Int)
  | indexed (length : Nat)
  | stringBytes (bytes : List Nat)
  | unsupported (typeName : String)

def stringOffsets : Nat → Nat → List Nat → List Nat
  | 0, _, _ => []
  | _, _, [] => []
  | fuel + 1, index, lead :: rest =>
    let width := (GoLean.Unicode.Utf8.decodeNonempty lead rest).2
    index :: stringOffsets fuel (index + width) ((lead :: rest).drop width)

/-- Go 1.27.0, src/reflect/iter.go:11–27, 38–120. The budget counts
true callbacks before a false one. Integer yield descriptors follow the
input type; aggregate indexes and string offsets are builtin int. -/
def valueSeq (receiver : Receiver) (budget : Nat) : Except String (List (Nat × Nat)) :=
  let emit := fun descriptor indexes => .ok ((indexes.take (budget + 1)).map (fun i => (descriptor, i)))
  match receiver with
  | .integer descriptor bound => emit descriptor (List.range bound.toNat)
  | .indexed length => emit 1 (List.range length)
  | .stringBytes bytes => emit 1 (stringOffsets bytes.length 0 bytes)
  | .unsupported name => .error ("reflect: " ++ name ++ " cannot produce iter.Seq[Value]")

theorem valueSeq_integer (descriptor : Nat) (bound : Int) (budget : Nat) :
    valueSeq (.integer descriptor bound) budget =
      .ok (((List.range bound.toNat).take (budget + 1)).map (fun i => (descriptor, i))) := rfl

theorem valueSeq_indexed (length budget : Nat) :
    valueSeq (.indexed length) budget =
      .ok (((List.range length).take (budget + 1)).map (fun i => (1, i))) := rfl

/-- The specification walks the bytes with the public UTF-8 decoder,
recording each consumed width without tracking an absolute byte offset. -/
def decoderWidths : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, bytes@(_ :: _) =>
    let width := (GoLean.Unicode.Utf8.decodeRuneInString bytes).2
    width :: decoderWidths fuel (bytes.drop width)

def positionsFromWidths : Nat → List Nat → List Nat
  | _, [] => []
  | offset, width :: rest => offset :: positionsFromWidths (offset + width) rest

private theorem stringOffsets_decoder (fuel offset : Nat) (bytes : List Nat) :
    stringOffsets fuel offset bytes = positionsFromWidths offset (decoderWidths fuel bytes) := by
  induction fuel generalizing offset bytes with
  | zero => rfl
  | succ fuel ih =>
    cases bytes with
    | nil => rfl
    | cons lead rest =>
      simp only [stringOffsets, decoderWidths, GoLean.Unicode.Utf8.decodeRuneInString,
        positionsFromWidths, ih]

theorem valueSeq_string_decoder (bytes : List Nat) (budget : Nat) :
    valueSeq (.stringBytes bytes) budget =
      .ok (((positionsFromWidths 0 (decoderWidths bytes.length bytes)).take (budget + 1)).map
        (fun i => (1, i))) := by
  rw [valueSeq, stringOffsets_decoder]

theorem valueSeq_string_offsets (budget : Nat) :
    valueSeq (.stringBytes [65, 195, 169, 255, 66]) budget =
      .ok (([(1,0), (1,1), (1,3), (1,4)] : List (Nat × Nat)).take (budget + 1)) := by
  have offsets : stringOffsets 5 0 [65, 195, 169, 255, 66] = [0,1,3,4] := by decide
  unfold valueSeq
  change Except.ok (((stringOffsets 5 0 [65, 195, 169, 255, 66]).take (budget + 1)).map
    (fun i => (1, i))) = _
  rw [offsets, List.map_take]
  rfl

theorem valueSeq_string_wide (budget : Nat) :
    valueSeq (.stringBytes [226, 130, 172, 240, 159, 153, 130, 65]) budget =
      .ok (([(1,0), (1,3), (1,7)] : List (Nat × Nat)).take (budget + 1)) := by
  have widths : decoderWidths 8 [226, 130, 172, 240, 159, 153, 130, 65] = [3,4,1] := by decide
  rw [valueSeq_string_decoder]
  change Except.ok (((positionsFromWidths 0 (decoderWidths 8 [226, 130, 172, 240, 159, 153, 130, 65])).take
    (budget + 1)).map (fun i => (1, i))) = _
  rw [widths, List.map_take]
  rfl

theorem valueSeq_unsupported (typeName : String) (budget : Nat) :
    valueSeq (.unsupported typeName) budget =
      .error ("reflect: " ++ typeName ++ " cannot produce iter.Seq[Value]") := rfl

end GoLean.Reflect.ValueSeq
