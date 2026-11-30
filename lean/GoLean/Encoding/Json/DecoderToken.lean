import GoLean.Encoding.Json.DecoderDecode

namespace GoLean.Encoding.Json

inductive TokenRead where
  | token (kind : Nat) (raw : String)
  | truncated (unread : List Nat)
  | failure (message : String)

/-- Go 1.27.0 encoding/json/v2_stream.go:220–263. The stream outcome
contains either a token or the unread bytes after a truncated read.
Token payloads and error identities are projected to their text. -/
def decoderToken (state : DecodeState String) (read : TokenRead) (useNumber : Bool)
    (parseFloat : String → Option String) : DecodeState String × Except String String :=
  match state.cached with
  | some err => (state, .error err)
  | none =>
    match read with
    | .failure msg => (state, .error msg)
    | .truncated unread =>
      if unread.all ([32, 13, 10, 9, 44, 58].contains ·) then
        ({state with hadEOF := true}, .error "eof")
      else (state, .error "unexpected EOF")
    | .token kind raw =>
      let result := match kind with
        | 110 => .ok "null"
        | 102 => .ok "false"
        | 116 => .ok "true"
        | 34 => .ok ("string " ++ raw)
        | 48 =>
          if useNumber then .ok ("number " ++ raw)
          else match parseFloat raw with
          | some float => .ok ("float " ++ float)
          | none => .error ("number type " ++ raw)
        | 123 | 125 | 91 | 93 => .ok ("delim " ++ raw)
        | _ => .error "unreachable"
      ({}, result)

theorem decoderToken_cached (message : String) (peek eof : Bool)
    (read : TokenRead) (useNumber : Bool) (parseFloat : String → Option String) :
    decoderToken ⟨some message, peek, eof⟩ read useNumber parseFloat =
      (⟨some message, peek, eof⟩, .error message) := rfl

theorem decoderToken_betweenTokens (parseFloat : String → Option String) :
    decoderToken {} (.truncated [44, 32]) false parseFloat =
      (⟨none, false, true⟩, .error "eof") := rfl

theorem decoderToken_useNumber (raw : String) (parseFloat : String → Option String) :
    decoderToken {} (.token 48 raw) true parseFloat = ({}, .ok ("number " ++ raw)) := rfl

end GoLean.Encoding.Json
