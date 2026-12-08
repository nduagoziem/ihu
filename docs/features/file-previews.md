# File previews

[ihu documentation](../../README.md) / Working with files

Right-click a file in the [explorer](file-explorer.md) and choose **Preview** to read it without
changing it. Double-clicking a supported image, PDF, or Word document also opens the viewer.

| File | What the viewer displays |
| --- | --- |
| PNG, JPEG, GIF, WebP, SVG, BMP | An image preview. |
| PDF (`.pdf`) | A scrollable series of rendered pages. All pages load before the preview appears, so a large PDF can take time to open. |
| Word (`.docx`) | The document content converted to HTML. The layout can differ from Word. |
| Plain text, including files without an extension | Read-only text. Use **Preview** explicitly; double-clicking a text file normally opens the editor. |

Legacy `.doc` files don't have a Word renderer; they fall through to the text preview. Opening an
unrecognized binary file as text won't convert it. Close the viewer with **X** or **Esc**.

If a known file won't open, check that the [selected account](distros-and-users.md) can read it in
that distribution. To change a plain-text file rather than preview it, use the [text editor](text-editor.md).
