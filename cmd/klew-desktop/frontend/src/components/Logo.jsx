import klewMark from '../assets/klew-mark.png'

export function LogoMark({ className = '' }) {
  return (
    <img
      src={klewMark}
      alt=""
      aria-hidden="true"
      className={`brand-mark ${className}`.trim()}
      draggable={false}
    />
  )
}

/**
 * KLEW on one line, matching klew.dev. K, L and W are Space Grotesk Bold drawn
 * as outlines so they need no font; the middle bar of the E is the one signal
 * that matters.
 */
export function BrandWordmark({ className = '' }) {
  return (
    <svg
      className={['brand-wordmark', className].filter(Boolean).join(' ')}
      viewBox="66 0 2650 700"
      role="img"
      aria-label="KLEW"
    >
      <path d="M66 0H198V278H216L443 0H612L321 345L622 700H448L216 416H198V700H66Z" />
      <path transform="translate(696)" d="M66 0H198V580H518V700H66Z" />
      <path d="M1338 0H1758V125H1338ZM1338 575H1758V700H1338Z" />
      <path className="brand-wordmark-signal" d="M1338 287.5H1758V412.5H1338Z" />
      <path
        transform="translate(1848)"
        d="M30 0H161L229 608H247L335 0H563L651 608H669L737 0H868L776 700H548L458 78H440L350 700H122Z"
      />
    </svg>
  )
}
