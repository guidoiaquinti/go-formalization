import Init.Data.List.SplitOn
import Init.Data.BitVec.Basic

namespace GoLean.Net.Url

private abbrev Byte := BitVec 8

/-- The builder is stored in reverse, excluding the initial slash. -/
private def resolveSegments : List (List Byte) → List Byte → Bool → List Byte
  | [], dst, _ => dst.reverse
  | elem :: rest, dst, first =>
    if elem == [46] || elem == [46, 46] then
      let dst := if elem == [46] then dst else (dst.dropWhile (· != 47)).drop 1
      if rest.isEmpty then (47 :: dst).reverse
      else resolveSegments rest dst (elem == [46, 46] && dst.isEmpty)
    else resolveSegments rest (elem.reverse ++ (if first then dst else 47 :: dst)) false

private def finishPath (dst : List Byte) : List Byte :=
  match dst with
  | 47 :: rest => 47 :: rest
  | _ => 47 :: dst

/-- Go 1.27.0 src/net/url/url.go:1046–1098. The separators and dot
    segments are recognized on bytes before any interpretation of escapes. -/
def resolvePath (base ref : List Byte) : List Byte :=
  let full :=
    if ref.isEmpty then base
    else if ref.head? == some 47 then ref
    else ((base.reverse.dropWhile (· != 47)).reverse ++ ref)
  if full.isEmpty then []
  else finishPath (resolveSegments (full.splitOn 47) [] true)

theorem resolvePath_absolute (base other rest : List Byte) :
    resolvePath base (47 :: rest) = resolvePath other (47 :: rest) := by
  simp [resolvePath]

theorem resolvePath_parent (base : List Byte) :
    resolvePath base [47, 97, 47, 98, 47, 46, 46] = [47, 97, 47] := rfl

theorem resolvePath_empty : resolvePath [] [] = [] := rfl

end GoLean.Net.Url
