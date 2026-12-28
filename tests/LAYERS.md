# Layer and cross-layer connector acceptance gate

Observed in the official online editor, Classic mode, 2026-12-28.
All objects are synthetic and created specifically for this test.
Official references: https://www.drawio.com/docs/manual/layers/how-layers-work/
and https://www.drawio.com/docs/manual/layers/layers-lock/.

## Fixture

`fixtures/official-layer-locked-reordered.drawio` is the actual file downloaded
from the official editor via File → Save as → Download after exercising the
controls. It is not a generated imitation of an upstream export. It has
two top-level layer cells (Signals and Blocks); FIFO and Lower on Blocks,
Upper and a group containing the CJK label 控制 on Signals, and an orthogonal
connector “request” owned by Signals from FIFO to the child control. The
connector has two explicit waypoints. The two colored rectangles overlap.

The initial setup had Blocks below Signals with both unlocked. For that
variant, reorder the two layer subtrees so Blocks is first in the model,
and remove Blocks' `locked=1;` style. Preserve cell IDs/parents and geometry.

## Actual observed upstream results (the acceptance oracle)

1. With both layers visible and unlocked, Upper (Signals) is in front of
   Lower (Blocks). The grouped 控制 appears with its green fill; the group
   container itself is not a visible filled rectangle. The connector displays.
2. Hide Signals (edge owner): its objects and “request” are not drawn;
   FIFO and Lower remain visible. Show Signals and all reappear.
3. Hide only Blocks (source endpoint layer), leaving Signals visible: FIFO
   and Lower disappear; **the connector also disappears**, even though
   its owning layer and target are still visible. Show Blocks: the connector
   reappears with its original attachment and bends. Thus calculate edge
   visibility from own ancestor visibility AND attached endpoint visibility.
   Do not remove, detach, or reparent the edge just because its endpoint
   is hidden. This fixture directly verifies hiding the source; hiding the
   target alone on a third layer is a future complementary UI test.
4. Lock Blocks via its lock icon: FIFO stays drawn, cannot be selected
   by a click, and dragging from inside FIFO does not move it. Marquee
   spanning both overlapping shapes selects Upper only; Lower remains
   unselected. The diagram's insert controls also become disabled while
   active Blocks is locked. The exported lock is on the layer cell:
   `style="locked=1;"`. A lock is not a visibility property.
5. With Upper selected, To back changes its order within Signals; Upper
   still covers Lower from Blocks. Dragging Signals below Blocks in the
   floating Layers list makes the blue Lower cover the yellow Upper in the
   overlap. The exported root serializes Signals subtree first, Blocks
   subtree second (bottom-to-top order), and preserves edge owner/source/
   target, explicit waypoint coordinates, and group/child parent IDs.
6. The actual output was saved and inspected. Primitive geometry remained
   intact; this does not assert original-editor full file reopening nor
   actual Windows Winc UI tests.

## Implementation acceptance

- A hierarchy-aware index must distinguish layer cells and groups from
  renderable shapes; compute effective visible/locked state by ancestry
  with cycle protection. Determine edge draw/hit visibility separately
  from retained edge metadata. Missing/unresolved endpoints must not be
  conflated with invisible endpoints.
- Layer order is a tree/sibling order, not “all edges before all vertices”
  globally. Hit testing must match visual z-order; invisible and locked
  shapes must be omitted from selectable/mutable sets. Locks must apply
  to selection, drag, resize, label/property editing, delete, paste and
  any operation that would change a locked descendant.
- Hidden-layer image export remains conservative until actual rendering
  and previews are correct; XML saves must preserve data and ownership.
- Use the exact upstream fixture in assertions for hidden-edge behavior,
  click/marquee locks, group/preserved vertex ancestry, and order change.
  Compare serialized XML after hide/show and undo/redo to confirm no
  detach/reparent or waypoint loss. Add UI tests for visibility controls,
  not just XML preservation. Test any changes on copies, not actual user
  diagrams.
