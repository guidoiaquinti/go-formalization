namespace GoLean.Encoding.Json

structure EmbeddedFallbackMember where
  name : String
  quoted : String
  value : Except String String

inductive EmbeddedFallbackSource where
  | absent
  | invalidRoot (err : String)
  | raw (members : List EmbeddedFallbackMember) (closing : String)
  | map (members : List EmbeddedFallbackMember)

private def appendFallbackMembers (checkDuplicates : Bool) (closing : String)
    (out : String) (seen : List String) : List EmbeddedFallbackMember → String × String
  | [] => (out, closing)
  | member :: rest =>
    if checkDuplicates && seen.contains member.name then (out, "duplicate")
    else
      let out := out ++ "," ++ member.quoted
      match member.value with
      | .error err => (out, err)
      | .ok token =>
        appendFallbackMembers checkDuplicates closing (out ++ ":" ++ token) (member.name :: seen) rest

/-- Go 1.27.0 arshal_embedded.go:40–166. Models fallback fields after
an explicit object member. Raw token decoding, key quoting, and value
encoding are supplied. A raw closing diagnostic includes the EOF check. -/
def marshalEmbeddedFallbackAll (out : String) (seen : List String)
    (checkDuplicates deterministic : Bool) (source : EmbeddedFallbackSource) : String × String :=
  match source with
  | .absent => (out, "ok")
  | .invalidRoot err => (out, err)
  | .raw members closing => appendFallbackMembers checkDuplicates closing out seen members
  | .map members =>
    let members := if deterministic then members.mergeSort (fun a b => a.name ≤ b.name) else members
    appendFallbackMembers checkDuplicates "ok" out seen members

theorem marshalEmbeddedFallbackAll_duplicateBeforeWrite
    (out : String) (member : EmbeddedFallbackMember) (rest : List EmbeddedFallbackMember)
    (deterministic : Bool) (closing : String) :
    marshalEmbeddedFallbackAll out [member.name] true deterministic (.raw (member :: rest) closing) =
      (out, "duplicate") := by simp [marshalEmbeddedFallbackAll, appendFallbackMembers]

theorem marshalEmbeddedFallbackAll_valueErrorKeepsName (out name quoted err : String)
    (rest : List EmbeddedFallbackMember) :
    marshalEmbeddedFallbackAll out [] false true (.raw (⟨name, quoted, .error err⟩ :: rest) "ok") =
      (out ++ "," ++ quoted, err) := rfl

end GoLean.Encoding.Json
