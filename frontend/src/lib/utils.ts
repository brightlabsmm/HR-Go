import { createCn } from "cn/config"

/**
 * Font sizes declared as --text-* tokens in styles/globals.css. The class
 * merger only knows Tailwind's built-in sizes, so without this list it reads
 * text-small-1 as a color and drops it, or the real color, from the output.
 */
const FONT_SIZE_TOKENS = [
  "title-1",
  "title-2",
  "subtitle-1",
  "subtitle-2",
  "body-1",
  "body-2",
  "small-1",
  "small-2",
]

export const cn = createCn({
  extend: {
    classGroups: {
      "font-size": [{ text: FONT_SIZE_TOKENS }],
    },
  },
})
