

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
        {/* Cinematic curtain */}
        <div className="preloader__curtain preloader__curtain--top" />
        <div className="preloader__curtain preloader__curtain--bottom" />

        {/* Top metadata */}
        <div className="preloader__top">
          <span>SHORTIE®</span>
          <span>EST. 2026</span>
        </div>

        {/* Center stage */}
        <div className="preloader__content">
          <div className="preloader__mark">
            {/* <BrandMark className="size-12" /> */}
          </div>

          <div className="preloader__caption">
            <span>A LITTLE MOMENT</span>
            <span>BEFORE WE BEGIN</span>
          </div>

          <div className="preloader__progress">
            <div className="preloader__progress-track">
              <div className="preloader__progress-fill" />
            </div>
          </div>
        </div>

        {/* Bottom metadata */}
        <div className="preloader__bottom">
          <span>AN EXPERIENCE BY SHORTIE</span>
          <span>
            PLEASE WAIT<span className="preloader__dots">...</span>
          </span>
        </div>
      </div>
    </>
  )
}
