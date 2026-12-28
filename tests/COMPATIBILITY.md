# Draw.io compatibility gate

This gate complements the stable Winc canvas protocol test. The fixtures
are synthetic, generated independently from the published format, **not**
exports made by running the original desktop editor. They include two
named pages, a hidden layer, an orthogonal edge with explicit waypoints,
CJK text, a custom user object and a page link.

Automated checks in `src/compatibility_test.go` cover plain and compressed
XML, untouched page compression, complete graph preservation after one
label edit, SVG plain/URI/base64 encodings, PNG tEXt/zTXt metadata,
plain-image rejection, complex-image export refusal, and a visible
label change in PNG pixels / SVG artwork independent of embedded XML.

Before broadening image save support:

1. Open the plain fixture in original draw.io, confirm all of its visible
   and hidden elements, then use the original editor to create compressed
   and uncompressed .drawio copies and editable PNG/SVG copies with all
   pages embedded. Export a plain image without embedded XML too.
2. In stable Winc on Windows, open separate copies, exercise unchanged
   Save and a one-label edit followed by Save. For unsupported content,
   require explicit refusal; compare the original file bytes against the
   pre-save SHA-256. Do not silently replace them with simplified images.
3. Reopen saved copies in original draw.io / VS Code Draw.io and inspect
   both pages, the hidden layer, the custom data and target of the page
   link, edge endpoints, waypoints and ordering. Compare the decoded
   graph separately from the visual preview. XML whitespace and
   compression bytes may change; semantics must not.
4. If a file image save succeeds, verify the preview displays the changed
   label. An updated XML payload with stale preview is a failure.

References:
- https://github.com/jgraph/drawio/wiki/File-Format
- https://github.com/jgraph/drawio/wiki/Import-and-Export#editable-png-and-svg

The actual Windows host save and reopen in the original editor remain
unverified. These are release acceptance conditions, not passed tests.
