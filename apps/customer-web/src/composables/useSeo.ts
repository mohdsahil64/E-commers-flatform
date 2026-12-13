import { BRAND } from '@zolido/shared'

const SUFFIX = `${BRAND}`
const DEFAULT_TITLE = `${SUFFIX} — Premium Fashion & Lifestyle Marketplace`
const DEFAULT_DESC =
  'Shop the latest fashion and lifestyle from trusted sellers on ZOLIDO — a premium multi-vendor marketplace. Fast delivery, easy returns across India.'
const DEFAULT_KEYWORDS =
  'ZOLIDO, ZOLIDO fashion, buy clothes online, fashion marketplace India, men fashion, women fashion, boys wear, girls wear, online shopping'

export interface SeoInput {
  /** Page title. Brand suffix " | ZOLIDO" is appended unless brandSuffix is false. */
  title?: string
  /** When false, title is used exactly as given (already includes the brand). */
  brandSuffix?: boolean
  description?: string
  keywords?: string
  /** robots / googlebot content. Defaults to index, follow. */
  robots?: string
  /** Optional canonical path (defaults to current location pathname). */
  canonicalPath?: string
  ogType?: string
  ogImage?: string
  /** JSON-LD object. Pass null to remove a previous page's structured data. */
  jsonLd?: unknown
}

export function seoOrigin(): string {
  if (typeof window === 'undefined') return 'https://zolido.in'
  const host = window.location.hostname
  if (host === 'zolido.in' || host === 'www.zolido.in') return 'https://zolido.in'
  return window.location.origin
}

function absUrl(url: string): string {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://')) return url
  if (url.startsWith('//')) return `https:${url}`
  const origin = seoOrigin()
  return url.startsWith('/') ? origin + url : `${origin}/${url}`
}

function setMeta(name: string, content: string, attr: 'name' | 'property' = 'name') {
  if (typeof document === 'undefined') return
  let el = document.querySelector<HTMLMetaElement>(`meta[${attr}="${name}"]`)
  if (!el) {
    el = document.createElement('meta')
    el.setAttribute(attr, name)
    document.head.appendChild(el)
  }
  el.setAttribute('content', content)
}

function setCanonical(href: string) {
  if (typeof document === 'undefined') return
  let el = document.querySelector<HTMLLinkElement>('link[rel="canonical"]')
  if (!el) {
    el = document.createElement('link')
    el.setAttribute('rel', 'canonical')
    document.head.appendChild(el)
  }
  el.setAttribute('href', href)
}

function setJsonLd(data: unknown) {
  if (typeof document === 'undefined') return
  const id = 'zolido-jsonld'
  let el = document.getElementById(id) as HTMLScriptElement | null
  if (data == null) {
    el?.remove()
    return
  }
  if (!el) {
    el = document.createElement('script')
    el.id = id
    el.type = 'application/ld+json'
    document.head.appendChild(el)
  }
  el.textContent = JSON.stringify(data)
}

// useSeo centralizes per-page document metadata. Titles read like real
// marketplaces: "<Page> | ZOLIDO". Product/seller/collection pages pass the
// entity name so the tab, Google snippet, and share preview match the item.
export function useSeo(initial?: SeoInput) {
  function set(input: SeoInput) {
    const title = input.title
      ? (input.brandSuffix === false ? input.title : `${input.title} | ${SUFFIX}`)
      : DEFAULT_TITLE
    const desc = input.description || DEFAULT_DESC
    const keywords = input.keywords ?? DEFAULT_KEYWORDS
    const robots = input.robots || 'index, follow'
    const indexed = !/noindex/i.test(robots)
    if (typeof document !== 'undefined') {
      document.title = title
      setMeta('description', desc)
      setMeta('keywords', keywords)
      setMeta('robots', robots)
      setMeta('googlebot', indexed ? 'index, follow, max-image-preview:large, max-snippet:-1' : 'noindex, nofollow, noarchive')
      setMeta('og:title', title, 'property')
      setMeta('og:description', desc, 'property')
      setMeta('og:type', input.ogType || 'website', 'property')
      setMeta('og:site_name', BRAND, 'property')
      setMeta('og:locale', 'en_IN', 'property')
      setMeta('twitter:title', title)
      setMeta('twitter:description', desc)
      setMeta('twitter:card', 'summary_large_image')
      const origin = seoOrigin()
      const path = input.canonicalPath ?? (window.location.pathname || '/')
      const canonical = path.startsWith('http') ? path : origin + (path.startsWith('/') ? path : `/${path}`)
      setCanonical(canonical)
      setMeta('og:url', canonical, 'property')
      const image = absUrl(input.ogImage || `${origin}/og-image.png`)
      if (image) {
        setMeta('og:image', image, 'property')
        setMeta('twitter:image', image)
      }
      setJsonLd(input.jsonLd)
    }
  }

  if (initial) set(initial)

  return { set }
}
