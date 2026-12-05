namespace GoLean.Encoding.Gob

inductive DecodeTarget
  | pointer | discard | nonpointer | nilPointer | assignable | wrongType

structure DecodeResult where
  status : Nat
  value : Int
  remaining : List Int

/-- Observes signed integer values after reassembly of ordinary complete Gob messages. -/
def decoderDecodeValue (stream : List Int) (target : DecodeTarget) (prior : Int) : DecodeResult :=
  match target with
  | .nonpointer | .nilPointer => ⟨2,prior,stream⟩
  | _ =>
    match stream with
    | [] => ⟨3,prior,[]⟩
    | value :: rest =>
      match target with
      | .discard => ⟨0,prior,rest⟩
      | .wrongType => ⟨4,prior,rest⟩
      | _ => ⟨0,value,rest⟩

/-- Public Decode accepts pointers or a nil interface for discarding. -/
def decoderDecode (stream : List Int) (target : DecodeTarget) (prior : Int) : DecodeResult :=
  match target with
  | .nonpointer | .assignable => ⟨1,prior,stream⟩
  | _ => decoderDecodeValue stream target prior

theorem decoderDecode_preservesStream (stream : List Int) (prior : Int) :
    (decoderDecode stream .nonpointer prior).remaining = stream := rfl
theorem decoderDecodeValue_eof (prior : Int) :
    (decoderDecodeValue [] .pointer prior).value = prior := rfl

end GoLean.Encoding.Gob
