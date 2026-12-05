import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Reflect.ValueSeq2

open GoLean.Unicode.Utf8 (decodeNonempty decodeRuneInString)

structure Entry where
  index : Nat
  value : Int
  rune : Bool
  addressable : Bool
  alias : Option Nat
  deriving DecidableEq

inductive Iterator where
  | indexed (values : List Int) (addressable : Bool)
  | pointerArray (values : List Int)
  | pointerConsumed
  | stringBytes (bytes : List Nat)

inductive Receiver where
  | ready (iterator : Iterator)
  | unsupported (typeName : String)

def scanString : Nat → Nat → List Nat → List Entry
  | 0, _, _ | _, _, [] => []
  | fuel + 1, index, lead :: rest =>
    let (rune, width) := decodeNonempty lead rest
    ⟨index, rune, true, false, none⟩ :: scanString fuel (index + width) ((lead :: rest).drop width)

def decodedRunes : Nat → List Nat → List (Nat × Nat)
  | 0, _ | _, [] => []
  | fuel + 1, bytes@(_ :: _) =>
    let (rune, width) := decodeRuneInString bytes
    (rune, width) :: decodedRunes fuel (bytes.drop width)

def positionRunes : Nat → List (Nat × Nat) → List Entry
  | _, [] => []
  | index, (rune, width) :: rest => ⟨index, rune, true, false, none⟩ :: positionRunes (index + width) rest

private theorem scanString_decoder (fuel index : Nat) (bytes : List Nat) :
    scanString fuel index bytes = positionRunes index (decodedRunes fuel bytes) := by
  induction fuel generalizing index bytes with
  | zero => rfl
  | succ fuel ih =>
    cases bytes with
    | nil => rfl
    | cons lead rest =>
      simp only [scanString, decodedRunes, decodeRuneInString, positionRunes, ih]

def indexedEntries (values : List Int) (addressable : Bool) : List Entry :=
  values.zipIdx.map fun (value, index) => ⟨index, value, false, addressable, if addressable then some index else none⟩

/-- Go 1.27.0, src/reflect/iter.go:119–164. Reaching the pointer
branch's body replaces the captured pointer with its array Value.
A later use again tries Elem, now on the array. -/
def traverse (iterator : Iterator) (budget : Nat) : Iterator × Except String (List Entry) :=
  match iterator with
  | .indexed values addressable =>
    (iterator, .ok ((indexedEntries values addressable).take (budget + 1)))
  | .pointerArray values =>
    (.pointerConsumed, .ok ((indexedEntries values true).take (budget + 1)))
  | .pointerConsumed => (iterator, .error "reflect: call of reflect.Value.Elem on array Value")
  | .stringBytes bytes => (iterator, .ok ((scanString bytes.length 0 bytes).take (budget + 1)))

def valueSeq2 (receiver : Receiver) : Except String Iterator :=
  match receiver with
  | .ready iterator => .ok iterator
  | .unsupported name => .error ("reflect: " ++ name ++ " cannot produce iter.Seq2[Value, Value]")

theorem valueSeq2_indexed (values : List Int) (addressable : Bool) (budget : Nat) :
    (valueSeq2 (.ready (.indexed values addressable))).map (fun i => (traverse i budget).2) =
      .ok (.ok ((indexedEntries values addressable).take (budget + 1))) := rfl

theorem valueSeq2_string (bytes : List Nat) (budget : Nat) :
    (valueSeq2 (.ready (.stringBytes bytes))).map (fun i => (traverse i budget).2) =
      .ok (.ok ((positionRunes 0 (decodedRunes bytes.length bytes)).take (budget + 1))) := by
  simp only [valueSeq2, Except.map, traverse, scanString_decoder]

theorem valueSeq2_pointer_repeat (values : List Int) (firstBudget secondBudget : Nat) :
    (valueSeq2 (.ready (.pointerArray values))).map (fun i =>
      let (next, first) := traverse i firstBudget
      (first, (traverse next secondBudget).2)) =
      .ok (.ok ((indexedEntries values true).take (firstBudget + 1)),
        .error "reflect: call of reflect.Value.Elem on array Value") := rfl

theorem valueSeq2_unsupported (typeName : String) :
    valueSeq2 (.unsupported typeName) =
      .error ("reflect: " ++ typeName ++ " cannot produce iter.Seq2[Value, Value]") := rfl

end GoLean.Reflect.ValueSeq2
