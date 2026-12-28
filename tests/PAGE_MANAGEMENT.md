# Page management and original duplicate ID compatibility

Official Classic UI was exercised on the existing synthetic Start/Valid
drawing: duplicate Page-1, rename it Example Copy, Move before its
original, remove the temporary copy, and Ctrl+Z restore it. Actual
[official generated two-page XML](fixtures/official-pages-copy.drawio)
was downloaded before the removal for tests.

Important compatibility discovery: the official duplicate uses fresh IDs
for all cells, including root and layer. The native model previously
assumed parent IDs 0/1, so insertion on this official copy was unavailable.
Layer and root recognition now derive from the model structure; grouping,
ungrouping, layer reorder, active layer, insertion, connectors and strict
image-export gate all consume dynamic layer IDs. The native duplicate
uses a random unique page ID and unique copied cell IDs. Known structural
references (parent/source/target and style sourcePort/targetPort) are
remapped; unrelated metadata and literal links stay unchanged. Links
pointing to the original stay pointed there. Arbitrary custom reference
formats are not interpreted or fully migrated. Deletion blocks detected
incoming data:page/id links including URL-encoded forms, direct recognized
page-ID metadata, duplicate page IDs, and the sole page, and needs an
explicit DELETE confirmation. Other unknown cross-reference formats are
preserved, not claimed to be comprehensively detected.

`page_management_protocol.py` drives the compiled Winc-native helper
against actual original two-page file, duplicates/renames a page, inserts
a shape into the remapped layer, reorders, cancels then confirms removal,
undoes/redoes, navigates, and staged-saves. It validates original pages
unchanged, page count and order, unique copied IDs, and resolved parent
and edge references. `page_management_test.go` verifies compressed
source payloads, unknown XML/link preservation, incoming-link/sole-page/
locked-document guards, bare model support, and independent remapped
root layer/group/reorder/export behavior. The screenshot is from the
compiled native canvas protocol, not the Winc desktop window.
