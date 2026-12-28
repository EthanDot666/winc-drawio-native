# Official transform acceptance
2026-12-28 20:28–20:32 UTC+08, actual Classic editor: previous synthetic
Page-2 Arrange fixture. Feishu round goal sent before work began.

- Selected parallelogram (x340,y140,w120,h60), set Rotation Angle to 30°.
  Shape rotated around center without changing stored geometry.
- Horizontal flip retained angle 30°, mirrored shape in its local bounds.
  Actual style `rotation=30;flipH=1;legacyAnchorPoints=0;`.
- Enabling constrain proportions set `aspect=fixed;`; changing width to
  160 changed height to 80 and retained x340/y140.
- Selected document (x570,y130,w120,h80); vertical flip moved wavy edge
  to top. "Rotate shape only by 90°" preserved Angle=0°, set
  `direction=south;`, swapped dimensions to w80/h120 and recentered
  x590/y110. Its wave became the left side, despite flipV=1; native
  direction orientation first, then local flip, then arbitrary rotation.
- File → Save as → Download saved `official-transform.drawio`.
  This is an actual upstream file with both synthetic pages; verify exact
  geometry and style flags, transformed hit/handle bounds and safe
  connections, not exact all-stencil/rotated-label fidelity.

Basic direct-layer shapes only for transform mutations; do not rotate
complex nested groups without modelling their child coordinate transforms.
