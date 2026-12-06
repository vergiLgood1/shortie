import { BrandMark } from "@/components/brand/mark"

/**
 * A first-visit curtain. The decision runs in a parse-time inline script so the
 * overlay is only painted when it is about to wipe; there is no client
 * component and nothing to tear down.
 */
export function Preloader() {
  return (
    <>
      <script
        dangerouslySetInnerHTML={{
          __html:
            'try{if(!sessionStorage.getItem("shortie:preload")&&!matchMedia("(prefers-reduced-motion: reduce)").matches){document.documentElement.dataset.preload="run";sessionStorage.setItem("shortie:preload","1")}}catch(e){}',
        }}
      />
      <div className="preloader" aria-hidden="true">
        <BrandMark className="size-12" />
      </div>
    </>
  )
}