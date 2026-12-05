namespace GoLean.Image

structure Codec where
  name : Nat
  magic : List Nat
  decode : Bool
  config : Bool
  fails : Bool

/-- Go 1.27.0 image/format.go:37–43, for sequential registrations. -/
def registerFormat (codecs : List Codec) (codec : Codec) : List Codec :=
  codecs ++ [codec]

/-- Go 1.27.0 image/format.go:51–56. True denotes reuse of the reader. -/
def asReader (supportsPeek : Bool) : Bool := supportsPeek

/-- Go 1.27.0 image/format.go:59–69. The byte 63 is a wildcard. -/
def matchMagic (magic input : List Nat) : Bool :=
  magic.length == input.length && (magic.zip input).all fun (want, got) =>
    want == got || want == 63

/-- Go 1.27.0 image/format.go:72–81. The trace records each Peek length.
A flagged reader returns an error at the flagged length. -/
def sniff (codecs : List Codec) (input : List Nat) (errorLength : Option Nat) :
    List Nat × Option Codec :=
  match codecs with
  | [] => ([], none)
  | codec :: tail =>
    let n := codec.magic.length
    if n ≤ input.length && errorLength != some n && matchMagic codec.magic (input.take n) then
      ([n], some codec)
    else
      let (trace, result) := sniff tail input errorLength
      (n :: trace, result)

structure DecodeOutcome where
  name : Nat
  consumed : List Nat
  failure : Nat

private def dispatch (config : Bool) (codecs : List Codec) (bytes : List Nat)
    (errorLength : Option Nat) : DecodeOutcome :=
  let found := (sniff codecs bytes errorLength).2
  match found with
  | some codec =>
    if (if config then codec.config else codec.decode) then
      ⟨codec.name, bytes, if codec.fails then 2 else 1⟩
    else ⟨0, [], 0⟩
  | none => ⟨0, [], 0⟩

/-- Go 1.27.0 image/format.go:93–101. Outcome 0 is ErrFormat, 2 is the callback error. -/
def decodeImage := dispatch false

/-- Go 1.27.0 image/format.go:110–118. -/
def decodeConfig := dispatch true

theorem registerFormat_order (codecs : List Codec) (new : Codec) :
    registerFormat codecs new = codecs ++ [new] := rfl
theorem asReader_reuses : asReader true = true := rfl

theorem matchMagic_wrong_length (magic bytes : List Nat) (different : magic.length ≠ bytes.length) :
    matchMagic magic bytes = false := by simp [matchMagic, different]

theorem sniff_empty (bytes : List Nat) (errorLength : Option Nat) :
    sniff [] bytes errorLength = ([], none) := rfl

theorem decodeImage_no_codec (bytes : List Nat) (errorLength : Option Nat) :
    decodeImage [] bytes errorLength = ⟨0, [], 0⟩ := rfl

theorem decodeConfig_no_codec (bytes : List Nat) (errorLength : Option Nat) :
    decodeConfig [] bytes errorLength = ⟨0, [], 0⟩ := rfl

end GoLean.Image
