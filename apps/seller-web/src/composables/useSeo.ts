import { BRAND } from '@zolido/shared'

const DEFAULT_TITLE = 'ZOLIDO Seller Desk'
const DEFAULT_DESC =
  'ZOLIDO seller register — create a seller account and sell fashion on ZOLIDO. Manage products, orders, shipments and settlements in one place.'
const DEFAULT_KEYWORDS =
  'ZOLIDO seller, ZOLIDO seller register, sell on ZOLIDO, become a ZOLIDO seller, ZOLIDO seller login'

export interface SeoInput {
  title?: string
  brandSuffix?: boolean
  description?: string
  keywords?: string
  robots?: string
  canonicalPath?: string
  ogImage?: string
  jsonLd?: unknown
}

export function seoOrigin(): string {
  if (typeof window === 'undefined') return 'https://zolido.in'
  const host = window.location.hostname
  if (host === 'zolido.in' || host === 'www.zolido.in') return 'https://zolido.in'
  return window.location.origin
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

function setJsonLd(data: SeoInput['jsonLd']) {
  if (typeof document === 'undefined') return
  const id = 'zolido-jsonld'
  let el = document.getElementById(id) as HTMLScriptElement | null
  if (!data) {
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

export function useSeo() {
  function set(input: SeoInput) {
    const title = input.title
      ? (input.brandSuffix === false ? input.title : `${input.title} | ${BRAND}`)
      : DEFAULT_TITLE
    const desc = input.description || DEFAULT_DESC
    const keywords = input.keywords ?? DEFAULT_KEYWORDS
    const robots = input.robots || 'index, follow'
    const indexed = !/noindex/i.test(robots)
    if (typeof document === 'undefined') return
    document.title = title
    setMeta('description', desc)
    setMeta('keywords', keywords)
    setMeta('robots', robots)
    setMeta('googlebot', indexed ? 'index, follow, max-image-preview:large, max-snippet:-1' : 'noindex, nofollow, noarchive')
    setMeta('og:title', title, 'property')
    setMeta('og:description', desc, 'property')
    setMeta('og:type', 'website', 'property')
    setMeta('og:site_name', 'ZOLIDO Seller', 'property')
    setMeta('og:locale', 'en_IN', 'property')
    setMeta('twitter:card', 'summary_large_image')
    setMeta('twitter:title', title)
    setMeta('twitter:description', desc)
    const origin = seoOrigin()
    const path = input.canonicalPath ?? (window.location.pathname || '/seller/register')
    const canonical = path.startsWith('http') ? path : origin + (path.startsWith('/') ? path : `/${path}`)
    setCanonical(canonical)
    setMeta('og:url', canonical, 'property')
    const image = input.ogImage || `${origin}/seller/og-image.png`
    setMeta('og:image', image, 'property')
    setMeta('twitter:image', image)
    setJsonLd(input.jsonLd)
  }

  return { set }
}
