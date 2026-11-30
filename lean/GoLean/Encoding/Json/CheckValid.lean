namespace GoLean.Encoding.Json

inductive CheckRead (ε : Type) where
  | value | eof | failure (err : ε)

/-- Go 1.27.0 encoding/json/v2_scanner.go:27–44. The buffered read and
end-of-input check are supplied under the legacy decoder options. -/
def checkValid (read : CheckRead ε) (checkEOF : Except ε Unit)
    (offset unread : Int) (unexpectedEnd : Int → ε) (transform : ε → ε) :
    Except ε Unit :=
  match read with
  | .eof => .error (transform (unexpectedEnd (offset + unread)))
  | .failure err => .error (transform err)
  | .value => checkEOF.mapError transform

theorem checkValid_eof (trailing : Except ε Unit) (offset unread : Int)
    (unexpectedEnd : Int → ε) (transform : ε → ε) :
    checkValid .eof trailing offset unread unexpectedEnd transform =
      .error (transform (unexpectedEnd (offset + unread))) := rfl

theorem checkValid_readError (err : ε) (trailing : Except ε Unit) (offset unread : Int)
    (unexpectedEnd : Int → ε) (transform : ε → ε) :
    checkValid (.failure err) trailing offset unread unexpectedEnd transform =
      .error (transform err) := rfl

theorem checkValid_value (trailing : Except ε Unit) (offset unread : Int)
    (unexpectedEnd : Int → ε) (transform : ε → ε) :
    checkValid .value trailing offset unread unexpectedEnd transform =
      trailing.mapError transform := rfl

end GoLean.Encoding.Json
