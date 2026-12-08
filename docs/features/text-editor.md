# Text editor

[ihu documentation](../../README.md) / Working with files

Use the editor for an existing plain-text file, such as a shell script, a Markdown note, or a JSON
configuration file. To inspect a file without changing it, choose [**Preview**](file-previews.md) instead.

1. In the [file explorer](file-explorer.md), double-click the text file or right-click it and choose **Edit**.
2. Make your changes. A dot beside the filename and **Unsaved changes** in the status bar mark edits
   you haven't written to disk.
3. Click **Save**. The unsaved indicator disappears after a successful write. Saving replaces the contents
   of the original file in the selected distro; it doesn't create a Windows copy.
4. Close with **X** when you're done. Closing without saving discards the edits without a confirmation prompt.

If Save reports an error, check the file's permissions and the [selected Linux user](distros-and-users.md).
Keep the editor open until you've saved or copied any text you want to keep.

Use a different editor if you need byte-for-byte preservation: ihu's text read removes whitespace at
the very beginning and end of a file, including a final newline. Don't use **Edit** to save a binary file.
