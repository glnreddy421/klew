/** Rows of tiles shown at once before Home pages sideways (more when columns are few). */
export const TILE_ROWS_PER_PAGE = 2
/** A page never holds fewer tiles than this, so narrow windows do not page early. */
export const TILE_MIN_PER_PAGE = 6

/** Narrowest a tile gets before a column is dropped (room for name and icons). */
export const TILE_MIN_WIDTH = 250
export const TILE_GAP = 12

/**
 * Columns: up to 3, or 4 past six contexts; never more than there are tiles,
 * and never so many that a tile drops below TILE_MIN_WIDTH in `width` px.
 */
export function tileColumns(count, width = Infinity) {
  const fit = Math.floor((width + TILE_GAP) / (TILE_MIN_WIDTH + TILE_GAP))
  return Math.max(1, Math.min(count, count > 6 ? 4 : 3, fit))
}

/** Splits tiles into pages of two rows (at least six tiles), in reading order. */
export function tilePages(rows, cols = tileColumns(rows.length)) {
  const size = Math.max(TILE_MIN_PER_PAGE, cols * TILE_ROWS_PER_PAGE)
  const pages = []
  for (let i = 0; i < rows.length; i += size) pages.push(rows.slice(i, i + size))
  return pages
}
