import Image from "next/image"

/**
 * The illustration column on the sign-in and sign-up cards. It is decoration,
 * so the alt is empty and the content column carries the meaning.
 */
export function AuthPanel() {
  return (
    <div className="relative hidden md:block">
      <Image
        src="/village.jpeg"
        alt=""
        fill
        sizes="(min-width: 768px) 50vw, 100vw"
        className="object-cover object-center"
      />
    </div>
  )
}
