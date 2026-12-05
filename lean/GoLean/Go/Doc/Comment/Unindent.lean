import GoLean.Go.Doc.Comment.LexicalBytes
import GoLean.Strings.CutPrefix
import GoLean.Strings.TrimSpace

namespace GoLean.Go.Doc.Comment

private abbrev Line := List (BitVec 8)

private def preBlank (line : Line) : Bool := line == [] || line == [10]

private def trimEnds (p : Line → Bool) (lines : List Line) : List Line :=
  ((lines.dropWhile p).reverse.dropWhile p).reverse

private def spaces (line : Line) : Line :=
  line.takeWhile (fun b => b == 32 || b == 9)

private def nextPrefix (indentation line : Line) : Line :=
  if preBlank line then indentation else commonPrefix indentation (spaces line)

private def normalize (indentation line : Line) : Line :=
  let stripped := GoLean.Strings.trimPrefix line indentation
  if (GoLean.Strings.trimSpace stripped).isEmpty then [] else stripped

/-- A non-nil result denotes a fresh slice. Its capacity can exceed the
number of returned lines after trimming the normalized trailing lines. -/
structure Unindented where
  lines : List Line
  capacity : Nat

/-- Go 1.27.0, src/go/doc/comment/parse.go:506–540. -/
def unindent (lines : List Line) : Option Unindented :=
  match trimEnds preBlank lines with
  | [] => none
  | first :: rest =>
    let indentation := rest.foldl nextPrefix (spaces first)
    let fresh := (first :: rest).map (normalize indentation)
    let fromFirst := fresh.dropWhile List.isEmpty
    some ⟨(fromFirst.reverse.dropWhile List.isEmpty).reverse, fromFirst.length⟩

theorem unindent_spec (lines : List Line) :
    unindent lines =
      let kept := trimEnds preBlank lines
      match kept with
      | [] => none
      | first :: rest =>
        let prefixes := (first :: rest.filter (fun line => !preBlank line)).map
          (fun line => line.takeWhile (fun byte => byte == 32 || byte == 9))
        let common := prefixes.drop 1 |>.foldl commonPrefix (prefixes.headD [])
        let mapped := kept.map (normalize common)
        let start := mapped.dropWhile List.isEmpty
        some ⟨(start.reverse.dropWhile List.isEmpty).reverse, start.length⟩ := by
  have fold (lines : List Line) (indentation : Line) :
      lines.foldl nextPrefix indentation =
        ((lines.filter (fun line => !preBlank line)).map
          (fun line => line.takeWhile (fun byte => byte == 32 || byte == 9))).foldl commonPrefix indentation := by
    induction lines generalizing indentation with
    | nil => rfl
    | cons line rest ih =>
      cases blank : preBlank line <;> simp [nextPrefix, blank, ih, spaces]
  simp only [unindent]
  cases kept : trimEnds preBlank lines <;> simp [spaces, fold]

theorem unindent_spaceOnly : (unindent [[32]]).map (fun r => (r.lines, r.capacity)) =
    some ([], 0) := by decide +kernel

theorem unindent_newlineOnly : (unindent [[10]]).isNone = true := by decide +kernel

end GoLean.Go.Doc.Comment
