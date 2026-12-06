import type { ImgHTMLAttributes } from "react"

import accountHeroImage from "@/assets/images/account-hero.png"

export function AccountHeroIllustration(
  props: ImgHTMLAttributes<HTMLImageElement>
) {
  return (
    <img
      src={accountHeroImage}
      alt=""
      aria-hidden="true"
      width={400}
      height={200}
      {...props}
    />
  )
}
