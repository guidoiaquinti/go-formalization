namespace GoLean.Encoding.Json

private def restoreIndent (pfx unitBytes : List Nat) : Nat → List Nat → List Nat
  | 0, bytes => bytes
  | _ + 1, [] => []
  | fuel + 1, 10 :: rest =>
    let spaces := (rest.takeWhile (· == 32)).length
    let head := pfx.take spaces
    let remaining := spaces - head.length
    let fill := (List.replicate remaining unitBytes).flatten.take remaining
    10 :: head ++ fill ++ restoreIndent pfx unitBytes fuel (rest.drop spaces)
  | fuel + 1, b :: rest => b :: restoreIndent pfx unitBytes fuel rest

/-- Go 1.27.0 encoding/json/v2_indent.go:91–131. The formatter receives
normalized options. Its result excludes trailing source whitespace. On
the supported domain each placeholder run can be restored in full. -/
def appendIndent (dst source pfx unitBytes : List Nat)
    (formatted : Except ε (List Nat)) : List Nat × Except ε Unit :=
  match formatted with
  | .error err => (dst, .error err)
  | .ok body =>
    let suffix := (source.reverse.takeWhile ([32, 9, 13, 10].contains ·)).reverse
    let content := body ++ suffix
    let legacy := (pfx ++ unitBytes).any (fun b => b != 32 && b != 9)
    let result := if legacy then restoreIndent pfx unitBytes content.length content else content
    (dst ++ result, .ok ())

theorem appendIndent_failure (dst source pfx unitBytes : List Nat) (err : ε) :
    appendIndent dst source pfx unitBytes (.error err) = (dst, .error err) := rfl

theorem appendIndent_partialPlaceholder (dst : List Nat) :
    appendIndent (ε := ε) dst [110, 117, 108, 108, 10, 32, 32, 32, 32]
      [62] [97, 98] (.ok [110, 117, 108, 108]) =
        (dst ++ [110, 117, 108, 108, 10, 62, 97, 98, 97], .ok ()) := rfl

end GoLean.Encoding.Json
