import type { RouteLocationNormalized } from 'vue-router'
import type { SeoInput } from '@/composables/useSeo'

const HOME_JSONLD = {
  '@context': 'https://schema.org',
  '@graph': [
    {
      '@type': 'Organization',
      name: 'ZOLIDO',
      legalName: 'Zolido Fashion Hub',
      url: 'https://zolido.in/',
      logo: 'https://zolido.in/zolido-logo.png',
      email: 'support@zolido.in',
      telephone: '+919896963414',
      address: {
        '@type': 'PostalAddress',
        streetAddress: 'Bassdalla',
        addressLocality: 'Punhana',
        addressRegion: 'Haryana',
        postalCode: '122508',
        addressCountry: 'IN',
      },
    },
    {
      '@type': 'WebSite',
      name: 'ZOLIDO',
      url: 'https://zolido.in/',
      potentialAction: {
        '@type': 'SearchAction',
        target: 'https://zolido.in/search?q={search_term_string}',
        'query-input': 'required name=search_term_string',
      },
    },
  ],
}

const HOME: SeoInput = {
  title: 'ZOLIDO — Premium Fashion & Lifestyle Marketplace',
  brandSuffix: false,
  description:
    'Shop men, women, boys and girls fashion on ZOLIDO. Buy clothes, shoes and lifestyle from trusted sellers. Fast delivery and easy returns across India.',
  keywords:
    'ZOLIDO, ZOLIDO fashion, buy clothes online, fashion marketplace India, men fashion, women fashion, boys clothes, girls clothes, online shopping India',
  jsonLd: HOME_JSONLD,
}

function page(
  title: string,
  description: string,
  keywords: string,
  extra?: Partial<SeoInput>,
): SeoInput {
  return { title, description, keywords, ...extra }
}

const PAGES: Record<string, SeoInput> = {
  home: HOME,
  men: page(
    "Men's Fashion — Shop Online",
    "Shop men's fashion on ZOLIDO. Shirts, t-shirts, jeans, shoes and more from trusted sellers. Fast delivery across India.",
    "ZOLIDO men, men's fashion, buy men's clothes online, men shirts, men jeans, ZOLIDO fashion",
  ),
  women: page(
    "Women's Fashion — Shop Online",
    "Shop women's fashion on ZOLIDO. Kurtas, tops, jeans, dresses and more from trusted sellers. Fast delivery across India.",
    "ZOLIDO women, women's fashion, buy women's clothes online, women dresses, ZOLIDO fashion",
  ),
  boys: page(
    "Boys' Fashion — Shop Online",
    "Shop boys' clothes on ZOLIDO. T-shirts, jeans, shoes and everyday wear for kids from trusted sellers.",
    "ZOLIDO boys, boys clothes, boys fashion online, kids wear boys, ZOLIDO fashion",
  ),
  girls: page(
    "Girls' Fashion — Shop Online",
    "Shop girls' clothes on ZOLIDO. Dresses, tops, jeans and everyday wear for kids from trusted sellers.",
    "ZOLIDO girls, girls clothes, girls fashion online, kids wear girls, ZOLIDO fashion",
  ),
  'men-shop': page(
    "Men's Fashion — Shop Online",
    "Shop men's fashion on ZOLIDO. Shirts, t-shirts, jeans, shoes and more from trusted sellers. Fast delivery across India.",
    "ZOLIDO men, men's fashion, buy men's clothes online, men shirts, men jeans, ZOLIDO fashion",
  ),
  'women-shop': page(
    "Women's Fashion — Shop Online",
    "Shop women's fashion on ZOLIDO. Kurtas, tops, jeans, dresses and more from trusted sellers. Fast delivery across India.",
    "ZOLIDO women, women's fashion, buy women's clothes online, women dresses, ZOLIDO fashion",
  ),
  'boys-shop': page(
    "Boys' Fashion — Shop Online",
    "Shop boys' clothes on ZOLIDO. T-shirts, jeans, shoes and everyday wear for kids from trusted sellers.",
    "ZOLIDO boys, boys clothes, boys fashion online, kids wear boys, ZOLIDO fashion",
  ),
  'girls-shop': page(
    "Girls' Fashion — Shop Online",
    "Shop girls' clothes on ZOLIDO. Dresses, tops, jeans and everyday wear for kids from trusted sellers.",
    "ZOLIDO girls, girls clothes, girls fashion online, kids wear girls, ZOLIDO fashion",
  ),
  collections: page(
    'Fashion Collections',
    'Browse ZOLIDO collections — new arrivals, seasonal edits and curated fashion from trusted sellers.',
    'ZOLIDO collections, new arrivals, fashion collections, ZOLIDO fashion',
  ),
  login: page(
    'Login or Register',
    'Login or register on ZOLIDO with your mobile number. Track orders, save addresses and shop fashion from trusted sellers.',
    'ZOLIDO login, ZOLIDO register, ZOLIDO sign up, ZOLIDO account, ZOLIDO customer login',
  ),
  search: page(
    'Search Fashion',
    'Search clothes, shoes, brands and sellers on ZOLIDO.',
    'ZOLIDO search, search clothes online, ZOLIDO fashion',
  ),
  support: page(
    'Help Centre',
    'ZOLIDO Help Centre — orders, payments, returns and account support. Raise a request and track it.',
    'ZOLIDO help, ZOLIDO support, ZOLIDO customer care, track ZOLIDO order',
  ),
  privacy: page(
    'Privacy Policy',
    'Read how ZOLIDO collects, uses and protects your personal information.',
    'ZOLIDO privacy policy, ZOLIDO data protection',
  ),
  terms: page(
    'Terms & Conditions',
    'Terms and conditions for shopping and selling on the ZOLIDO marketplace.',
    'ZOLIDO terms, ZOLIDO terms and conditions',
  ),
  refund: page(
    'Cancellation & Refund Policy',
    'ZOLIDO cancellation, return and refund policy. See the return window and how refunds are paid.',
    'ZOLIDO refund, ZOLIDO return policy, ZOLIDO cancellation',
  ),
  cookies: page(
    'Cookie Policy',
    'How ZOLIDO uses cookies to keep you signed in and improve the store.',
    'ZOLIDO cookies, ZOLIDO cookie policy',
  ),
  shipping: page(
    'Shipping Policy',
    'ZOLIDO shipping policy — delivery times, charges and where we ship in India.',
    'ZOLIDO shipping, ZOLIDO delivery, ZOLIDO shipping policy',
  ),
  about: page(
    'About Us',
    'About ZOLIDO — a premium multi-vendor fashion and lifestyle marketplace run by Zolido Fashion Hub in Haryana, India.',
    'about ZOLIDO, ZOLIDO fashion, Zolido Fashion Hub, ZOLIDO marketplace India',
  ),
  team: page(
    'Team & Management',
    'Meet the people leading ZOLIDO, the fashion marketplace.',
    'ZOLIDO team, ZOLIDO management, about ZOLIDO',
  ),
  contact: page(
    'Contact Us',
    'Contact ZOLIDO support for orders, returns and payments. Email support@zolido.in or call +91 98969 63414.',
    'ZOLIDO contact, ZOLIDO customer care, ZOLIDO support, support@zolido.in',
  ),
}

const PRIVATE_TITLES: Record<string, string> = {
  cart: 'Shopping Bag',
  wishlist: 'Wishlist',
  checkout: 'Checkout',
  orders: 'My Orders',
  'order-detail': 'Order Details',
  profile: 'My Account',
  addresses: 'Saved Addresses',
  returns: 'Returns',
  notifications: 'Notifications',
}

export function humanizeSlug(slug: string): string {
  const clean = slug.replace(/[-_]+/g, ' ').replace(/\s+/g, ' ').trim()
  if (!clean) return 'Fashion'
  return clean.replace(/\b\w/g, (c) => c.toUpperCase())
}

/** Baseline metadata for a navigation. Data-driven pages refine this after load. */
export function seoForCustomerRoute(to: RouteLocationNormalized): SeoInput {
  const name = String(to.name || '')

  if (name === 'not-found') {
    return {
      title: 'Page Not Found',
      description: 'This ZOLIDO page does not exist.',
      keywords: '',
      robots: 'noindex, nofollow',
      jsonLd: null,
    }
  }

  if (to.meta.requiresAuth || name in PRIVATE_TITLES) {
    return {
      title: PRIVATE_TITLES[name] || 'My Account',
      description: 'Your ZOLIDO account.',
      keywords: '',
      robots: 'noindex, nofollow',
      jsonLd: null,
    }
  }

  if (PAGES[name]) return { ...PAGES[name], jsonLd: PAGES[name].jsonLd ?? null }

  if (name === 'category' || name === 'collection') {
    const label = humanizeSlug(String(to.params.slug || 'Fashion'))
    return page(
      `${label} — Buy Online`,
      `Shop ${label} on ZOLIDO. Fashion from trusted sellers, with fast delivery and easy returns across India.`,
      `${label}, buy ${label} online, ZOLIDO, ZOLIDO fashion, ${label} India`,
    )
  }

  if (name === 'product') {
    return page(
      'Buy Fashion Online',
      'Buy this product on ZOLIDO from a trusted seller. Fast delivery and easy returns across India.',
      'ZOLIDO, buy online, ZOLIDO fashion, shop ZOLIDO',
    )
  }

  if (name === 'seller-store') {
    return page(
      'Seller Store',
      'Shop this seller’s store on ZOLIDO.',
      'ZOLIDO seller store, shop ZOLIDO, ZOLIDO fashion',
    )
  }

  return { ...HOME }
}
