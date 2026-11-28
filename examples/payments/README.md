# Data Table Gallery compositions

Search the Gallery for **Data Table**, **Payments**, or **数据表组合**. The configuration picker includes both fixed guide previews, eight runnable tutorial steps, and a combined example for the three reusable controls. The original Recent invoices card and the editable Table compositions are still available in Data & display.

The configurations share the native `DataRows`, `TableWith`, checkbox, input, button, and menu APIs. Each configuration keeps its own query, sort, hidden columns, selected row keys, page, scroll offset, and clipboard status. The header checkbox selects only the current page. The selected count includes matching records from other pages.

The Payments demo retains the five fixed payment records and the default ten-row page. Its existing 2- and 5-row options let users exercise pagination on those records. Basic Table, Cell Formatting, and Row Actions use the guide's `728ed52f` record. From the Pagination step onward, the examples add local sample records alongside the fixed records so the default ten-row page has three pages.

The reusable controls support ascending and descending email sort, hiding the email column, restoring it through **View**, and choosing the six documented page sizes. The first- and last-page buttons appear at the desktop breakpoint. View stays available on narrower layouts so users can restore a hidden column. Hiding the focused email column moves focus to View.

The translated preview switches between Arabic, Hebrew, and English without resetting the table. Arabic and Hebrew mirror the table and use the pinned example's Arabic USD format. The column visibility menu follows the source and displays column IDs in English. Styled menus use a separate Flyout, and Native menus use the platform's own menu.

Copy payment ID waits for the native clipboard result before reporting success. Clipboard feedback follows the selected language. Customer and payment details display the fields in the local example.

## Fixed sources

The guide, both previews, and the three reusable controls are pinned to shadcn/ui commit `8ab27715521cbd4f87ae6886cd989cbb678f6de7`. The map records their original blobs, byte counts, and SHA-256 checksums. [Source map](source-map.json)

The native workflow tests cover the tutorial stages, filtered selection, column visibility, sorted-header semantics, focus after hiding a column, pagination and page-size changes, Arabic and Hebrew layout, clipboard refusal and success, and draft retention. Platform screen readers, touch, and the complete visual matrix remain to be verified on real devices.
