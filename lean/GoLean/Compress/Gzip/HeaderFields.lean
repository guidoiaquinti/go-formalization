namespace GoLean.Compress.Gzip

structure FieldResult where
  buffer : List Nat
  calls : List (Bool × List Nat)
  error : Nat

abbrev FieldWriter := Nat → Bool → List Nat → Bool

/-- Go 1.27.0 compress/gzip/gzip.go:101–111. The callback's Boolean
argument distinguishes WriteString from Write, and its result is error presence. -/
def writeBytes (write : FieldWriter) (buffer data : List Nat) : FieldResult :=
  if data.length > 65535 then ⟨buffer,[],1⟩
  else
    let size := [data.length % 256,data.length / 256]
    let buffer := size ++ buffer.drop 2
    if write 0 false size then ⟨buffer,[(false,size)],3⟩
    else ⟨buffer,[(false,size),(false,data)],if write 1 false data then 3 else 0⟩

/-- Go 1.27.0 compress/gzip/gzip.go:116–144. The input is the sequence of
runes seen by Go range over a UTF-8 string, including replacement runes. -/
def writeString (write : FieldWriter) (buffer text : List Nat) : FieldResult :=
  if text.any (fun rune => rune == 0 || rune > 255) then ⟨buffer,[],2⟩
  else
    let stringWrite := !text.any (· > 127)
    if write 0 stringWrite text then ⟨buffer,[(stringWrite,text)],3⟩
    else ⟨0 :: buffer.drop 1,[(stringWrite,text),(false,[0])],
      if write 1 false [0] then 3 else 0⟩

theorem writeBytes_oversize (write : FieldWriter) (buffer data : List Nat)
    (oversize : data.length > 65535) :
    (writeBytes write buffer data).calls = [] := by
  simp [writeBytes, oversize]

theorem writeString_nul (write : FieldWriter) (buffer : List Nat) :
    writeString write buffer [0] = ⟨buffer,[],2⟩ := rfl

end GoLean.Compress.Gzip
