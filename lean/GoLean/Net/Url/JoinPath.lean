import GoLean.Net.Url.PathFragment
import GoLean.Path.Filepath.Join

namespace GoLean.Net.Url

private abbrev Byte := BitVec 8

/-- Go 1.27.0 src/net/url/url.go:1253–1271. The receiver models the two
    path fields. The returned path state belongs to the shallow copy. -/
def urlJoinPathResult (receiver : Option URLPart) (elements : List (List Byte)) :
    Option (Except UnescapeError Unit × Option URLPart) := do
  let base ← escapedPath receiver
  let absolute := base.head? == some 47
  let first := if absolute then base else 47 :: base
  let joined := GoLean.Path.Filepath.joinPath false (first :: elements)
  let path := if absolute then joined else joined.drop 1
  let last := elements.getLast?.getD first
  let path := if last.getLast? == some 47 && path.getLast? != some 47 then path ++ [47] else path
  setPath receiver path

/-- The public method discards the private helper's error. -/
def urlJoinPath (receiver : Option URLPart) (elements : List (List Byte)) : Option URLPart :=
  (urlJoinPathResult receiver elements).bind Prod.snd

theorem urlJoinPathResult_preserveSlash :
    urlJoinPathResult (some ⟨[47, 97], []⟩) [[98, 47, 47]] =
      some (.ok (), some ⟨[47, 97, 47, 98, 47], []⟩) := rfl

theorem urlJoinPathResult_invalidEscape :
    urlJoinPathResult (some ⟨[47, 97], [47, 37, 54, 49]⟩) [[37]] =
      some (.error (.escape [37]), some ⟨[47, 97], [47, 37, 54, 49]⟩) := rfl

theorem urlJoinPath_preserveSlash :
    urlJoinPath (some ⟨[47, 97], []⟩) [[98, 47, 47]] =
      some ⟨[47, 97, 47, 98, 47], []⟩ := rfl

theorem urlJoinPath_invalidEscape :
    urlJoinPath (some ⟨[47, 97], [47, 37, 54, 49]⟩) [[37]] =
      some ⟨[47, 97], [47, 37, 54, 49]⟩ := rfl

end GoLean.Net.Url
