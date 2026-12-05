import GoLean.Image.YCbCrAccess
import GoLean.Image.Color.YCbCrToRGB

namespace GoLean.Image

/-- Go 1.27.0 image/internal/imageutil/impl.go:16.
Each destination pixel is updated independently for a valid draw rectangle. -/
def drawYCbCr (h : YCbCrHeader) (area : Rectangle) (source : Point)
    (y cb cr : Nat → BitVec 8) (pixels : List (Point × (Int × Int × Int × Int))) :
    Bool × List (Point × (Int × Int × Int × Int)) :=
  if h.ratio < 0 ∨ h.ratio > 3 then (false, pixels)
  else
    (true, pixels.map fun (p, old) =>
      if area.lower.x ≤ p.x ∧ p.x < area.upper.x ∧
          area.lower.y ≤ p.y ∧ p.y < area.upper.y then
        let q := pt (source.x + p.x - area.lower.x) (source.y + p.y - area.lower.y)
        let yi := (yCbCrYOffset 64 h q).toNat
        let ci := (yCbCrCOffset 64 h q).toNat
        let (r, g, b) := Color.yCbCrToRGB (y yi) (cb ci) (cr ci)
        (p, r, g, b, 255)
      else (p, old))

theorem drawYCbCr_unsupported (h : YCbCrHeader) (area : Rectangle) (source : Point)
    (y cb cr : Nat → BitVec 8) (pixels : List (Point × (Int × Int × Int × Int)))
    (unsupported : h.ratio < 0 ∨ h.ratio > 3) :
    drawYCbCr h area source y cb cr pixels = (false, pixels) := by
  simp [drawYCbCr, unsupported]

theorem drawYCbCr_supported (h : YCbCrHeader) (area : Rectangle) (source : Point)
    (y cb cr : Nat → BitVec 8) (pixels : List (Point × (Int × Int × Int × Int)))
    (supported : 0 ≤ h.ratio ∧ h.ratio ≤ 3) :
    (drawYCbCr h area source y cb cr pixels).1 = true ∧
    (drawYCbCr h area source y cb cr pixels).2.length = pixels.length := by
  have valid : ¬ (h.ratio < 0 ∨ h.ratio > 3) := by omega
  simp [drawYCbCr, valid]

theorem drawYCbCr_pixel (h : YCbCrHeader) (area : Rectangle) (source : Point)
    (y cb cr : Nat → BitVec 8) (pixels : List (Point × (Int × Int × Int × Int)))
    (supported : 0 ≤ h.ratio ∧ h.ratio ≤ 3) (index : Nat) (bound : index < pixels.length) :
    (drawYCbCr h area source y cb cr pixels).2[index]? =
      let (p, old) := pixels[index]
      if area.lower.x ≤ p.x ∧ p.x < area.upper.x ∧
          area.lower.y ≤ p.y ∧ p.y < area.upper.y then
        let q := pt (source.x + (p.x - area.lower.x)) (source.y + (p.y - area.lower.y))
        let yi := (yCbCrYOffset 64 h q).toNat
        let ci := (yCbCrCOffset 64 h q).toNat
        let (r, g, b) := Color.yCbCrToRGB (y yi) (cb ci) (cr ci)
        some (p, r, g, b, 255)
      else some (p, old) := by
  have valid : ¬ (h.ratio < 0 ∨ h.ratio > 3) := by omega
  simp only [drawYCbCr, ite_eq_right valid, List.getElem?_map, List.getElem?_eq_getElem bound,
    Option.map_some]
  cases pixels[index]
  simp only [Int.add_sub_assoc]
  split <;> simp_all

end GoLean.Image
