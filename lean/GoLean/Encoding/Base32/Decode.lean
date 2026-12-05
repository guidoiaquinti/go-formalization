namespace GoLean.Encoding.Base32

structure Decoding where
  lookup : Nat → Option Nat
  pad : Option Nat

structure Decoded where
  bytes : List Nat
  ended : Bool
  failure : Option Nat

def stripNewlines (source : List Nat) : List Nat :=
  source.filter fun b => b != 10 && b != 13

private def count (digits : Nat) : Nat :=
  match digits with
  | 8 => 5
  | 7 => 4
  | 5 => 3
  | 4 => 2
  | 2 => 1
  | _ => 0

private def unpack (digits : List Nat) : List Nat :=
  let word := (digits ++ List.replicate (8-digits.length) 0).foldl
    (fun word digit => (word <<< 5) ||| digit) 0
  (List.range (count digits.length)).map fun i => (word >>> (8*(4-i))) % 256

private def quantum (enc : Decoding) (total : Nat) (digits : List Nat) :
    List Nat → Except Nat (List Nat × Bool × List Nat)
  | [] =>
    if enc.pad.isSome then .error (total-digits.length)
    else .ok (unpack digits,true,[])
  | byte :: rest =>
    let index := total-rest.length-1
    let j := digits.length
    if byte == enc.pad.getD 255 && j ≥ 2 && rest.length < 8 then
      if rest.length+j < 7 then .error total
      else
        let expected := (rest.take (7-j)).findIdx? (· != enc.pad.getD 255)
        match expected with
        | some k => .error (index+k)
        | none =>
          if j == 3 || j == 6 then .error index
          else .ok (unpack digits,true,rest)
    else
      match enc.lookup byte with
      | none => .error index
      | some digit =>
        let extended := digits ++ [digit]
        if extended.length == 8 then .ok (unpack extended,false,rest)
        else quantum enc total extended rest

private def run (enc : Decoding) (total : Nat) :
    Nat → List Nat → List Nat → Decoded
  | 0, _, output => ⟨output,false,none⟩
  | fuel+1, source, output =>
    if source.isEmpty then ⟨output,false,none⟩
    else
      match quantum enc total [] source with
      | .error offset => ⟨output,false,some offset⟩
      | .ok (bytes, ended, rest) =>
        let output := output ++ bytes
        if ended then ⟨output,true,none⟩
        else run enc total fuel rest output

/-- Go 1.27.0 encoding/base32/base32.go:303–385. The input supplied by
callers of the private method is already stripped of CR and LF. -/
def decodeCore (enc : Decoding) (source : List Nat) : Decoded :=
  run enc source.length source.length source []

def decode (enc : Decoding) (source : List Nat) : List Nat × Option Nat :=
  let result := decodeCore enc (stripNewlines source)
  (result.bytes,result.failure)

def decodeString (enc : Decoding) (source : List Nat) : List Nat × Option Nat :=
  decode enc source

def appendDecode (enc : Decoding) (initial source : List Nat) : List Nat × Option Nat :=
  let (bytes, failure) := decode enc source
  (initial ++ bytes, failure)

theorem decodeCore_empty (enc : Decoding) :
    decodeCore enc [] = ⟨[],false,none⟩ := rfl

theorem decode_empty (enc : Decoding) :
    decode enc [] = ([],none) := rfl

theorem decodeString_empty (enc : Decoding) :
    decodeString enc [] = ([],none) := rfl

theorem appendDecode_prefix (enc : Decoding) (initial source : List Nat) :
    (appendDecode enc initial source).1.take initial.length = initial := by
  simp [appendDecode]

end GoLean.Encoding.Base32
