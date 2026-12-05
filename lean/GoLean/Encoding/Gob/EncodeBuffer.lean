namespace GoLean.Encoding.Gob

abbrev EncBuffer := List Nat

def encBufferWriteByte (b : EncBuffer) (value : Nat) : EncBuffer := b ++ [value]
def encBufferWrite (b : EncBuffer) (data : List Nat) : EncBuffer × Nat := (b ++ data,data.length)
def encBufferWriteString (b : EncBuffer) (data : List Nat) : EncBuffer := b ++ data
def encBufferLen (b : EncBuffer) : Nat := b.length
def encBufferBytes (b : EncBuffer) : List Nat := b
def encBufferReset (_b : EncBuffer) : EncBuffer := []

private def wordBytes (value : Nat) : List Nat :=
  (List.range 8).reverse.map (fun i => (value >>> (8*i)) &&& 255)

def encoderStateEncodeUint (b : EncBuffer) (value : Nat) : EncBuffer :=
  if value ≤ 127 then encBufferWriteByte b value
  else
    let body := (wordBytes value).dropWhile (fun octet => octet == 0)
    (encBufferWrite b ((256-body.length) :: body)).1

def encoderStateEncodeInt (b : EncBuffer) (value : Int) : EncBuffer :=
  let encoded := if value < 0 then (-2*value-1).toNat else (2*value).toNat
  encoderStateEncodeUint b encoded

theorem encBufferWriteByte_example : encBufferWriteByte [1] 255 = [1,255] := rfl
theorem encBufferWrite_example : encBufferWrite [1] [2,3] = ([1,2,3],2) := rfl
theorem encBufferWriteString_example : encBufferWriteString [1] [0,255] = [1,0,255] := rfl
theorem encBufferLen_example : encBufferLen [1,2] = 2 := rfl
theorem encBufferBytes_example : encBufferBytes [1,255] = [1,255] := rfl
theorem encBufferReset_empty (b : EncBuffer) : encBufferReset b = [] := rfl
theorem encoderStateEncodeUint_boundary : encoderStateEncodeUint [3] 128 = [3,255,128] := rfl
theorem encoderStateEncodeInt_boundary : encoderStateEncodeInt [] (-65) = [255,129] := rfl

end GoLean.Encoding.Gob
