import type { ImgHTMLAttributes } from "react"

import rolesHeroImage from "@/assets/images/roles-hero.png"

export function RolesHeroIllustration(
  props: ImgHTMLAttributes<HTMLImageElement>
) {
  return (
    <img
      src={rolesHeroImage}
      alt=""
      aria-hidden="true"
      width={411}
      height={205}
      {...props}
    />
  )
}
