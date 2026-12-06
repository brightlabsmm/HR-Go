import { useId, type SVGProps } from "react"

import trashCanImage from "@/assets/images/trash-can.png"

export function TrashCanIcon(props: SVGProps<SVGSVGElement>) {
  const id = useId()
  const patternId = `trash-can-pattern-${id}`
  const imageId = `trash-can-image-${id}`

  return (
    <svg
      width="80"
      height="80"
      viewBox="0 0 80 80"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden
      {...props}
    >
      <rect width="80" height="80" fill={`url(#${patternId})`} />
      <defs>
        <pattern
          id={patternId}
          patternContentUnits="objectBoundingBox"
          width="1"
          height="1"
        >
          <use
            href={`#${imageId}`}
            transform="matrix(0.00210084 0 0 0.0020966 -0.140756 -0.443949)"
          />
        </pattern>
        <image
          id={imageId}
          width="616"
          height="887"
          preserveAspectRatio="none"
          href={trashCanImage}
        />
      </defs>
    </svg>
  )
}
