namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/arshal.go:179–189. The streaming encoder
receives the newline-suppression flag. Writer effects are retained on error. -/
def marshalWrite (encode : Bool → σ → σ × Option ε) (legacy : Bool)
    (transform : ε → ε) (writer : σ) : σ × Option ε :=
  let (next, err) := encode true writer
  (next, if legacy then err.map transform else err)

theorem marshalWrite_v2 (encode : Bool → σ → σ × Option ε)
    (transform : ε → ε) (writer : σ) :
    marshalWrite encode false transform writer = encode true writer := by
  cases h : encode true writer
  simp [marshalWrite, h]

theorem marshalWrite_legacyError (encode : Bool → σ → σ × Option ε)
    (transform : ε → ε) (writer next : σ) (err : ε)
    (failed : encode true writer = (next, some err)) :
    marshalWrite encode true transform writer = (next, some (transform err)) := by
  simp [marshalWrite, failed]

end GoLean.Encoding.Json
