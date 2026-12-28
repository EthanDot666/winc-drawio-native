# Original Arrange selection/spacing acceptance

2026-12-28 20:14 UTC+08, official Classic editor using the earlier synthetic
general shape page. Moved the middle parallelogram diagonally and Shift-clicked
cylinder, parallelogram, document. Arrange displayed 6 align buttons, front/back,
horizontal and vertical distribution and a Spacing checkbox, plus group and snap.

- Top align moved the parallelogram to the top of the selection (130 pt).
- Horizontal distribute without Spacing: centers of the first and last
  objects remained unchanged, the middle center moved to their midpoint.
- Enabled Spacing and distributed horizontal: left/right **gaps**, not centers,
  became equal, while the first/last objects stayed fixed.
- Middle align moved the 60-high parallelogram down by 10 relative to the
  80-high cylinder and document. All centers matched at y=170.
- Official File → Save as → Download fixture `official-arrange-spacing.drawio`
  has exact geometry for the final arranged three shapes, and the previous
  connector page. The earlier official layer gate verified that To front/back
  does not move an object across layers.

Implement these two distribution modes, six alignment axes, direct grid
snap and stable sibling z-order; preserve grouping, connector metadata and
locked/hidden object protection. First increment operates on selected
visible layer-owned ordinary vertices/groups, preserving their parent and
size. Rotated/relative geometry and group-internal layout are not advertised.
