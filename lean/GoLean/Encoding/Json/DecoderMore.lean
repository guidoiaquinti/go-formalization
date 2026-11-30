namespace GoLean.Encoding.Json

inductive MoreError where
  | eof | syntax | successfulRead
  deriving BEq

/-- Go 1.27.0 encoding/json/v2_stream.go:268–284. Peek kind and the
fallback read result are supplied. The result includes the cached error and
the peek marker. -/
def decoderMore (kind : Nat) (cached readError : Option MoreError) :
    Bool × Option MoreError × Bool :=
  if kind == 0 then
    let err := cached.or (some (readError.getD .successfulRead))
    (err != some .eof, err, true)
  else (kind != 93 && kind != 125, cached, true)

theorem decoderMore_closers (cached fallback : Option MoreError) :
    decoderMore 93 cached fallback = (false, cached, true) ∧
    decoderMore 125 cached fallback = (false, cached, true) := ⟨rfl, rfl⟩

theorem decoderMore_eof (fallback : Option MoreError) :
    decoderMore 0 (some .eof) fallback = (false, some .eof, true) := rfl

theorem decoderMore_syntax (fallback : Option MoreError) :
    decoderMore 0 (some .syntax) fallback = (true, some .syntax, true) := rfl

end GoLean.Encoding.Json
